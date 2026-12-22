import 'dart:convert';
import 'dart:io';

import 'package:drift/drift.dart' hide isNull, isNotNull;
import 'package:drift/native.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:smartldar/core/api.dart';
import 'package:smartldar/core/json.dart';
import 'package:smartldar/data/bundle.dart';
import 'package:smartldar/data/db.dart';
import 'package:smartldar/sync/bundle_sync.dart';
import 'package:smartldar/sync/photo_cache.dart';
import 'package:smartldar/ui/tasks/point_status.dart';

JsonMap fixture() => asMap(jsonDecode(File('test/fixtures/bundle.json').readAsStringSync()));

void main() {
  setUpAll(() => driftRuntimeOptions.dontWarnAboutMultipleDatabases = true);

  group('parsing', () {
    test('task, points in route order, groups, instruments, qc', () {
      final b = Bundle(fixture());
      expect(b.task.id, 'task-1');
      expect(b.task.unitId, 'unit-1');
      expect(b.task.enterpriseId, 'ent-1');
      expect(b.task.dueOn, '2026-12-31');
      expect(b.points.map((p) => p.seq), [1, 2, 3]);

      final p1 = b.points.first;
      expect(p1.pointId, 'pt-1');
      expect(p1.component, 'flange');
      expect(p1.done, isTrue);
      expect(p1.threshold, 2000);
      expect(p1.x, 0.5);
      expect(p1.last!.sv, 17.8);
      expect(p1.last!.isLeak, isFalse);

      final p2 = b.points[1];
      expect(p2.accessible, isFalse);
      expect(p2.sizeMm, 50);
      expect(p2.last, isNull);

      final p3 = b.points[2];
      expect(p3.threshold, isNull);
      expect(p3.photoId, isNull);
      expect(p3.last, isNull);

      expect(b.groups.first.photo!.sha256, hasLength(64));
      expect(b.groups.first.photo!.version, 3);
      expect(b.groups.last.photo, isNull);
      expect(b.instruments.map((i) => i.driver), ['expec3100', 'thb8021']);
      expect(b.instruments.last.calibrationDue, isNull);
      expect(b.qc.minDwellSeconds, 12);
      expect(b.markedPhotoIds, {'ph-1'});
      expect(b.serverTime, startsWith('2026-12-21T18:16:31'));
    });

    test('missing qc falls back to the defaults', () {
      final b = Bundle({'task': {'id': 't'}, 'points': <Object?>[]});
      expect(b.qc.minDwellSeconds, 10);
      expect(b.qc.minGapSeconds, 5);
      expect(b.points, isEmpty);
    });

    test('task extra keeps instruments, response factors and qc', () {
      final extra = TaskExtra(asMap(jsonDecode(jsonEncode(Bundle(fixture()).extra))));
      expect(extra.qc.minDwellSeconds, 12);
      expect(extra.instruments, hasLength(2));
      expect(extra.responseFactor('EXPEC 3100', 'naphtha'), 1.2);
      expect(extra.responseFactor('EXPEC 3100', null), isNull);
    });
  });

  group('download and store', () {
    late AppDatabase db;
    late Directory tmp;
    late BundleSync sync;
    final fetched = <String>[];

    setUp(() {
      db = AppDatabase(NativeDatabase.memory());
      tmp = Directory.systemTemp.createTempSync('smartldar_b');
      fetched.clear();
      final api = ApiClient(
        baseUrl: 'http://server',
        client: MockClient((r) async {
          fetched.add(r.url.path);
          if (r.url.path == '/api/my/tasks/task-1/bundle') {
            return http.Response.bytes(utf8.encode(jsonEncode(fixture())), 200, headers: {'content-type': 'application/json'});
          }
          if (r.url.path == '/api/my/tasks') {
            return http.Response.bytes(
                utf8.encode(jsonEncode({
                  'items': [
                    {'id': 'task-1', 'name': 'Unit 100 Q4', 'points': 3, 'done': 1, 'due_on': '2026-12-31'},
                  ],
                })),
                200);
          }
          return http.Response.bytes([0xFF, 0xD8, 0xFF, 0xD9], 200, headers: {'content-type': 'image/jpeg'});
        }),
      );
      sync = BundleSync(db, api, PhotoCache(tmp, api));
    });

    tearDown(() async {
      await db.close();
      tmp.deleteSync(recursive: true);
    });

    test('stores the bundle and caches photos for offline use', () async {
      final progress = <(int, int)>[];
      await sync.download('user-1', 'task-1', onProgress: (d, t) => progress.add((d, t)));
      final task = (await db.task('task-1'))!;
      expect(task.pointCount, 3);
      expect(task.doneCount, 1);
      expect(task.unitId, 'unit-1');
      expect(task.downloadedAt, isNotNull);
      expect(TaskExtra(asMap(jsonDecode(task.extraJson!))).qc.minDwellSeconds, 12);

      final points = await db.points('task-1');
      expect(points.map((p) => p.code), ['G1-001GF', 'G1-002LV', 'G2-001GP']);
      expect(jsonDecode(points.first.lastJson!), containsPair('sv', 17.8));
      expect((await db.group('grp-1'))!.photoVersion, 3);
      expect(await db.allInstruments(), hasLength(2));

      expect(fetched, containsAll(['/api/files/12c8590fce42b83caec37c2a8a0dd57cc12f6afc508ea2d93f99aceef309accd/thumb', '/api/photos/ph-1/marked.jpg']));
      expect(progress.last, (2, 2));
      expect(File('${tmp.path}/marked_ph-1_1600.jpg').existsSync(), isTrue);

      // The point list works from the stored rows: filters and the next point to measure.
      final views = buildViews(points, const []);
      expect(views.where((v) => pointMatches(v, PointFilter.todo)).map((v) => v.point.pointId), ['pt-2', 'pt-3']);
      expect(views.where((v) => pointMatches(v, PointFilter.inaccessible)).single.point.pointId, 'pt-2');
      expect(views.where((v) => pointMatches(v, PointFilter.leak)), isEmpty);
      expect(nextTodo(views, 2)!.point.pointId, 'pt-3');
      expect(nextTodo(views, 3)!.point.pointId, 'pt-2');
    });

    test('a task list refresh keeps tasks that are gone from the server', () async {
      await sync.download('user-1', 'task-1');
      await db.into(db.tasks).insert(TasksCompanion.insert(id: 'old', userId: 'user-1', name: 'old task'));
      expect(await sync.refreshTasks('user-1'), 1);
      expect((await db.task('old'))!.onServer, isFalse);
      final t1 = (await db.task('task-1'))!;
      expect(t1.onServer, isTrue);
      expect(t1.extraJson, isNotNull, reason: 'a summary refresh does not drop the downloaded bundle');
    });
  });
}
