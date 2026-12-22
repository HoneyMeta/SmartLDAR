import 'dart:convert';
import 'dart:io';

import 'package:crypto/crypto.dart';
import 'package:drift/drift.dart' hide isNull, isNotNull;
import 'package:drift/native.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:smartldar/core/api.dart';
import 'package:smartldar/core/device_key.dart';
import 'package:smartldar/core/json.dart';
import 'package:smartldar/core/secret_store.dart';
import 'package:smartldar/data/db.dart';
import 'package:smartldar/sync/recorder.dart';
import 'package:smartldar/sync/upload_queue.dart';

class FakeAuth implements QueueAuth {
  @override
  String? currentUserId = 'u1';

  @override
  DeviceIdentity? device;

  bool registered = true;
  int registerCalls = 0;
  int forgets = 0;

  @override
  Future<bool> ensureDeviceRegistered() async {
    registerCalls++;
    return registered;
  }

  @override
  Future<void> forgetDeviceRegistration() async => forgets++;
}

http.Response jsonResponse(Object? body, [int status = 200]) =>
    http.Response.bytes(utf8.encode(jsonEncode(body)), status, headers: {'content-type': 'application/json; charset=utf-8'});

/// The detection items of a request, unwrapped from their signed envelopes.
List<JsonMap> detectionItems(http.Request r) => [
      for (final i in asMapList(asMap(jsonDecode(r.body))['items']))
        i.containsKey('signed') ? asMap(jsonDecode(i['signed']! as String)) : i,
    ];

class FakeServer {
  final requests = <http.Request>[];

  /// Per-path override; return null to fall back to the default behaviour.
  http.Response? Function(http.Request r)? override;

  /// sha256 the file endpoint reports.
  String fileSha = '';

  late final client = MockClient((r) async {
    requests.add(r);
    final o = override?.call(r);
    if (o != null) return o;
    if (r.url.path == '/api/files') return jsonResponse({'sha256': fileSha, 'size': 3, 'name': 'x.jpg'}, 201);
    if (r.url.path == '/api/detections') {
      return jsonResponse({
        'results': [
          for (final i in detectionItems(r)) {'id': i['id'], 'status': 'created', 'sv': 12.5, 'is_leak': false},
        ],
      });
    }
    return jsonResponse({'id': asMap(jsonDecode(r.body))['id']}, 201);
  });

  List<String> get paths => requests.map((r) => r.url.path).toList();
}

void main() {
  setUpAll(() => driftRuntimeOptions.dontWarnAboutMultipleDatabases = true);

  late DateTime now;
  late AppDatabase db;
  late FakeServer server;
  late FakeAuth auth;
  late UploadQueue queue;
  late Recorder recorder;
  late Directory tmp;

  UploadQueue makeQueue(AppDatabase db) => UploadQueue(
        db: db,
        api: ApiClient(baseUrl: 'http://server', token: 't', client: server.client),
        auth: auth,
        clock: () => now,
        autoSchedule: false,
      );

  setUp(() {
    now = DateTime(2026, 12, 21, 9);
    db = AppDatabase(NativeDatabase.memory());
    server = FakeServer();
    auth = FakeAuth();
    queue = makeQueue(db);
    recorder = Recorder(db, queue);
    tmp = Directory.systemTemp.createTempSync('smartldar_q');
  });

  tearDown(() async {
    await db.close();
    tmp.deleteSync(recursive: true);
  });

  DetectionDraft draft({String point = 'p1', CapturedPhoto? photo}) => DetectionDraft(
        pointId: point,
        taskId: 't1',
        pointCode: 'G-$point',
        kind: 'periodic',
        method: 'instrument',
        startedAt: now,
        endedAt: now.add(const Duration(seconds: 12)),
        sourceLevel: 'direct',
        instrumentId: 'i1',
        reading: 12.5,
        photo: photo,
      );

  Future<CapturedPhoto> photo() async {
    final f = File('${tmp.path}/evidence.jpg')..writeAsBytesSync([1, 2, 3]);
    final sha = sha256.convert([1, 2, 3]).toString();
    server.fileSha = sha;
    return CapturedPhoto(f.path, sha, now);
  }

  Future<List<OutboxItem>> outbox() => (db.select(db.outbox)..orderBy([(t) => OrderingTerm(expression: t.seq)])).get();

  Future<DetectionRow> detection(String id) => (db.select(db.detections)..where((t) => t.id.equals(id))).getSingle();

  test('uploads a detection and stores the verdict', () async {
    final id = await recorder.saveDetection('u1', draft());
    await queue.run();
    expect(server.paths, ['/api/detections']);
    final sent = detectionItems(server.requests.single).single;
    expect(sent['id'], id);
    expect(sent['device_time'], isA<String>());
    expect(sent['started_at'], matches(RegExp(r'^2026-12-21T09:00:00[+-]\d\d:\d\d$')));
    expect((await outbox()).single.status, 'done');
    final row = await detection(id);
    expect(row.status, 'done');
    expect(asMap(jsonDecode(row.resultJson!))['sv'], 12.5);
  });

  test('duplicate counts as success', () async {
    final id = await recorder.saveDetection('u1', draft());
    server.override = (r) => jsonResponse({
          'results': [
            {'id': id, 'status': 'duplicate'},
          ],
        });
    await queue.run();
    expect((await outbox()).single.status, 'done');
    expect((await detection(id)).status, 'done');
  });

  test('a rejected record is kept for the user and never retried', () async {
    final id = await recorder.saveDetection('u1', draft());
    server.override = (r) => jsonResponse({
          'results': [
            {'id': id, 'status': 'rejected', 'error': '点位不属于该任务'},
          ],
        });
    await queue.run();
    final item = (await outbox()).single;
    expect(item.status, 'rejected');
    expect(item.lastError, '点位不属于该任务');
    expect((await detection(id)).status, 'rejected');

    now = now.add(const Duration(hours: 1));
    await queue.kick();
    expect(server.requests, hasLength(1));

    await queue.dismiss(item.seq);
    expect((await outbox()).single.status, 'dismissed');
  });

  test('HTTP 400 on a plain record rejects it; the next record still goes', () async {
    await recorder.saveRepairAction('u1', 'r1', at: now, method: '紧固', substantive: true);
    await recorder.saveBackground('u1', enterpriseId: 'e1', unitId: 'u', measuredAt: now, values: [1, 2, 3, 4, 5]);
    server.override = (r) => r.url.path.startsWith('/api/repairs')
        ? jsonResponse({
            'error': {'code': 'invalid', 'message': '维修单已关闭'},
          }, 400)
        : null;
    await queue.run();
    final items = await outbox();
    expect(items.map((i) => i.status), ['rejected', 'done']);
    expect(items.first.lastError, '维修单已关闭');
  });

  test('server errors back off exponentially; records stay in order', () async {
    await recorder.saveRepairAction('u1', 'r1', at: now, method: '紧固', substantive: true);
    await recorder.saveZeroSpan('u1', instrumentId: 'i1', checkedAt: now, zero: 0.5, spans: const [SpanReading(500, 497)]);
    server.override = (r) => jsonResponse({
          'error': {'code': 'internal', 'message': 'busy'},
        }, 503);

    await queue.run();
    var items = await outbox();
    expect(server.requests, hasLength(1), reason: 'the second record waits behind the first');
    expect(items.first.attempts, 1);
    expect(items.first.nextAttemptAt, now.add(const Duration(seconds: 5)));

    await queue.run(); // not due yet
    expect(server.requests, hasLength(1));

    now = now.add(const Duration(seconds: 5));
    await queue.run();
    items = await outbox();
    expect(server.requests, hasLength(2));
    expect(items.first.attempts, 2);
    expect(items.first.nextAttemptAt, now.add(const Duration(seconds: 10)));

    server.override = null;
    await queue.kick(); // connectivity back: backoff forgotten
    items = await outbox();
    expect(items.map((i) => i.status), ['done', 'done']);
    expect(server.paths.skip(2), ['/api/repairs/r1/actions', '/api/qc/checks']);
    final qc = asMap(jsonDecode(server.requests.last.body));
    expect(asMapList(qc['spans']).single, {'standard': 500, 'reading': 497});
  });

  test('backoff doubles and is capped', () {
    expect(queue.delayFor(1), const Duration(seconds: 5));
    expect(queue.delayFor(2), const Duration(seconds: 10));
    expect(queue.delayFor(4), const Duration(seconds: 40));
    expect(queue.delayFor(30), const Duration(minutes: 10));
  });

  test('a network failure stops the pass', () async {
    await recorder.saveDetection('u1', draft(point: 'a'));
    await recorder.saveRepairAction('u1', 'r1', at: now, method: '紧固', substantive: false);
    server.override = (r) => throw http.ClientException('no route to host');
    await queue.run();
    final items = await outbox();
    expect(server.requests, hasLength(1));
    expect(items.map((i) => i.status), ['pending', 'pending']);
    expect(items.first.attempts, 1);
    expect(items.last.attempts, 0);
    expect(queue.lastError, contains('no route'));
  });

  test('401 stops without counting an attempt', () async {
    await recorder.saveDetection('u1', draft());
    server.override = (r) => jsonResponse({
          'error': {'code': 'unauthorized', 'message': '登录已过期'},
        }, 401);
    await queue.run();
    final item = (await outbox()).single;
    expect(item.status, 'pending');
    expect(item.attempts, 0);
  });

  test('files go first; a record waits for its photo', () async {
    final p = await photo();
    final id = await recorder.saveDetection('u1', draft(photo: p));
    server.override = (r) => r.url.path == '/api/files' ? throw http.ClientException('timeout') : null;
    await queue.run();
    expect(server.paths, ['/api/files']);
    expect((await outbox()).map((i) => i.status), ['pending', 'pending']);

    server.override = null;
    now = now.add(const Duration(minutes: 1));
    await queue.run();
    expect(server.paths.skip(1), ['/api/files', '/api/detections']);
    expect(detectionItems(server.requests.last).single['photo_sha256'], p.sha256);
    expect((await outbox()).map((i) => i.status), ['done', 'done']);
    expect((await detection(id)).status, 'done');
  });

  test('the same photo is queued once', () async {
    final p = await photo();
    await recorder.saveDetection('u1', draft(point: 'a', photo: p));
    await recorder.saveDetection('u1', draft(point: 'b', photo: p));
    expect((await outbox()).where((i) => i.kind == OutboxKind.file), hasLength(1));
  });

  test('a refused file rejects the record that needs it', () async {
    final p = await photo();
    await recorder.saveDetection('u1', draft(photo: p));
    server.override = (r) => r.url.path == '/api/files'
        ? jsonResponse({
            'error': {'code': 'invalid', 'message': '文件类型不支持'},
          }, 400)
        : null;
    await queue.run();
    final items = await outbox();
    expect(items.map((i) => i.status), ['rejected', 'rejected']);
    expect(items.last.lastError, '附件上传失败，记录无法提交');
    expect(server.paths, ['/api/files']);
  });

  test('a file whose server digest differs is rejected', () async {
    final p = await photo();
    await queue.enqueueFile('u1', p.path, p.sha256);
    server.fileSha = 'f' * 64;
    await queue.run();
    expect((await outbox()).single.status, 'rejected');
  });

  test('results are matched by id, whatever their order; detections go in one batch', () async {
    final a = await recorder.saveDetection('u1', draft(point: 'a'));
    final b = await recorder.saveDetection('u1', draft(point: 'b'));
    final c = await recorder.saveDetection('u1', draft(point: 'c'));
    server.override = (r) => jsonResponse({
          'results': [
            {'id': c, 'status': 'created', 'sv': 3},
            {'id': a, 'status': 'rejected', 'error': '检测时间早于任务开始'},
            {'id': b, 'status': 'duplicate', 'sv': 2},
          ],
        });
    await queue.run();
    expect(server.requests, hasLength(1));
    expect(detectionItems(server.requests.single).map((i) => i['id']), [a, b, c]);
    expect((await detection(a)).status, 'rejected');
    expect((await detection(b)).status, 'done');
    expect((await detection(c)).status, 'done');
    expect(asMap(jsonDecode((await detection(c)).resultJson!))['sv'], 3);
  });

  test('a result missing from the reply is retried later', () async {
    final a = await recorder.saveDetection('u1', draft(point: 'a'));
    await recorder.saveDetection('u1', draft(point: 'b'));
    server.override = (r) => jsonResponse({
          'results': [
            {'id': a, 'status': 'created'},
          ],
        });
    await queue.run();
    final items = await outbox();
    expect(items.map((i) => i.status), ['done', 'pending']);
    expect(items.last.attempts, 1);
  });

  test('signed upload: the envelope verifies against the device key', () async {
    final id = await DeviceIdentity.loadOrCreate(MemorySecretStore(), 'u1');
    auth.device = id;
    await recorder.saveDetection('u1', draft());
    await queue.run();
    final item = asMapList(asMap(jsonDecode(server.requests.single.body))['items']).single;
    expect(item.keys, unorderedEquals(['signed', 'device_id', 'device_sig']));
    expect(item['device_id'], id.deviceId);
    final signed = item['signed']! as String;
    expect(await DeviceIdentity.verify(signed, item['device_sig']! as String, base64Decode(id.publicKeyBase64)), isTrue);
    final record = asMap(jsonDecode(signed));
    expect(record['device_id'], id.deviceId);
    expect(record['device_time'], isA<String>());
    expect(auth.registerCalls, 1);
  });

  test('unregistered device: uploaded unsigned', () async {
    auth.device = await DeviceIdentity.loadOrCreate(MemorySecretStore(), 'u1');
    auth.registered = false;
    await recorder.saveDetection('u1', draft());
    await queue.run();
    final item = asMapList(asMap(jsonDecode(server.requests.single.body))['items']).single;
    expect(item.containsKey('signed'), isFalse);
    expect(item['point_id'], 'p1');
  });

  test('device unknown to the server: register again and resend at once', () async {
    auth.device = await DeviceIdentity.loadOrCreate(MemorySecretStore(), 'u1');
    final id = await recorder.saveDetection('u1', draft());
    var calls = 0;
    server.override = (r) => r.url.path == '/api/detections' && calls++ == 0
        ? jsonResponse({
            'results': [
              {'id': id, 'status': 'rejected', 'error': '设备未登记'},
            ],
          })
        : null;
    await queue.run();
    expect(auth.forgets, 1);
    expect(server.requests, hasLength(2));
    expect((await outbox()).single.status, 'done');
  });

  test("only the signed-in account's items are sent", () async {
    await recorder.saveDetection('u2', draft(point: 'other'));
    await recorder.saveDetection('u1', draft(point: 'mine'));
    await queue.run();
    expect(detectionItems(server.requests.single).single['point_id'], 'mine');
    auth.currentUserId = null;
    await queue.kick();
    expect(server.requests, hasLength(1));
    expect(await db.pendingOfOthers('u1'), 1);
  });

  test('the queue survives a restart', () async {
    final file = File('${tmp.path}/queue.sqlite');
    var fileDb = AppDatabase(NativeDatabase(file));
    final id = await Recorder(fileDb, makeQueue(fileDb)).saveDetection('u1', draft());
    await fileDb.close();

    fileDb = AppDatabase(NativeDatabase(file));
    final q2 = makeQueue(fileDb);
    expect((await fileDb.select(fileDb.outbox).get()).single.status, 'pending');
    await q2.run();
    expect(detectionItems(server.requests.single).single['id'], id);
    expect((await fileDb.select(fileDb.outbox).get()).single.status, 'done');
    await fileDb.close();
  });
}
