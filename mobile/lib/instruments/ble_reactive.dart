import 'dart:async';
import 'dart:io';

import 'package:flutter_reactive_ble/flutter_reactive_ble.dart';
import 'package:permission_handler/permission_handler.dart';

import 'thb8021.dart';

/// THB8021 transport on flutter_reactive_ble (BSD-3-Clause).
class ReactiveBleTransport implements ThbTransport {
  ReactiveBleTransport([FlutterReactiveBle? ble]) : _ble = ble ?? FlutterReactiveBle();

  final FlutterReactiveBle _ble;

  static final service = Uuid.parse('fff0');
  static final telemetry = Uuid.parse('fff1');
  static final command = Uuid.parse('fff2');

  /// Asks for the runtime permissions BLE needs (Android 12+: scan/connect; older: location).
  static Future<bool> ensurePermissions() async {
    if (!Platform.isAndroid) return true;
    final res = await [Permission.bluetoothScan, Permission.bluetoothConnect, Permission.locationWhenInUse].request();
    final scan = res[Permission.bluetoothScan];
    final conn = res[Permission.bluetoothConnect];
    final loc = res[Permission.locationWhenInUse];
    final newApi = (scan?.isGranted ?? false) && (conn?.isGranted ?? false);
    return newApi || (loc?.isGranted ?? false);
  }

  @override
  Stream<BleDevice> scan() => _ble
      .scanForDevices(withServices: const [], scanMode: ScanMode.lowLatency)
      .where((d) => isThbName(d.name))
      .map((d) => BleDevice(d.id, d.name, d.rssi));

  @override
  Future<BleLink> connect(String deviceId) async {
    final link = _ReactiveLink(_ble, deviceId);
    try {
      await link.open();
    } catch (_) {
      await link.close();
      rethrow;
    }
    return link;
  }
}

class _ReactiveLink implements BleLink {
  _ReactiveLink(this._ble, this._id);

  final FlutterReactiveBle _ble;
  final String _id;
  final _ctrl = StreamController<List<int>>.broadcast();
  StreamSubscription<ConnectionStateUpdate>? _conn;
  StreamSubscription<List<int>>? _notify;
  Characteristic? _write;
  bool _withResponse = true;

  Future<void> open() async {
    final up = Completer<void>();
    _conn = _ble.connectToDevice(id: _id, connectionTimeout: const Duration(seconds: 20)).listen((u) {
      if (u.connectionState == DeviceConnectionState.connected) {
        if (!up.isCompleted) up.complete();
      } else if (u.connectionState == DeviceConnectionState.disconnected) {
        if (!up.isCompleted) {
          up.completeError(StateError('BLE disconnected'));
        } else {
          unawaited(_ctrl.close());
        }
      }
    }, onError: (Object e) {
      if (!up.isCompleted) {
        up.completeError(e);
      } else {
        unawaited(_ctrl.close());
      }
    });
    await up.future.timeout(const Duration(seconds: 25));
    await _ble.discoverAllServices(_id);
    final services = await _ble.getDiscoveredServices(_id);
    final svc = services.where((s) => s.id.expanded == ReactiveBleTransport.service.expanded).firstOrNull;
    if (svc == null) throw StateError('FFF0 service not found');
    Characteristic? find(Uuid id, bool Function(Characteristic) ok) =>
        svc.characteristics.where((c) => c.id.expanded == id.expanded && ok(c)).firstOrNull;
    final notify = find(ReactiveBleTransport.telemetry, (c) => c.isNotifiable || c.isIndicatable);
    final write = find(ReactiveBleTransport.command, (c) => c.isWritableWithResponse || c.isWritableWithoutResponse);
    if (notify == null || write == null) throw StateError('FFF1/FFF2 characteristics not found');
    _write = write;
    _withResponse = write.isWritableWithResponse;
    try {
      await _ble.requestMtu(deviceId: _id, mtu: 185);
    } catch (_) {
      // MTU negotiation is optional; commands fit in 20 bytes.
    }
    _notify = notify.subscribe().listen(_ctrl.add, onError: (Object e) => _ctrl.addError(e), onDone: () {
      unawaited(_ctrl.close());
    });
  }

  @override
  Stream<List<int>> get notifications => _ctrl.stream;

  @override
  Future<void> write(List<int> bytes) async {
    final w = _write;
    if (w == null) throw StateError('not connected');
    await w.write(bytes, withResponse: _withResponse);
  }

  @override
  Future<void> close() async {
    await _notify?.cancel();
    _notify = null;
    await _conn?.cancel();
    _conn = null;
    if (!_ctrl.isClosed) await _ctrl.close();
  }
}
