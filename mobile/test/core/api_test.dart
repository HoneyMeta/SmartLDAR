import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:smartldar/core/api.dart';
import 'package:smartldar/core/time.dart';

void main() {
  group('errors', () {
    test('nested error body', () {
      final e = parseError(400, utf8.encode('{"error":{"code":"device_conflict","message":"设备已登记给其他用户","field":"id"}}'));
      expect(e.status, 400);
      expect(e.code, 'device_conflict');
      expect(e.message, '设备已登记给其他用户');
      expect(e.field, 'id');
      expect(e.isRetryable, isFalse);
    });

    test('flat error body and non-JSON bodies', () {
      final e = parseError(403, utf8.encode('{"error":"forbidden","message":"没有权限"}'));
      expect((e.code, e.message), ('forbidden', '没有权限'));
      final g = parseError(502, utf8.encode('<html>bad gateway</html>'));
      expect(g.code, 'http_502');
      expect(g.isRetryable, isTrue);
    });

    test('client maps statuses and network failures', () async {
      var unauthorized = 0;
      final api = ApiClient(
        baseUrl: 'http://10.0.0.5:18650/',
        token: 'tkn',
        client: MockClient((req) async {
          expect(req.headers['Authorization'], 'Bearer tkn');
          return switch (req.url.path) {
            '/api/ok' => http.Response('{"a":1}', 200),
            '/api/gone' => http.Response.bytes(utf8.encode('{"error":{"code":"unauthorized","message":"登录已过期"}}'), 401),
            '/api/busy' => http.Response('', 503),
            _ => throw http.ClientException('connection refused'),
          };
        }),
      )..onUnauthorized = () => unauthorized++;
      expect(await api.getJson('/api/ok'), {'a': 1});
      await expectLater(api.getJson('/api/gone'), throwsA(isA<ApiException>().having((e) => e.isUnauthorized, '401', isTrue)));
      expect(unauthorized, 1);
      await expectLater(api.postJson('/api/busy', {}), throwsA(isA<ApiException>().having((e) => e.isRetryable, 'retryable', isTrue)));
      await expectLater(api.getJson('/api/x'), throwsA(isA<ApiException>().having((e) => e.isNetwork, 'network', isTrue)));
    });
  });

  test('server URL normalisation', () {
    expect(normalizeServerUrl(' 192.168.1.20:18650/ '), 'http://192.168.1.20:18650');
    expect(normalizeServerUrl('https://ldar.example.com'), 'https://ldar.example.com');
    expect(ApiClient(baseUrl: 'http://h:1/base/').uri('/api/a', {'q': '1'}).toString(), 'http://h:1/base/api/a?q=1');
  });

  test('RFC 3339 with local offset, seconds truncated', () {
    final t = DateTime(2026, 12, 21, 9, 0, 5, 678);
    final s = rfc3339(truncSeconds(t));
    expect(s, matches(RegExp(r'^2026-12-21T09:00:05[+-]\d\d:\d\d$')));
    expect(DateTime.parse(s).millisecondsSinceEpoch, DateTime(2026, 12, 21, 9, 0, 5).millisecondsSinceEpoch);
  });
}
