import 'dart:async';
import 'dart:io';

import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';

import 'ble_reactive.dart';
import 'driver.dart';
import 'expec3100.dart';
import 'link.dart';
import 'simulated.dart';
import 'thb8021.dart';

/// Binds the app's sockets to the WiFi network while an EXPEC instrument is connected: its
/// hotspot has no internet, so Android would otherwise prefer mobile data (MainActivity.kt).
class WifiBinder {
  static const _ch = MethodChannel('smartldar/network');

  static Future<void> bind() async {
    if (!Platform.isAndroid) return;
    try {
      await _ch.invokeMethod<bool>('bindWifi');
    } catch (_) {
      // Older devices or no WiFi: the socket simply uses the default route.
    }
  }

  static Future<void> unbind() async {
    if (!Platform.isAndroid) return;
    try {
      await _ch.invokeMethod<bool>('unbind');
    } catch (_) {}
  }
}

/// Classic Bluetooth (SPP) instrument drivers. The commercial edition registers TVA2020 and phx42
/// (lib/main_pro.dart); the open edition has none and hides the section (docs/editions.md).
abstract class SppDrivers {
  /// Whether a paired device with this name is one of the supported instruments.
  bool accepts(String name);

  InstrumentDriver create(SppTransport transport, SppDevice device);
}

/// Keeps the one connected instrument for the whole app, so the link survives navigation.
class InstrumentHub extends ChangeNotifier {
  /// Set before runApp by the commercial entry point; null in the open edition.
  static SppDrivers? spp;

  InstrumentDriver? _driver;
  InstrumentSample? last;
  StreamSubscription<InstrumentSample>? _samples;
  StreamSubscription<DriverState>? _states;
  ThbTransport? _ble;
  SppTransport? _spp;

  InstrumentDriver? get driver => _driver;
  DriverState get state => _driver?.state ?? DriverState.disconnected;
  bool get connected => state == DriverState.connected;

  Stream<InstrumentSample> get samples => _driver?.samples ?? const Stream.empty();

  ThbTransport get bleTransport => _ble ??= ReactiveBleTransport();

  SppTransport get sppTransport => _spp ??= ChannelSppTransport();

  Future<void> use(InstrumentDriver d) async {
    await release();
    _driver = d;
    _samples = d.samples.listen((s) {
      last = s;
      notifyListeners();
    });
    _states = d.states.listen((_) {
      if (!connectedOrConnecting) last = null;
      notifyListeners();
    });
    notifyListeners();
    await d.connect();
  }

  bool get connectedOrConnecting => state != DriverState.disconnected;

  Future<void> connectExpec() => use(Expec3100Driver(beforeConnect: WifiBinder.bind, afterDisconnect: WifiBinder.unbind));

  Future<void> connectThb(BleDevice d) =>
      use(Thb8021Driver(transport: bleTransport, deviceId: d.id, deviceName: d.name));

  /// Classic Bluetooth instruments, chosen from the paired devices by name.
  Future<void> connectSpp(SppDevice d) => use(spp!.create(sppTransport, d));

  Future<void> useSimulator() => use(SimulatedDriver(period: const Duration(milliseconds: 500)));

  Future<void> release() async {
    await _samples?.cancel();
    await _states?.cancel();
    _samples = null;
    _states = null;
    final d = _driver;
    _driver = null;
    last = null;
    if (d != null) await d.dispose();
    notifyListeners();
  }

  @override
  void dispose() {
    unawaited(release());
    super.dispose();
  }
}
