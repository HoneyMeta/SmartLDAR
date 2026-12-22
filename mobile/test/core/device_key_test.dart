import 'dart:convert';

import 'package:cryptography/cryptography.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:smartldar/core/device_key.dart';
import 'package:smartldar/core/secret_store.dart';

void main() {
  test('identity is created once per owner and survives a reload', () async {
    final store = MemorySecretStore();
    final a = await DeviceIdentity.loadOrCreate(store, 'demo-detector');
    final b = await DeviceIdentity.loadOrCreate(store, 'demo-detector');
    final other = await DeviceIdentity.loadOrCreate(store, 'demo-repair');
    expect(b.deviceId, a.deviceId);
    expect(b.publicKeyBase64, a.publicKeyBase64);
    expect(other.deviceId, isNot(a.deviceId));
    expect(base64Decode(a.publicKeyBase64), hasLength(32));
    // Only the seed and the id are stored.
    expect(store.values.keys, containsAll(['device_id.demo-detector', 'device_seed.demo-detector']));
    expect(base64Decode(store.values['device_seed.demo-detector']!), hasLength(32));
  });

  test('reset makes a new identity', () async {
    final store = MemorySecretStore();
    final a = await DeviceIdentity.loadOrCreate(store, 'u');
    await DeviceIdentity.reset(store, 'u');
    final b = await DeviceIdentity.loadOrCreate(store, 'u');
    expect(b.deviceId, isNot(a.deviceId));
    expect(b.publicKeyBase64, isNot(a.publicKeyBase64));
  });

  test('envelope: signs the UTF-8 bytes of the exact JSON string (round trip)', () async {
    final id = await DeviceIdentity.loadOrCreate(MemorySecretStore(), 'demo-detector');
    final record = <String, Object?>{
      'id': '7f0c1c9e-2f1d-4b7a-9a51-6f1a2b3c4d5e',
      'point_id': 'p1',
      'kind': 'periodic',
      'method': 'instrument',
      'reading': 12.5,
      'note': '法兰东侧，μmol/mol',
      'raw': [
        {'t': '2026-12-21T09:00:00.250+08:00', 'v': 12.5},
      ],
    };
    final env = await id.envelope(record);
    expect(env['device_id'], id.deviceId);
    final signed = env['signed']! as String;
    expect(jsonDecode(signed), record);
    final sig = env['device_sig']! as String;
    expect(base64Decode(sig), hasLength(64));

    expect(await DeviceIdentity.verify(signed, sig, base64Decode(id.publicKeyBase64)), isTrue);
    // Independent check with the library's verifier, as the server does it.
    final ok = await Ed25519().verify(
      utf8.encode(signed),
      signature: Signature(base64Decode(sig), publicKey: SimplePublicKey(base64Decode(id.publicKeyBase64), type: KeyPairType.ed25519)),
    );
    expect(ok, isTrue);

    // Any change to the signed string breaks the signature.
    expect(await DeviceIdentity.verify(signed.replaceFirst('12.5', '12.6'), sig, base64Decode(id.publicKeyBase64)), isFalse);
    final other = await DeviceIdentity.loadOrCreate(MemorySecretStore(), 'x');
    expect(await DeviceIdentity.verify(signed, sig, base64Decode(other.publicKeyBase64)), isFalse);
  });
}
