import 'dart:async';
import 'dart:convert';
import 'dart:math';

import 'package:drift/drift.dart';
import 'package:flutter/foundation.dart';

import '../core/api.dart';
import '../core/device_key.dart';
import '../core/json.dart';
import '../core/time.dart';
import '../data/db.dart';

/// Outbox kinds.
class OutboxKind {
  static const file = 'file';
  static const detection = 'detection';
  static const repairAction = 'repair_action';
  static const qcCheck = 'qc_check';
  static const background = 'background';
  static const groupPhoto = 'group_photo';
  static const marking = 'marking';
}

/// What the queue needs from the login state.
abstract class QueueAuth {
  /// The account whose items are uploaded now; null when logged out.
  String? get currentUserId;

  /// The signing identity, or null to upload unsigned.
  DeviceIdentity? get device;

  /// Makes sure the server knows the device key; false means upload unsigned.
  Future<bool> ensureDeviceRegistered();

  /// The server no longer knows the device (device_unknown): register again next time.
  Future<void> forgetDeviceRegistration();
}

/// Uploads everything recorded on the phone: files first, then records in the order they were
/// made; idempotent by client UUIDs; network errors back off exponentially; data errors
/// ("rejected") are kept for the user and never retried (docs/mobile-api.md §4).
class UploadQueue extends ChangeNotifier {
  UploadQueue({
    required this.db,
    required this.api,
    required this.auth,
    DateTime Function()? clock,
    this.baseDelay = const Duration(seconds: 5),
    this.maxDelay = const Duration(minutes: 10),
    this.batchSize = 200,
    this.autoSchedule = true,
  }) : _clock = clock ?? DateTime.now;

  final AppDatabase db;
  final ApiClient api;
  final QueueAuth auth;
  final DateTime Function() _clock;
  final Duration baseDelay;
  final Duration maxDelay;
  final int batchSize;
  final bool autoSchedule;

  bool _running = false;
  bool _again = false;
  Timer? _timer;
  String? lastError;
  DateTime? lastSuccessAt;

  bool get running => _running;

  // ---- enqueue ----

  /// Queues a file by its sha256; a file already queued for this account is not queued twice.
  Future<void> enqueueFile(String userId, String filePath, String sha256, {String label = ''}) async {
    final existing = await (db.select(db.outbox)
          ..where((t) => t.userId.equals(userId) & t.kind.equals(OutboxKind.file) & t.refId.equals(sha256) & t.status.isNotIn(['rejected'])))
        .get();
    if (existing.isNotEmpty) return;
    await db.into(db.outbox).insert(OutboxCompanion.insert(
          userId: userId,
          kind: OutboxKind.file,
          refId: sha256,
          filePath: Value(filePath),
          label: Value(label),
          createdAt: _clock(),
        ));
  }

  Future<void> enqueueRecord(String userId, String kind, String refId, String path, JsonMap body,
      {String? needsSha, String label = ''}) async {
    await db.into(db.outbox).insert(OutboxCompanion.insert(
          userId: userId,
          kind: kind,
          refId: refId,
          path: Value(path),
          body: Value(jsonEncode(body)),
          needsSha: Value(needsSha),
          label: Value(label),
          createdAt: _clock(),
        ));
    trigger();
  }

  // ---- running ----

  /// Runs soon (after the current transaction commits).
  void trigger() {
    if (autoSchedule) scheduleMicrotask(() => unawaited(run()));
  }

  /// Connectivity came back or the user asked: forget the backoff and run now.
  Future<void> kick() async {
    final uid = auth.currentUserId;
    if (uid == null) return;
    await (db.update(db.outbox)..where((t) => t.userId.equals(uid) & t.status.equals('pending')))
        .write(const OutboxCompanion(nextAttemptAt: Value(null)));
    await run();
  }

  /// One pass over the queue. Safe to call at any time; concurrent calls coalesce.
  Future<void> run() async {
    if (_running) {
      _again = true;
      return;
    }
    _running = true;
    notifyListeners();
    try {
      do {
        _again = false;
        await _pass();
      } while (_again);
    } finally {
      _running = false;
      notifyListeners();
      await _scheduleNext();
    }
  }

  Future<void> _scheduleNext() async {
    _timer?.cancel();
    if (!autoSchedule) return;
    final uid = auth.currentUserId;
    if (uid == null) return;
    final next = await (db.select(db.outbox)
          ..where((t) => t.userId.equals(uid) & t.status.equals('pending') & t.nextAttemptAt.isNotNull())
          ..orderBy([(t) => OrderingTerm(expression: t.nextAttemptAt)])
          ..limit(1))
        .getSingleOrNull();
    final at = next?.nextAttemptAt;
    if (at == null) return;
    var wait = at.difference(_clock());
    if (wait.isNegative) wait = Duration.zero;
    _timer = Timer(wait + const Duration(milliseconds: 200), () => unawaited(run()));
  }

  bool _due(OutboxItem i) => i.nextAttemptAt == null || !i.nextAttemptAt!.isAfter(_clock());

  Future<List<OutboxItem>> _pending(String uid) => (db.select(db.outbox)
        ..where((t) => t.userId.equals(uid) & t.status.equals('pending'))
        ..orderBy([(t) => OrderingTerm(expression: t.seq)]))
      .get();

  Future<void> _pass() async {
    final uid = auth.currentUserId;
    if (uid == null) return;
    final items = await _pending(uid);
    if (items.isEmpty) return;

    // 1. Files.
    for (final f in items.where((i) => i.kind == OutboxKind.file)) {
      if (!_due(f)) continue;
      try {
        final res = await api.uploadFile(f.filePath ?? '', filename: '${f.refId}.jpg');
        final sha = asStr(res['sha256']);
        if (sha != null && sha != f.refId) {
          await _reject(f, '服务器计算的文件摘要与本机不一致');
        } else {
          await _done(f, res);
        }
      } on ApiException catch (e) {
        if (await _failed(f, e)) return;
      } on Exception catch (e) {
        // The file vanished or cannot be read: nothing to retry.
        await _reject(f, e.toString());
      }
    }

    // 2. Records, in the order they were made.
    final files = {
      for (final f in await (db.select(db.outbox)..where((t) => t.userId.equals(uid) & t.kind.equals(OutboxKind.file))).get())
        f.refId: f,
    };
    final records = (await _pending(uid)).where((i) => i.kind != OutboxKind.file).toList();
    var i = 0;
    while (i < records.length) {
      final r = records[i];
      if (!_due(r)) return;
      final dep = await _dependency(r, files);
      if (dep == _Dep.wait) return;
      if (dep == _Dep.failed) {
        await _reject(r, '附件上传失败，记录无法提交');
        i++;
        continue;
      }
      if (r.kind == OutboxKind.detection) {
        final batch = <OutboxItem>[r];
        var j = i + 1;
        while (j < records.length && batch.length < batchSize) {
          final n = records[j];
          if (n.kind != OutboxKind.detection || !_due(n) || await _dependency(n, files) != _Dep.ok) break;
          batch.add(n);
          j++;
        }
        if (await _sendDetections(batch)) return;
        i = j;
      } else {
        if (await _sendRecord(r)) return;
        i++;
      }
    }
  }

  Future<_Dep> _dependency(OutboxItem r, Map<String, OutboxItem> files) async {
    final sha = r.needsSha;
    if (sha == null) return _Dep.ok;
    final f = files[sha];
    if (f == null || f.status == 'done') return _Dep.ok;
    if (f.status == 'rejected') return _Dep.failed;
    return _Dep.wait;
  }

  /// Sends detections; returns true when the pass must stop (network down, logged out).
  Future<bool> _sendDetections(List<OutboxItem> batch) async {
    final now = _clock();
    var dev = auth.device;
    var signed = false;
    if (dev != null) {
      try {
        signed = await auth.ensureDeviceRegistered();
      } on ApiException catch (e) {
        if (e.isNetwork || e.isUnauthorized) {
          for (final r in batch) {
            await _backoff(r, e.message);
          }
          return true;
        }
        signed = false;
      }
    }
    if (!signed) dev = null;
    final items = <Object?>[];
    for (final r in batch) {
      final body = asMap(jsonDecode(r.body ?? '{}'));
      body['device_time'] = rfc3339(now);
      if (auth.device != null) body['device_id'] = auth.device!.deviceId;
      items.add(dev == null ? body : await dev.envelope(body));
    }
    JsonMap res;
    try {
      res = asMap(await api.postJson('/api/detections', {'items': items}, timeout: const Duration(seconds: 120)));
    } on ApiException catch (e) {
      if (e.isUnauthorized) return true;
      if (e.isRetryable) {
        for (final r in batch) {
          await _backoff(r, e.message);
        }
        return true;
      }
      for (final r in batch) {
        await _reject(r, e.message);
      }
      return false;
    }
    final results = asMapList(res['results']);
    final byId = {for (final x in results) asStrOr(x['id']): x};
    for (var k = 0; k < batch.length; k++) {
      final r = batch[k];
      final x = byId[r.refId] ?? (results.length == batch.length && asStrOr(results[k]['id']).isEmpty ? results[k] : null);
      if (x == null) {
        await _backoff(r, '服务器没有返回这条记录的结果');
        continue;
      }
      final status = asStr(x['status']);
      if (status == 'created' || status == 'duplicate') {
        await _done(r, x);
        await (db.update(db.detections)..where((t) => t.id.equals(r.refId)))
            .write(DetectionsCompanion(status: const Value('done'), resultJson: Value(jsonEncode(x)), error: const Value(null)));
      } else {
        final err = asStrOr(x['error'], '记录被拒收');
        if (_deviceUnknown(asStrOr(x['code'], ''), err) && r.attempts < 3) {
          await auth.forgetDeviceRegistration();
          await _backoff(r, err, immediate: true);
          _again = true;
          continue;
        }
        await _reject(r, err);
        await (db.update(db.detections)..where((t) => t.id.equals(r.refId)))
            .write(DetectionsCompanion(status: const Value('rejected'), error: Value(err), resultJson: Value(jsonEncode(x))));
      }
    }
    return false;
  }

  /// The server gives a rejection code (docs/mobile-api.md); the text check covers older servers.
  static bool _deviceUnknown(String code, String err) => code == 'device_unknown' || err.contains('设备未登记');

  /// Sends one JSON record; returns true when the pass must stop.
  Future<bool> _sendRecord(OutboxItem r) async {
    try {
      final res = await api.postJson(r.path ?? '', jsonDecode(r.body ?? '{}'));
      await _done(r, res);
      return false;
    } on ApiException catch (e) {
      return _failed(r, e);
    }
  }

  /// Handles an error of one item; returns true when the pass must stop. A retryable failure
  /// stops the pass: later records wait, so the server always sees them in the order they were
  /// made (an action before its retest).
  Future<bool> _failed(OutboxItem r, ApiException e) async {
    if (e.isUnauthorized) return true;
    if (e.isRetryable) {
      await _backoff(r, e.message);
      return true;
    }
    await _reject(r, e.message);
    return false;
  }

  Future<void> _done(OutboxItem r, Object? result) async {
    lastSuccessAt = _clock();
    lastError = null;
    await (db.update(db.outbox)..where((t) => t.seq.equals(r.seq))).write(OutboxCompanion(
      status: const Value('done'),
      resultJson: Value(result == null ? null : jsonEncode(result)),
      doneAt: Value(_clock()),
      lastError: const Value(null),
    ));
  }

  Future<void> _reject(OutboxItem r, String message) async {
    await (db.update(db.outbox)..where((t) => t.seq.equals(r.seq))).write(OutboxCompanion(
      status: const Value('rejected'),
      lastError: Value(message),
      doneAt: Value(_clock()),
    ));
  }

  /// Exponential backoff: base, 2×base, 4×base … capped at [maxDelay].
  Duration delayFor(int attempts) {
    final ms = baseDelay.inMilliseconds * pow(2, max(0, attempts - 1));
    return Duration(milliseconds: min(ms.toInt(), maxDelay.inMilliseconds));
  }

  Future<void> _backoff(OutboxItem r, String message, {bool immediate = false}) async {
    final attempts = r.attempts + 1;
    lastError = message;
    await (db.update(db.outbox)..where((t) => t.seq.equals(r.seq))).write(OutboxCompanion(
      attempts: Value(attempts),
      lastError: Value(message),
      nextAttemptAt: Value(immediate ? null : _clock().add(delayFor(attempts))),
    ));
  }

  /// The user dismisses a rejected item after reading it.
  Future<void> dismiss(int seq) async {
    await (db.update(db.outbox)..where((t) => t.seq.equals(seq) & t.status.equals('rejected')))
        .write(const OutboxCompanion(status: Value('dismissed')));
  }

  @override
  void dispose() {
    _timer?.cancel();
    super.dispose();
  }
}

enum _Dep { ok, wait, failed }
