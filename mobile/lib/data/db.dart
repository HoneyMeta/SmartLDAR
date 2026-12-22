import 'package:drift/drift.dart';
import 'package:drift_flutter/drift_flutter.dart';
import 'package:path_provider/path_provider.dart';

part 'db.g.dart';

/// Settings and small cached documents (server URL, user, cached repair lists ...).
@DataClassName('KvEntry')
class KvEntries extends Table {
  TextColumn get key => text()();
  TextColumn get value => text()();

  @override
  Set<Column> get primaryKey => {key};
}

/// Detection tasks known to this phone; [extraJson] keeps the rest of the offline bundle
/// (instruments, response factors, qc thresholds).
@DataClassName('TaskRow')
class Tasks extends Table {
  TextColumn get id => text()();
  TextColumn get userId => text()();
  TextColumn get enterpriseId => text().withDefault(const Constant(''))();
  TextColumn get enterprise => text().withDefault(const Constant(''))();
  TextColumn get unitId => text().nullable()();
  TextColumn get unit => text().withDefault(const Constant(''))();
  TextColumn get plan => text().withDefault(const Constant(''))();
  TextColumn get name => text()();
  TextColumn get kind => text().withDefault(const Constant('periodic'))();
  TextColumn get dueOn => text().nullable()();
  IntColumn get pointCount => integer().withDefault(const Constant(0))();
  IntColumn get doneCount => integer().withDefault(const Constant(0))();
  BoolColumn get onServer => boolean().withDefault(const Constant(true))();
  TextColumn get extraJson => text().nullable()();
  DateTimeColumn get downloadedAt => dateTime().nullable()();
  TextColumn get serverTime => text().nullable()();

  @override
  Set<Column> get primaryKey => {id};
}

/// The frozen point list of a task, in route order ([seq]).
@DataClassName('PointRow')
@TableIndex(name: 'idx_points_task_seq', columns: {#taskId, #seq})
class TaskPoints extends Table {
  TextColumn get taskId => text()();
  TextColumn get pointId => text()();
  IntColumn get seq => integer()();
  TextColumn get code => text()();
  TextColumn get component => text().withDefault(const Constant(''))();
  TextColumn get medium => text().withDefault(const Constant(''))();
  BoolColumn get accessible => boolean().withDefault(const Constant(true))();
  BoolColumn get done => boolean().withDefault(const Constant(false))();
  TextColumn get groupId => text().nullable()();
  TextColumn get groupCode => text().nullable()();
  TextColumn get tagNo => text().nullable()();
  RealColumn get sizeMm => real().nullable()();
  TextColumn get material => text().nullable()();
  TextColumn get photoId => text().nullable()();
  RealColumn get x => real().nullable()();
  RealColumn get y => real().nullable()();
  RealColumn get threshold => real().nullable()();
  TextColumn get thresholdRef => text().nullable()();
  TextColumn get lastJson => text().nullable()();

  @override
  Set<Column> get primaryKey => {taskId, pointId};
}

@DataClassName('GroupRow')
class PointGroups extends Table {
  TextColumn get id => text()();
  TextColumn get code => text()();
  TextColumn get tagNo => text().nullable()();
  TextColumn get location => text().nullable()();
  TextColumn get photoId => text().nullable()();
  TextColumn get photoSha => text().nullable()();
  IntColumn get photoVersion => integer().nullable()();
  IntColumn get width => integer().nullable()();
  IntColumn get height => integer().nullable()();

  @override
  Set<Column> get primaryKey => {id};
}

@DataClassName('InstrumentRow')
class Instruments extends Table {
  TextColumn get id => text()();
  TextColumn get model => text()();
  TextColumn get serial => text().withDefault(const Constant(''))();
  TextColumn get detectorType => text().withDefault(const Constant('FID'))();
  TextColumn get driver => text().withDefault(const Constant('manual'))();
  TextColumn get calibrationDue => text().nullable()();

  @override
  Set<Column> get primaryKey => {id};
}

/// Detection records made on this phone. Append-only: once uploaded they are never changed
/// here; [status] is pending, done or rejected and [resultJson] keeps the server's verdict.
@DataClassName('DetectionRow')
@TableIndex(name: 'idx_detections_point', columns: {#pointId, #createdAt})
class Detections extends Table {
  TextColumn get id => text()();
  TextColumn get userId => text()();
  TextColumn get taskId => text().nullable()();
  TextColumn get pointId => text()();
  TextColumn get pointCode => text().withDefault(const Constant(''))();
  TextColumn get repairId => text().nullable()();
  TextColumn get kind => text()();
  TextColumn get method => text()();
  DateTimeColumn get startedAt => dateTime()();
  DateTimeColumn get endedAt => dateTime()();
  TextColumn get instrumentId => text().nullable()();
  RealColumn get reading => real().nullable()();
  RealColumn get background => real().nullable()();
  RealColumn get dilution => real().withDefault(const Constant(1.0))();
  BoolColumn get flameout => boolean().withDefault(const Constant(false))();
  BoolColumn get visualLeak => boolean().nullable()();
  TextColumn get sourceLevel => text()();
  TextColumn get rawJson => text().nullable()();
  RealColumn get lat => real().nullable()();
  RealColumn get lon => real().nullable()();
  TextColumn get photoPath => text().nullable()();
  TextColumn get photoSha => text().nullable()();
  TextColumn get note => text().withDefault(const Constant(''))();
  DateTimeColumn get createdAt => dateTime()();
  TextColumn get status => text().withDefault(const Constant('pending'))();
  TextColumn get resultJson => text().nullable()();
  TextColumn get error => text().nullable()();

  @override
  Set<Column> get primaryKey => {id};
}

/// The upload queue. Files first, then records in creation order (docs/mobile-api.md §4).
@DataClassName('OutboxItem')
@TableIndex(name: 'idx_outbox_status', columns: {#userId, #status, #seq})
class Outbox extends Table {
  IntColumn get seq => integer().autoIncrement()();
  TextColumn get userId => text()();

  /// file, detection, repair_action, qc_check, background, group_photo, marking
  TextColumn get kind => text()();

  /// Record UUID; the sha256 for files.
  TextColumn get refId => text()();

  /// POST path of a JSON record.
  TextColumn get path => text().nullable()();

  /// JSON body of a record (unsigned; detections are signed when sent).
  TextColumn get body => text().nullable()();
  TextColumn get filePath => text().nullable()();

  /// A file (sha256) that must be uploaded before this record.
  TextColumn get needsSha => text().nullable()();
  TextColumn get label => text().withDefault(const Constant(''))();

  /// pending, done or rejected
  TextColumn get status => text().withDefault(const Constant('pending'))();
  IntColumn get attempts => integer().withDefault(const Constant(0))();
  DateTimeColumn get nextAttemptAt => dateTime().nullable()();
  TextColumn get lastError => text().nullable()();
  TextColumn get resultJson => text().nullable()();
  DateTimeColumn get createdAt => dateTime()();
  DateTimeColumn get doneAt => dateTime().nullable()();
}

@DriftDatabase(tables: [KvEntries, Tasks, TaskPoints, PointGroups, Instruments, Detections, Outbox])
class AppDatabase extends _$AppDatabase {
  AppDatabase(super.e);

  /// The on-device database file (application support directory).
  factory AppDatabase.open() => AppDatabase(driftDatabase(
        name: 'smartldar',
        native: const DriftNativeOptions(databaseDirectory: getApplicationSupportDirectory),
      ));

  @override
  int get schemaVersion => 1;

  @override
  MigrationStrategy get migration => MigrationStrategy(
        onCreate: (m) => m.createAll(),
        onUpgrade: (m, from, to) async {
          // Add one step per schema version here; drift_schemas/ holds the exported schemas and
          // test/drift/ checks every upgrade path.
        },
      );

  // ---- key/value ----

  Future<String?> getKv(String key) async =>
      (await (select(kvEntries)..where((t) => t.key.equals(key))).getSingleOrNull())?.value;

  Future<void> setKv(String key, String? value) async {
    if (value == null) {
      await (delete(kvEntries)..where((t) => t.key.equals(key))).go();
    } else {
      await into(kvEntries).insertOnConflictUpdate(KvEntriesCompanion.insert(key: key, value: value));
    }
  }

  // ---- tasks ----

  Stream<List<TaskRow>> watchTasks(String userId) => (select(tasks)
        ..where((t) => t.userId.equals(userId))
        ..orderBy([(t) => OrderingTerm(expression: t.dueOn), (t) => OrderingTerm(expression: t.name)]))
      .watch();

  Future<TaskRow?> task(String id) => (select(tasks)..where((t) => t.id.equals(id))).getSingleOrNull();

  Stream<TaskRow?> watchTask(String id) => (select(tasks)..where((t) => t.id.equals(id))).watchSingleOrNull();

  Stream<List<PointRow>> watchPoints(String taskId) => (select(taskPoints)
        ..where((t) => t.taskId.equals(taskId))
        ..orderBy([(t) => OrderingTerm(expression: t.seq)]))
      .watch();

  Future<List<PointRow>> points(String taskId) => (select(taskPoints)
        ..where((t) => t.taskId.equals(taskId))
        ..orderBy([(t) => OrderingTerm(expression: t.seq)]))
      .get();

  Future<GroupRow?> group(String id) => (select(pointGroups)..where((t) => t.id.equals(id))).getSingleOrNull();

  Future<List<InstrumentRow>> allInstruments() =>
      (select(instruments)..orderBy([(t) => OrderingTerm(expression: t.model), (t) => OrderingTerm(expression: t.serial)])).get();

  // ---- local detections ----

  /// Local records of a task's points, newest first.
  Stream<List<DetectionRow>> watchTaskDetections(String taskId) => (select(detections)
        ..where((t) => t.taskId.equals(taskId))
        ..orderBy([(t) => OrderingTerm(expression: t.createdAt, mode: OrderingMode.desc)]))
      .watch();

  Stream<DetectionRow?> watchDetection(String id) =>
      (select(detections)..where((t) => t.id.equals(id))).watchSingleOrNull();

  Stream<List<DetectionRow>> watchRepairRetests(String repairId) => (select(detections)
        ..where((t) => t.repairId.equals(repairId))
        ..orderBy([(t) => OrderingTerm(expression: t.createdAt, mode: OrderingMode.desc)]))
      .watch();

  // ---- outbox ----

  Stream<List<OutboxItem>> watchOutbox(String userId, String status) => (select(outbox)
        ..where((t) => t.userId.equals(userId) & t.status.equals(status))
        ..orderBy([(t) => OrderingTerm(expression: t.seq)]))
      .watch();

  Stream<int> watchPendingCount(String userId) {
    final c = outbox.seq.count();
    final q = selectOnly(outbox)
      ..addColumns([c])
      ..where(outbox.userId.equals(userId) & outbox.status.equals('pending'));
    return q.map((r) => r.read(c) ?? 0).watchSingle();
  }

  /// Pending items of other accounts on this phone (they upload when that account logs in).
  Future<int> pendingOfOthers(String userId) async {
    final c = outbox.seq.count();
    final q = selectOnly(outbox)
      ..addColumns([c])
      ..where(outbox.userId.equals(userId).not() & outbox.status.equals('pending'));
    return (await q.getSingle()).read(c) ?? 0;
  }
}
