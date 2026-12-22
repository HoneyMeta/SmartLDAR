// Read-only check against a running server: login as the demo detector, task list, one bundle.
// Skipped unless SMARTLDAR_DEV_URL and SMARTLDAR_ADMIN_PASSWORD are set, e.g.
//   SMARTLDAR_DEV_URL=http://127.0.0.1:18650 flutter test test/integration
// The password is only read from the environment and never printed.
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:smartldar/core/api.dart';
import 'package:smartldar/core/json.dart';
import 'package:smartldar/data/bundle.dart';

void main() {
  final url = Platform.environment['SMARTLDAR_DEV_URL'] ?? '';
  final password = Platform.environment['SMARTLDAR_ADMIN_PASSWORD'] ?? '';
  final user = Platform.environment['SMARTLDAR_DEV_USER'] ?? 'demo-detector';
  final skip = url.isEmpty || password.isEmpty ? 'set SMARTLDAR_DEV_URL and SMARTLDAR_ADMIN_PASSWORD' : null;

  test('mobile login, task list and an offline bundle', () async {
    final api = ApiClient(baseUrl: url);
    final login = asMap(await api.postJson('/api/auth/login', {'username': user, 'password': password, 'kind': 'mobile'}));
    final token = asStrOr(login['token']);
    expect(token, isNotEmpty);
    api.token = token;
    try {
      final me = asMap(login['user']);
      expect(asStr(me['username']), user);

      final tasks = asMapList(asMap(await api.getJson('/api/my/tasks'))['items']);
      // ignore: avoid_print
      print('tasks: ${tasks.length}');
      if (tasks.isEmpty) return;
      final id = asStrOr(tasks.first['id']);
      final b = Bundle(asMap(await api.getJson('/api/my/tasks/$id/bundle')));
      expect(b.task.id, id);
      expect(b.points, isNotEmpty);
      expect(b.points.every((p) => p.pointId.isNotEmpty && p.code.isNotEmpty), isTrue);
      final seqs = b.points.map((p) => p.seq).toList();
      expect(seqs, [...seqs]..sort());
      expect(b.qc.minDwellSeconds, greaterThan(0));
      // ignore: avoid_print
      print('bundle: ${b.points.length} points, ${b.groups.length} groups, ${b.instruments.length} instruments, '
          'min dwell ${b.qc.minDwellSeconds}s');
      for (final g in b.groups.where((g) => g.photo != null).take(1)) {
        final bytes = await api.getBytes('/api/files/${g.photo!.sha256}/thumb', query: {'max': '1600'});
        expect(bytes.take(2), [0xFF, 0xD8], reason: 'JPEG thumbnail');
      }
    } finally {
      try {
        await api.postJson('/api/auth/logout', {});
      } catch (_) {}
      api.close();
    }
  }, skip: skip, timeout: const Timeout(Duration(minutes: 2)));
}
