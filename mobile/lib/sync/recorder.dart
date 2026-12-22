import 'dart:convert';
import 'dart:io';

import 'package:crypto/crypto.dart';
import 'package:drift/drift.dart';
import 'package:path/path.dart' as p;
import 'package:uuid/uuid.dart';

import '../core/json.dart';
import '../core/time.dart';
import '../data/db.dart';
import 'upload_queue.dart';

/// A photo taken with the in-app camera, stored under its sha256.
class CapturedPhoto {
  const CapturedPhoto(this.path, this.sha256, this.takenAt);

  final String path;
  final String sha256;
  final DateTime takenAt;
}

/// Moves a camera capture into [dir] as `<sha256>.jpg`.
Future<CapturedPhoto> storeCapture(String sourcePath, Directory dir, DateTime takenAt) async {
  final src = File(sourcePath);
  final bytes = await src.readAsBytes();
  final sha = sha256.convert(bytes).toString();
  await dir.create(recursive: true);
  final dest = File(p.join(dir.path, '$sha.jpg'));
  if (!await dest.exists()) await dest.writeAsBytes(bytes, flush: true);
  try {
    await src.delete();
  } catch (_) {}
  return CapturedPhoto(dest.path, sha, takenAt);
}

/// One detection as entered on the detection page (docs/mobile-api.md §4.2).
class DetectionDraft {
  DetectionDraft({
    required this.pointId,
    required this.kind,
    required this.method,
    required this.startedAt,
    required this.endedAt,
    required this.sourceLevel,
    this.taskId,
    this.pointCode = '',
    this.repairId,
    this.instrumentId,
    this.reading,
    this.background,
    this.dilution = 1,
    this.flameout = false,
    this.visualLeak,
    this.raw,
    this.lat,
    this.lon,
    this.photo,
    this.note = '',
  });

  final String pointId;
  final String? taskId;
  final String pointCode;
  final String? repairId;
  final String kind;
  final String method;
  final DateTime startedAt;
  final DateTime endedAt;
  final String sourceLevel;
  final String? instrumentId;
  final double? reading;
  final double? background;
  final double dilution;
  final bool flameout;
  final bool? visualLeak;
  final List<Map<String, Object?>>? raw;
  final double? lat;
  final double? lon;
  final CapturedPhoto? photo;
  final String note;

  /// The record as uploaded (device_id and device_time are added when sent).
  JsonMap toJson(String id) => {
        'id': id,
        'point_id': pointId,
        if (taskId != null) 'task_id': taskId,
        if (repairId != null) 'repair_id': repairId,
        'kind': kind,
        'method': method,
        'started_at': rfc3339(truncSeconds(startedAt)),
        'ended_at': rfc3339(truncSeconds(endedAt)),
        'instrument_id': ?instrumentId,
        if (reading != null) 'reading': reading,
        if (background != null) 'background': background,
        'dilution': dilution,
        if (flameout) 'flameout': true,
        if (visualLeak != null) 'visual_leak': visualLeak,
        'source_level': sourceLevel,
        if (raw != null && raw!.isNotEmpty) 'raw': raw,
        if (lat != null && lon != null) 'lat': lat,
        if (lat != null && lon != null) 'lon': lon,
        if (photo != null) 'photo_sha256': photo!.sha256,
        if (note.isNotEmpty) 'note': note,
      };
}

class SpanReading {
  const SpanReading(this.gasPpm, this.reading);

  final double gasPpm;
  final double reading;
}

/// Writes records locally and queues them in one transaction.
class Recorder {
  Recorder(this.db, this.queue);

  final AppDatabase db;
  final UploadQueue queue;
  static const _uuid = Uuid();

  String newId() => _uuid.v4();

  Future<String> saveDetection(String userId, DetectionDraft d) async {
    final id = newId();
    final body = d.toJson(id);
    await db.transaction(() async {
      final photo = d.photo;
      if (photo != null) await queue.enqueueFile(userId, photo.path, photo.sha256, label: d.pointCode);
      await db.into(db.detections).insert(DetectionsCompanion.insert(
            id: id,
            userId: userId,
            taskId: Value(d.taskId),
            pointId: d.pointId,
            pointCode: Value(d.pointCode),
            repairId: Value(d.repairId),
            kind: d.kind,
            method: d.method,
            startedAt: truncSeconds(d.startedAt),
            endedAt: truncSeconds(d.endedAt),
            instrumentId: Value(d.instrumentId),
            reading: Value(d.reading),
            background: Value(d.background),
            dilution: Value(d.dilution),
            flameout: Value(d.flameout),
            visualLeak: Value(d.visualLeak),
            sourceLevel: d.sourceLevel,
            rawJson: Value(d.raw == null ? null : jsonEncode(d.raw)),
            lat: Value(d.lat),
            lon: Value(d.lon),
            photoPath: Value(photo?.path),
            photoSha: Value(photo?.sha256),
            note: Value(d.note),
            createdAt: DateTime.now(),
          ));
      await queue.enqueueRecord(userId, OutboxKind.detection, id, '/api/detections', body,
          needsSha: photo?.sha256, label: d.pointCode);
    });
    return id;
  }

  Future<String> saveRepairAction(String userId, String repairId,
      {required DateTime at, required String method, required bool substantive, String doneBy = '', String note = '', String label = ''}) async {
    final id = newId();
    await queue.enqueueRecord(userId, OutboxKind.repairAction, id, '/api/repairs/$repairId/actions', {
      'id': id,
      'at': rfc3339(truncSeconds(at)),
      'method': method,
      'substantive': substantive,
      'done_by': doneBy,
      'note': note,
    }, label: label);
    return id;
  }

  /// Zero/span check (docs/mobile-api.md §4.4). The gas value is `standard`.
  Future<String> saveZeroSpan(String userId,
      {required String instrumentId,
      String? enterpriseId,
      required DateTime checkedAt,
      String? gasId,
      required double zero,
      required List<SpanReading> spans,
      String label = ''}) async {
    final id = newId();
    await queue.enqueueRecord(userId, OutboxKind.qcCheck, id, '/api/qc/checks', {
      'id': id,
      'instrument_id': instrumentId,
      if (enterpriseId != null && enterpriseId.isNotEmpty) 'enterprise_id': enterpriseId,
      'kind': 'zero_span',
      'checked_at': rfc3339(truncSeconds(checkedAt)),
      if (gasId != null && gasId.isNotEmpty) 'gas_id': gasId,
      'zero': zero,
      'spans': [
        for (final s in spans) {'standard': s.gasPpm, 'reading': s.reading},
      ],
    }, label: label);
    return id;
  }

  Future<String> saveBackground(String userId,
      {required String enterpriseId,
      required String unitId,
      String? instrumentId,
      required DateTime measuredAt,
      required List<double> values,
      String label = ''}) async {
    final id = newId();
    await queue.enqueueRecord(userId, OutboxKind.background, id, '/api/qc/background', {
      'id': id,
      'enterprise_id': enterpriseId,
      'unit_id': unitId,
      'instrument_id': ?instrumentId,
      'measured_at': rfc3339(truncSeconds(measuredAt)),
      'values': values,
    }, label: label);
    return id;
  }

  /// New group photo: the file, then `POST /api/groups/{id}/photos` (docs/mobile-api.md §4.5).
  Future<String> saveGroupPhoto(String userId, String groupId, CapturedPhoto photo,
      {required String kind, String scopeNote = '', String? deviceId, String label = ''}) async {
    final id = newId();
    await db.transaction(() async {
      await queue.enqueueFile(userId, photo.path, photo.sha256, label: label);
      await queue.enqueueRecord(userId, OutboxKind.groupPhoto, id, '/api/groups/$groupId/photos', {
        'id': id, // a retried upload returns the same photo instead of a new version
        'sha256': photo.sha256,
        'kind': kind,
        'taken_at': rfc3339(photo.takenAt),
        'device_id': ?deviceId,
        'scope_note': scopeNote,
      }, needsSha: photo.sha256, label: label);
    });
    return id;
  }

  /// Moved points of a group, relative to the photo (0–1).
  Future<String> saveMarking(String userId, String groupId, String photoId, List<JsonMap> points, {String label = ''}) async {
    final id = newId();
    await queue.enqueueRecord(userId, OutboxKind.marking, id, '/api/groups/$groupId/marking', {
      'photo_id': photoId,
      'points': points,
      'removed': const <String>[],
      'reason': '',
    }, label: label);
    return id;
  }
}
