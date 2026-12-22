// Byte links to instruments and the reconnecting driver base used by the Bluetooth SPP drivers
// (TVA2020, phx42 in the commercial edition). Classic Bluetooth SPP is Android only.

import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:flutter/services.dart';
import 'package:permission_handler/permission_handler.dart';

import 'driver.dart';

/// An open byte stream to an instrument. [incoming] closes when the link drops.
abstract class ByteLink {
  Stream<List<int>> get incoming;
  Future<void> write(List<int> bytes);
  Future<void> close();
}

/// A paired (bonded) classic Bluetooth device.
class SppDevice {
  const SppDevice(this.address, this.name);

  final String address;
  final String name;
}

abstract class SppTransport {
  /// The devices paired in the phone's Bluetooth settings.
  Future<List<SppDevice>> bonded();
  Future<ByteLink> connect(String address);
}

/// SPP over the "smartldar/spp" platform channel (MainActivity.kt). One link at a time.
class ChannelSppTransport implements SppTransport {
  static const _ch = MethodChannel('smartldar/spp');
  static const _data = EventChannel('smartldar/spp_data');

  static Future<bool> ensurePermissions() async {
    if (!Platform.isAndroid) return false;
    final res = await [Permission.bluetoothConnect].request();
    final conn = res[Permission.bluetoothConnect];
    // Before Android 12 the permission does not exist and is reported as granted or restricted.
    return conn == null || conn.isGranted || conn.isRestricted;
  }

  @override
  Future<List<SppDevice>> bonded() async {
    if (!Platform.isAndroid) return const [];
    final list = await _ch.invokeListMethod<Map<Object?, Object?>>('bonded') ?? const [];
    return [for (final m in list) SppDevice('${m['address'] ?? ''}', '${m['name'] ?? ''}')];
  }

  @override
  Future<ByteLink> connect(String address) async {
    if (!Platform.isAndroid) throw UnsupportedError('Bluetooth SPP needs Android');
    final link = _ChannelLink();
    // Listen before connecting so no early bytes are lost.
    link._sub = _data.receiveBroadcastStream().listen(
      (e) {
        if (e is Uint8List) link._ctrl.add(e);
      },
      onError: (Object e) => link._ctrl.addError(e),
      onDone: link._ended,
    );
    try {
      await _ch.invokeMethod<bool>('connect', {'address': address});
    } catch (_) {
      await link.close();
      rethrow;
    }
    return link;
  }
}

class _ChannelLink implements ByteLink {
  final _ctrl = StreamController<List<int>>();
  StreamSubscription<dynamic>? _sub;
  bool _closed = false;

  @override
  Stream<List<int>> get incoming => _ctrl.stream;

  void _ended() {
    if (!_ctrl.isClosed) unawaited(_ctrl.close());
  }

  @override
  Future<void> write(List<int> bytes) async {
    if (_closed) throw StateError('link closed');
    await ChannelSppTransport._ch.invokeMethod<bool>('write', {'bytes': Uint8List.fromList(bytes)});
  }

  @override
  Future<void> close() async {
    if (_closed) return;
    _closed = true;
    await _sub?.cancel();
    try {
      await ChannelSppTransport._ch.invokeMethod<bool>('close');
    } catch (_) {}
    _ended();
  }
}

/// Splits a byte stream into text lines (CR LF, LF or CR). Bytes are read as Latin-1, so no
/// input can fail to decode; an over-long line without a terminator is dropped.
class LineBuffer {
  LineBuffer({this.maxPending = 4096});

  final int maxPending;
  String _pending = '';

  void reset() => _pending = '';

  List<String> add(List<int> bytes) {
    _pending += latin1.decode(bytes, allowInvalid: true);
    final out = <String>[];
    while (true) {
      final i = _pending.indexOf(RegExp(r'[\r\n]'));
      if (i < 0) break;
      final line = _pending.substring(0, i);
      var next = i + 1;
      if (next < _pending.length) {
        final a = _pending[i], b = _pending[next];
        if ((a == '\r' && b == '\n') || (a == '\n' && b == '\r')) next++;
      }
      _pending = _pending.substring(next);
      if (line.trim().isNotEmpty) out.add(line);
    }
    if (_pending.length > maxPending) _pending = '';
    return out;
  }
}

/// A driver on a [ByteLink] that reconnects after drops and confirms ignition from telemetry.
abstract class LinkDriver extends DriverBase {
  LinkDriver({required this.reconnectDelay, required this.igniteTimeout, DateTime Function()? clock}) : clock = clock ?? DateTime.now;

  final Duration reconnectDelay;
  final Duration igniteTimeout;
  final DateTime Function() clock;

  ByteLink? _link;
  StreamSubscription<List<int>>? _sub;
  Timer? _retry;
  bool _wanted = false;
  bool _opening = false;
  Completer<bool>? _ignition;

  /// Opens the link.
  Future<ByteLink> open();

  /// Called once the link is open (start commands, timers).
  Future<void> started();

  /// Called when the link is gone (stop timers).
  void stopped() {}

  /// Handles received bytes.
  void received(List<int> bytes);

  /// The command that ignites the detector.
  List<int> get igniteCommand;

  /// Sent before an intentional disconnect, if any.
  List<int>? get stopCommand => null;

  bool get linked => _link != null;

  @override
  Future<void> connect() async {
    _wanted = true;
    await _open();
  }

  Future<void> _open() async {
    if (_link != null || _opening || disposed || !_wanted) return;
    _opening = true;
    setState(DriverState.connecting);
    try {
      final link = await open();
      if (!_wanted || disposed) {
        await link.close();
        return;
      }
      _link = link;
      _sub = link.incoming.listen(received, onError: (Object e) => _lost(e.toString()), onDone: () => _lost('closed'));
      await started();
      setState(DriverState.connected);
    } catch (e) {
      await _drop();
      setState(DriverState.disconnected, error: e.toString());
      _scheduleRetry();
    } finally {
      _opening = false;
    }
  }

  Future<void> _drop() async {
    final link = _link;
    _link = null;
    stopped();
    await _sub?.cancel();
    _sub = null;
    if (link != null) {
      try {
        await link.close();
      } catch (_) {}
    }
  }

  void _lost(String reason) {
    if (_link == null) return;
    unawaited(_drop());
    _failIgnition();
    setState(DriverState.disconnected, error: reason);
    _scheduleRetry();
  }

  void _scheduleRetry() {
    if (!_wanted || disposed) return;
    _retry?.cancel();
    _retry = Timer(reconnectDelay, () => unawaited(_open()));
  }

  void _failIgnition() {
    final c = _ignition;
    _ignition = null;
    if (c != null && !c.isCompleted) c.complete(false);
  }

  /// Telemetry shows the detector running: completes a pending ignition.
  void ignited() {
    final c = _ignition;
    _ignition = null;
    if (c != null && !c.isCompleted) c.complete(true);
  }

  Future<bool> send(List<int> bytes) async {
    final link = _link;
    if (link == null) return false;
    await link.write(bytes);
    return true;
  }

  @override
  Future<bool> ignite() async {
    if (_link == null) return false;
    final c = Completer<bool>();
    _ignition = c;
    if (!await send(igniteCommand)) return false;
    return c.future.timeout(igniteTimeout, onTimeout: () {
      if (identical(_ignition, c)) _ignition = null;
      return false;
    });
  }

  @override
  Future<void> disconnect() async {
    _wanted = false;
    _retry?.cancel();
    _retry = null;
    final stop = stopCommand;
    if (_link != null && stop != null) {
      try {
        await _link!.write(stop);
      } catch (_) {}
    }
    await _drop();
    _failIgnition();
    setState(DriverState.disconnected);
  }
}
