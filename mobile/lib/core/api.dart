import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:http/http.dart' as http;

import 'json.dart';

/// An error from the server or the network. [status] is 0 for network failures.
class ApiException implements Exception {
  ApiException(this.status, this.code, this.message, {this.field});

  factory ApiException.network(Object error) => ApiException(0, 'network', error.toString());

  final int status;
  final String code;
  final String message;
  final String? field;

  bool get isNetwork => status == 0;
  bool get isUnauthorized => status == 401;

  /// Worth retrying later: network trouble, timeouts, server-side failures.
  bool get isRetryable => status == 0 || status == 408 || status == 429 || status >= 500;

  @override
  String toString() => status == 0 ? message : '$message ($code, HTTP $status)';
}

/// Normalizes what the user typed as the server address: adds `http://` when the scheme is
/// missing and drops trailing slashes.
String normalizeServerUrl(String input) {
  var s = input.trim();
  if (s.isEmpty) return s;
  if (!s.startsWith('http://') && !s.startsWith('https://')) s = 'http://$s';
  while (s.endsWith('/')) {
    s = s.substring(0, s.length - 1);
  }
  return s;
}

/// Thin JSON client for the SmartLDAR API (docs/mobile-api.md). Bearer authentication.
class ApiClient {
  ApiClient({http.Client? client, this.baseUrl = '', this.token, this.timeout = const Duration(seconds: 30)})
      : _client = client ?? http.Client();

  final http.Client _client;
  String baseUrl;
  String? token;
  final Duration timeout;

  /// Called on any 401 response (token expired or revoked).
  void Function()? onUnauthorized;

  Uri uri(String path, [Map<String, String>? query]) {
    final base = Uri.parse(normalizeServerUrl(baseUrl));
    final full = base.replace(path: '${base.path}$path', queryParameters: query == null || query.isEmpty ? null : query);
    return full;
  }

  Map<String, String> _headers({bool json = false}) => {
        if (json) 'Content-Type': 'application/json; charset=utf-8',
        'Accept': 'application/json',
        if (token != null && token!.isNotEmpty) 'Authorization': 'Bearer $token',
      };

  Future<Object?> getJson(String path, {Map<String, String>? query}) async {
    final res = await _send(() => _client.get(uri(path, query), headers: _headers()));
    return _decode(res);
  }

  Future<Object?> postJson(String path, Object? body, {Duration? timeout}) async {
    final res = await _send(
      () => _client.post(uri(path), headers: _headers(json: true), body: utf8.encode(jsonEncode(body))),
      timeout: timeout,
    );
    return _decode(res);
  }

  /// Raw bytes (photos). Throws [ApiException] on non-2xx.
  Future<List<int>> getBytes(String path, {Map<String, String>? query}) async {
    final res = await _send(() => _client.get(uri(path, query), headers: _headers()), timeout: const Duration(seconds: 120));
    _check(res);
    return res.bodyBytes;
  }

  /// `POST /api/files` (multipart field `file`). Returns `{"sha256","size","name"}`.
  Future<JsonMap> uploadFile(String filePath, {String? filename}) async {
    final res = await _send(() async {
      final req = http.MultipartRequest('POST', uri('/api/files'));
      req.headers.addAll(_headers());
      req.files.add(await http.MultipartFile.fromPath('file', filePath, filename: filename));
      return http.Response.fromStream(await _client.send(req));
    }, timeout: const Duration(minutes: 5));
    return asMap(_decode(res));
  }

  Future<http.Response> _send(Future<http.Response> Function() f, {Duration? timeout}) async {
    try {
      return await f().timeout(timeout ?? this.timeout);
    } on TimeoutException catch (e) {
      throw ApiException.network(e);
    } on SocketException catch (e) {
      throw ApiException.network(e);
    } on HandshakeException catch (e) {
      throw ApiException.network(e);
    } on HttpException catch (e) {
      throw ApiException.network(e);
    } on http.ClientException catch (e) {
      throw ApiException.network(e);
    }
  }

  void _check(http.Response res) {
    if (res.statusCode >= 200 && res.statusCode < 300) return;
    if (res.statusCode == 401) onUnauthorized?.call();
    throw parseError(res.statusCode, res.bodyBytes);
  }

  Object? _decode(http.Response res) {
    _check(res);
    if (res.bodyBytes.isEmpty) return null;
    try {
      return jsonDecode(utf8.decode(res.bodyBytes));
    } on FormatException {
      throw ApiException(res.statusCode, 'bad_response', '服务器返回的不是 JSON');
    }
  }

  void close() => _client.close();
}

/// Parses the error body `{"error":{"code","message","field"}}`; also accepts the flat form
/// `{"error":"code","message":"..."}`.
ApiException parseError(int status, List<int> body) {
  Object? decoded;
  try {
    decoded = jsonDecode(utf8.decode(body, allowMalformed: true));
  } on FormatException {
    decoded = null;
  }
  final m = asMap(decoded);
  final e = m['error'];
  if (e is Map) {
    final em = asMap(e);
    return ApiException(status, asStrOr(em['code'], 'http_$status'), asStrOr(em['message'], 'HTTP $status'),
        field: asStr(em['field']));
  }
  if (e is String) {
    return ApiException(status, e, asStrOr(m['message'], e), field: asStr(m['field']));
  }
  return ApiException(status, 'http_$status', 'HTTP $status');
}
