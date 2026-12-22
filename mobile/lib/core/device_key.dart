import 'dart:convert';

import 'package:cryptography/cryptography.dart';
import 'package:uuid/uuid.dart';

import 'secret_store.dart';

/// The terminal's Ed25519 identity (docs/mobile-api.md §2). One identity per account on this
/// phone (keyed by the login name, which is known before login), because the server binds a
/// device id to one user. The 32-byte seed is kept only in secure storage.
class DeviceIdentity {
  DeviceIdentity._(this.deviceId, this._keyPair, this.publicKey);

  final String deviceId;
  final SimpleKeyPair _keyPair;
  final List<int> publicKey;

  static final Ed25519 _algo = Ed25519();

  static String _idKey(String owner) => 'device_id.$owner';
  static String _seedKey(String owner) => 'device_seed.$owner';

  /// Loads the identity of [owner], creating and storing a new key pair the first time.
  static Future<DeviceIdentity> loadOrCreate(SecretStore store, String owner) async {
    var id = await store.read(_idKey(owner));
    final seedB64 = await store.read(_seedKey(owner));
    SimpleKeyPair kp;
    if (id != null && seedB64 != null) {
      kp = await _algo.newKeyPairFromSeed(base64Decode(seedB64));
    } else {
      kp = await _algo.newKeyPair();
      final seed = await kp.extractPrivateKeyBytes();
      id = const Uuid().v4();
      await store.write(_seedKey(owner), base64Encode(seed));
      await store.write(_idKey(owner), id);
    }
    final pub = await kp.extractPublicKey();
    return DeviceIdentity._(id, kp, pub.bytes);
  }

  /// Forgets the identity of [owner]; the next [loadOrCreate] makes a new one.
  static Future<void> reset(SecretStore store, String owner) async {
    await store.delete(_idKey(owner));
    await store.delete(_seedKey(owner));
  }

  String get publicKeyBase64 => base64Encode(publicKey);

  /// Signs the UTF-8 bytes of [s]; returns the 64-byte signature as standard base64.
  Future<String> sign(String s) async {
    final sig = await _algo.sign(utf8.encode(s), keyPair: _keyPair);
    return base64Encode(sig.bytes);
  }

  /// Builds the signed upload form `{"signed": s, "device_id", "device_sig"}` of a record.
  Future<Map<String, Object?>> envelope(Map<String, Object?> record) async {
    final s = jsonEncode(record);
    return {'signed': s, 'device_id': deviceId, 'device_sig': await sign(s)};
  }

  /// Verifies a signature against a public key (used by tests and diagnostics).
  static Future<bool> verify(String s, String sigBase64, List<int> publicKey) {
    return _algo.verify(
      utf8.encode(s),
      signature: Signature(base64Decode(sigBase64), publicKey: SimplePublicKey(publicKey, type: KeyPairType.ed25519)),
    );
  }
}
