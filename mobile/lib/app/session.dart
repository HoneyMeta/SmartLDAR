import 'dart:async';
import 'dart:convert';

import 'package:flutter/foundation.dart';

import '../core/api.dart';
import '../core/device_key.dart';
import '../core/json.dart';
import '../core/secret_store.dart';
import '../data/db.dart';

/// Permission points the app checks (server: internal/auth/perm.go).
class Perm {
  static const ledgerRead = 'ledger.read';
  static const ledgerWrite = 'ledger.write';
  static const detectRead = 'detect.read';
  static const detectWrite = 'detect.write';
  static const repairWrite = 'repair.write';
  static const qcWrite = 'qc.write';
}

class UserInfo {
  UserInfo(this.json);

  final JsonMap json;

  String get id => asStrOr(json['id']);
  String get username => asStrOr(json['username']);
  String get name => asStrOr(json['name'], username);
  String get orgId => asStrOr(json['org_id']);
  bool get mustChangePassword => asBool(json['must_change_password']) ?? false;
  List<String> get enterprises => asList(json['enterprises']).map((e) => asStrOr(e)).toList();

  bool can(String perm) => asBool(asMap(json['perms'])[perm]) ?? false;
}

/// Login state: server address, bearer token (secure storage), current user and the device
/// identity used to sign uploads.
class Session extends ChangeNotifier {
  Session({required this.db, required this.secrets, required this.api, this.deviceName = 'Android'}) {
    api.onUnauthorized = _onUnauthorized;
  }

  final AppDatabase db;
  final SecretStore secrets;
  final ApiClient api;
  final String deviceName;

  static const _tokenKey = 'token';

  String serverUrl = '';
  UserInfo? user;
  DeviceIdentity? device;

  /// Set when the server answered 401; the login page explains it.
  bool expired = false;

  bool get loggedIn => user != null && (api.token?.isNotEmpty ?? false);

  Future<void> restore() async {
    serverUrl = await db.getKv('server_url') ?? '';
    api.baseUrl = serverUrl;
    final tok = await secrets.read(_tokenKey);
    final uj = await db.getKv('user');
    if (tok != null && uj != null) {
      api.token = tok;
      user = UserInfo(asMap(jsonDecode(uj)));
      device = await DeviceIdentity.loadOrCreate(secrets, _deviceKey(user!.username));
    }
    notifyListeners();
  }

  static String _deviceKey(String username) => username.trim().toLowerCase();

  Future<void> setServerUrl(String url) async {
    serverUrl = normalizeServerUrl(url);
    api.baseUrl = serverUrl;
    await db.setKv('server_url', serverUrl);
    notifyListeners();
  }

  /// Logs in with kind "mobile" and registers the device key (docs/mobile-api.md §1, §2).
  Future<void> login(String server, String username, String password) async {
    await setServerUrl(server);
    final dev = await DeviceIdentity.loadOrCreate(secrets, _deviceKey(username));
    api.token = null;
    final res = asMap(await api.postJson('/api/auth/login', {
      'username': username.trim(),
      'password': password,
      'kind': 'mobile',
      'device_id': dev.deviceId,
    }));
    final token = asStr(res['token']);
    if (token == null || token.isEmpty) throw ApiException(200, 'no_token', '服务器没有返回令牌');
    api.token = token;
    await secrets.write(_tokenKey, token);
    user = UserInfo(asMap(res['user']));
    await db.setKv('user', jsonEncode(user!.json));
    device = dev;
    expired = false;
    notifyListeners();
    unawaited(registerDevice().then((_) {}, onError: (Object _) {}));
  }

  /// Refreshes the user and permissions; quietly ignores network failures (offline start).
  Future<void> refreshMe() async {
    if (!loggedIn) return;
    try {
      final res = asMap(await api.getJson('/api/auth/me'));
      user = UserInfo(asMap(res['user']));
      await db.setKv('user', jsonEncode(user!.json));
      notifyListeners();
    } on ApiException catch (e) {
      if (!e.isNetwork && !e.isUnauthorized) rethrow;
    }
  }

  String _regKey(String deviceId) => 'device_registered.$deviceId';

  Future<bool> isDeviceRegistered() async {
    final d = device;
    return d != null && await db.getKv(_regKey(d.deviceId)) == '1';
  }

  Future<void> forgetDeviceRegistration() async {
    final d = device;
    if (d != null) await db.setKv(_regKey(d.deviceId), null);
  }

  /// `POST /api/devices`. Returns true when the server knows this key. A server without the
  /// endpoint (404) returns false and uploads go unsigned.
  Future<bool> registerDevice() async {
    var d = device;
    if (d == null || !loggedIn) return false;
    if (await isDeviceRegistered()) return true;
    Future<void> post(DeviceIdentity d) =>
        api.postJson('/api/devices', {'id': d.deviceId, 'name': deviceName, 'public_key': d.publicKeyBase64});
    try {
      await post(d);
    } on ApiException catch (e) {
      if (e.status == 404) return false;
      if (e.code != 'device_conflict') rethrow;
      // The id is bound to another key or account: start over with a fresh identity.
      await DeviceIdentity.reset(secrets, _deviceKey(user!.username));
      d = await DeviceIdentity.loadOrCreate(secrets, _deviceKey(user!.username));
      device = d;
      await post(d);
    }
    await db.setKv(_regKey(d.deviceId), '1');
    notifyListeners();
    return true;
  }

  Future<void> logout() async {
    if (loggedIn) {
      try {
        await api.postJson('/api/auth/logout', const <String, Object?>{}, timeout: const Duration(seconds: 5));
      } catch (_) {
        // offline logout is fine: the token is dropped locally
      }
    }
    await _clear();
  }

  void _onUnauthorized() {
    if (!loggedIn) return;
    expired = true;
    unawaited(_clear());
  }

  /// Drops the token and the user; queued uploads stay on the phone.
  Future<void> _clear() async {
    api.token = null;
    user = null;
    device = null;
    await secrets.delete(_tokenKey);
    await db.setKv('user', null);
    notifyListeners();
  }
}
