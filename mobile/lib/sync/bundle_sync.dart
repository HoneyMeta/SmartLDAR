import 'dart:convert';

import 'package:drift/drift.dart';

import '../core/api.dart';
import '../core/json.dart';
import '../data/bundle.dart';
import '../data/db.dart';
import 'photo_cache.dart';

/// Downloads the task list and offline bundles (docs/mobile-api.md §3).
class BundleSync {
  BundleSync(this.db, this.api, this.photos);

  final AppDatabase db;
  final ApiClient api;
  final PhotoCache photos;

  /// `GET /api/my/tasks`: refreshes the summaries; tasks no longer listed stay on the phone
  /// (marked not on server) so recorded work is never lost.
  Future<int> refreshTasks(String userId) async {
    final items = asMapList(asMap(await api.getJson('/api/my/tasks'))['items']);
    await db.transaction(() async {
      await (db.update(db.tasks)..where((t) => t.userId.equals(userId))).write(const TasksCompanion(onServer: Value(false)));
      for (final m in items) {
        await db.into(db.tasks).insert(
              _summary(userId, m),
              onConflict: DoUpdate((_) => _summary(userId, m)),
            );
      }
    });
    return items.length;
  }

  TasksCompanion _summary(String userId, JsonMap m) => TasksCompanion(
        id: Value(asStrOr(m['id'])),
        userId: Value(userId),
        enterpriseId: Value(asStrOr(m['enterprise_id'])),
        enterprise: Value(asStrOr(m['enterprise'])),
        unitId: Value(asStr(m['unit_id'])),
        unit: Value(asStrOr(m['unit'])),
        plan: Value(asStrOr(m['plan'])),
        name: Value(asStrOr(m['name'])),
        kind: Value(asStrOr(m['kind'], 'periodic')),
        dueOn: Value(asStr(m['due_on'])),
        pointCount: Value(asInt(m['points']) ?? 0),
        doneCount: Value(asInt(m['done']) ?? 0),
        onServer: const Value(true),
      );

  /// Downloads a bundle and its photos. [onProgress] reports photos fetched / total.
  Future<Bundle> download(String userId, String taskId, {void Function(int done, int total)? onProgress}) async {
    final b = Bundle(asMap(await api.getJson('/api/my/tasks/$taskId/bundle')));
    await save(userId, b);
    final shas = {for (final g in b.groups) ?g.photo?.sha256}..removeWhere((s) => s.isEmpty);
    final marked = b.markedPhotoIds;
    final total = shas.length + marked.length;
    var done = 0;
    onProgress?.call(done, total);
    for (final sha in shas) {
      await photos.ensureThumb(sha);
      onProgress?.call(++done, total);
    }
    for (final id in marked) {
      await photos.ensureMarked(id, refresh: true);
      onProgress?.call(++done, total);
    }
    return b;
  }

  /// Stores a bundle (one transaction): task, frozen points, groups, instruments.
  Future<void> save(String userId, Bundle b) async {
    await db.transaction(() async {
      final t = b.task;
      final row = TasksCompanion(
        id: Value(t.id),
        userId: Value(userId),
        enterpriseId: Value(t.enterpriseId),
        enterprise: Value(t.enterprise),
        unitId: Value(t.unitId),
        unit: Value(t.unit),
        plan: Value(t.plan),
        name: Value(t.name),
        kind: Value(t.kind),
        dueOn: Value(t.dueOn),
        pointCount: Value(b.points.length),
        doneCount: Value(b.points.where((p) => p.done).length),
        onServer: const Value(true),
        extraJson: Value(jsonEncode(b.extra)),
        downloadedAt: Value(DateTime.now()),
        serverTime: Value(b.serverTime),
      );
      await db.into(db.tasks).insert(row, onConflict: DoUpdate((_) => row));
      await (db.delete(db.taskPoints)..where((x) => x.taskId.equals(t.id))).go();
      await db.batch((batch) {
        batch.insertAll(db.taskPoints, [
          for (final p in b.points)
            TaskPointsCompanion.insert(
              taskId: t.id,
              pointId: p.pointId,
              seq: p.seq,
              code: p.code,
              component: Value(p.component),
              medium: Value(p.medium),
              accessible: Value(p.accessible),
              done: Value(p.done),
              groupId: Value(p.groupId),
              groupCode: Value(p.groupCode),
              tagNo: Value(p.tagNo),
              sizeMm: Value(p.sizeMm),
              material: Value(p.material),
              photoId: Value(p.photoId),
              x: Value(p.x),
              y: Value(p.y),
              threshold: Value(p.threshold),
              thresholdRef: Value(p.thresholdRef),
              lastJson: Value(p.last == null ? null : jsonEncode(p.last!.json)),
            ),
        ]);
        batch.insertAllOnConflictUpdate(db.pointGroups, [
          for (final g in b.groups)
            PointGroupsCompanion.insert(
              id: g.id,
              code: g.code,
              tagNo: Value(g.tagNo),
              location: Value(g.location),
              photoId: Value(g.photo?.id),
              photoSha: Value(g.photo?.sha256),
              photoVersion: Value(g.photo?.version),
              width: Value(g.photo?.width),
              height: Value(g.photo?.height),
            ),
        ]);
        batch.insertAllOnConflictUpdate(db.instruments, [
          for (final i in b.instruments)
            InstrumentsCompanion.insert(
              id: i.id,
              model: i.model,
              serial: Value(i.serial),
              detectorType: Value(i.detectorType),
              driver: Value(i.driver),
              calibrationDue: Value(i.calibrationDue),
            ),
        ]);
      });
    });
  }

  /// Refreshes the instrument list without a bundle (repairs and QC work outside tasks).
  Future<void> refreshInstruments() async {
    final items = asMapList(asMap(await api.getJson('/api/e/instrument', query: {'f.status': 'in_service', 'size': '200'}))['items']);
    await db.batch((batch) {
      batch.insertAllOnConflictUpdate(db.instruments, [
        for (final m in items)
          InstrumentsCompanion.insert(
            id: asStrOr(m['id']),
            model: asStrOr(m['model']),
            serial: Value(asStrOr(m['serial'])),
            detectorType: Value(asStrOr(m['detector_type'], 'FID')),
            driver: Value(asStrOr(m['driver'], 'manual')),
            calibrationDue: Value(asStr(m['calibration_due'])),
          ),
      ]);
    });
  }
}
