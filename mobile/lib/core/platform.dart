import 'dart:async';
import 'dart:io';

import 'package:flutter/services.dart';

/// Small Android hooks implemented in MainActivity.kt, so no extra plugin is needed for them.
class PlatformInfo {
  static const _device = MethodChannel('smartldar/device');
  static const _network = EventChannel('smartldar/network_events');

  /// Manufacturer and model, sent as the device name when the key is registered.
  static Future<String> deviceName() async {
    if (!Platform.isAndroid) return Platform.operatingSystem;
    try {
      final name = (await _device.invokeMethod<String>('name'))?.trim() ?? '';
      return name.isEmpty ? 'Android' : name;
    } catch (_) {
      return 'Android';
    }
  }

  /// True each time the phone's default network becomes available, false when it is lost.
  static Stream<bool> networkChanges() {
    if (!Platform.isAndroid) return const Stream.empty();
    return _network.receiveBroadcastStream().map((e) => e == true).handleError((Object _) {});
  }
}
