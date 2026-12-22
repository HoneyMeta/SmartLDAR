// THB8021 (FID + PID + GPS) over BLE: service FFF0, telemetry FFF1 (notify), commands FFF2
// (write). Text protocol: docs/instruments.md §3.

import 'dart:async';
import 'dart:convert';

import 'driver.dart';

/// The closed set of commands the app may send. Each is ASCII text ending in CR LF.
class ThbCommand {
  const ThbCommand._(this.text);

  final String text;

  static const telemetryStart = ThbCommand._('logo start');
  static const telemetryStop = ThbCommand._('logo stop');
  static const telemetryStartAlt = ThbCommand._('log start');
  static const telemetryStopAlt = ThbCommand._('log stop');
  static const detectorPid = ThbCommand._('detector pid');
  static const detectorFid = ThbCommand._('detector fid');
  static const detectorBoth = ThbCommand._('detector pid_fid');
  static const ignite = ThbCommand._('ignite');
  static const pumpOn = ThbCommand._('pump on');
  static const pumpOff = ThbCommand._('pump off');

  List<int> get bytes => ascii.encode('$text\r\n');

  @override
  String toString() => text;
}

enum ThbDetectorMode { pid, fid, both }

ThbCommand thbDetectorCommand(ThbDetectorMode m) => switch (m) {
      ThbDetectorMode.pid => ThbCommand.detectorPid,
      ThbDetectorMode.fid => ThbCommand.detectorFid,
      ThbDetectorMode.both => ThbCommand.detectorBoth,
    };

/// One telemetry line.
class ThbFrame {
  const ThbFrame({
    this.pid,
    this.pidStatus = '',
    this.fid,
    this.fidStatus = '',
    this.lat,
    this.lon,
    this.alt,
    this.accuracy,
    this.satellites,
  });

  final double? pid;
  final String pidStatus;
  final double? fid;
  final String fidStatus;
  final double? lat;
  final double? lon;
  final double? alt;
  final int? accuracy;
  final int? satellites;

  static bool? _ok(String status) => status.isEmpty ? null : status.toUpperCase() == 'OK';

  bool? get pidOk => _ok(pidStatus);
  bool? get fidOk => _ok(fidStatus);

  bool get hasFix => lat != null && lon != null && (lat != 0 || lon != 0);

  /// Whether the detector that decides the ignition state for [mode] is running.
  bool runningFor(ThbDetectorMode mode) {
    final usePid = mode == ThbDetectorMode.pid;
    final v = usePid ? pid : fid;
    final ok = usePid ? pidOk : fidOk;
    return ok == true && v != null && !isFlameoutValue(v);
  }
}

/// Reassembles notifications into lines and parses them (fixed width, fixed width with single
/// separators, or whitespace-delimited).
class ThbLineParser {
  static const widths = [10, 10, 10, 10, 10, 11, 4, 2, 2];
  static const maxPending = 4096;
  static final _terminator = RegExp(r'[\r\n]');
  static final _space = RegExp(r'\s');
  static final _spaces = RegExp(r'\s+');

  String _pending = '';
  int rejected = 0;
  int parsed = 0;

  String get pending => _pending;

  void reset() {
    _pending = '';
    rejected = 0;
    parsed = 0;
  }

  List<ThbFrame> addBytes(List<int> bytes) => addText(latin1.decode(bytes, allowInvalid: true));

  List<ThbFrame> addText(String text) {
    _pending += text;
    final out = <ThbFrame>[];
    while (true) {
      final i = _pending.indexOf(_terminator);
      if (i < 0) break;
      final line = _pending.substring(0, i);
      var next = i + 1;
      if (next < _pending.length) {
        final a = _pending[i], b = _pending[next];
        if ((a == '\r' && b == '\n') || (a == '\n' && b == '\r')) next++;
      }
      _pending = _pending.substring(next);
      if (line.trim().isEmpty) continue;
      final f = parseLine(line);
      if (f == null) {
        rejected++;
      } else {
        parsed++;
        out.add(f);
      }
    }
    if (_pending.length > maxPending) _pending = _pending.substring(_pending.length - maxPending);
    return out;
  }

  /// Parses one line without its terminator; null when it matches none of the layouts.
  static ThbFrame? parseLine(String line) {
    if (line.trim().isEmpty) return null;
    return _fixed(line, separated: false) ?? _fixed(line, separated: true) ?? _delimited(line);
  }

  static ThbFrame? _fixed(String line, {required bool separated}) {
    final fields = <String>[];
    var pos = 0;
    for (var k = 0; k < widths.length; k++) {
      final w = widths[k];
      if (pos + w > line.length) return null;
      fields.add(line.substring(pos, pos + w));
      pos += w;
      if (separated && k < widths.length - 1) {
        if (pos >= line.length || !_space.hasMatch(line[pos])) return null;
        pos++;
      }
    }
    if (line.substring(pos).trim().isNotEmpty) return null;
    return _fromFields(fields);
  }

  static ThbFrame? _delimited(String line) {
    final fields = line.trim().split(_spaces);
    if (fields.length != widths.length) return null;
    return _fromFields(fields);
  }

  static ThbFrame? _fromFields(List<String> raw) {
    final f = raw.map((s) => s.trim()).toList();
    double? num(int i) => f[i].isEmpty ? null : double.tryParse(f[i]);
    int? whole(int i) => f[i].isEmpty ? null : int.tryParse(f[i]);
    for (final i in const [0, 2, 4, 5, 6]) {
      if (f[i].isNotEmpty && num(i) == null) return null;
    }
    for (final i in const [7, 8]) {
      if (f[i].isNotEmpty && whole(i) == null) return null;
    }
    return ThbFrame(
      pid: num(0),
      pidStatus: f[1],
      fid: num(2),
      fidStatus: f[3],
      lat: num(4),
      lon: num(5),
      alt: num(6),
      accuracy: whole(7),
      satellites: whole(8),
    );
  }
}

/// A BLE peripheral found by a scan.
class BleDevice {
  const BleDevice(this.id, this.name, this.rssi);

  final String id;
  final String name;
  final int rssi;
}

/// An open GATT link to the FFF1/FFF2 pair. [notifications] closes when the link drops.
abstract class BleLink {
  Stream<List<int>> get notifications;
  Future<void> write(List<int> bytes);
  Future<void> close();
}

abstract class ThbTransport {
  Stream<BleDevice> scan();
  Future<BleLink> connect(String deviceId);
}

final _thbName = RegExp(r'^THB8021-(\d{6})$');

bool isThbName(String name) => _thbName.hasMatch(name) || name == 'FSC-BT986-LE';

String? thbSerialFromName(String name) => _thbName.firstMatch(name)?.group(1);

class Thb8021Driver extends DriverBase {
  Thb8021Driver({
    required this.transport,
    required this.deviceId,
    this.deviceName = '',
    this.reconnectDelay = const Duration(seconds: 5),
    this.igniteTimeout = const Duration(seconds: 20),
    DateTime Function()? clock,
  }) : _clock = clock ?? DateTime.now;

  final ThbTransport transport;
  final String deviceId;
  final String deviceName;
  final Duration reconnectDelay;
  final Duration igniteTimeout;
  final DateTime Function() _clock;

  final parser = ThbLineParser();
  ThbDetectorMode mode = ThbDetectorMode.both;
  ThbFrame? lastFrame;

  BleLink? _link;
  StreamSubscription<List<int>>? _sub;
  Timer? _retry;
  bool _wanted = false;
  bool _opening = false;
  Completer<bool>? _ignition;

  @override
  String get kind => 'thb8021';

  @override
  String get label => deviceName.isEmpty ? deviceId : deviceName;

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
      final link = await transport.connect(deviceId);
      if (!_wanted || disposed) {
        await link.close();
        return;
      }
      _link = link;
      parser.reset();
      _sub = link.notifications.listen(_onBytes, onError: (Object e) => _lost(e.toString()), onDone: () => _lost('closed'));
      await link.write(ThbCommand.telemetryStart.bytes);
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

  void _onBytes(List<int> bytes) {
    for (final f in parser.addBytes(bytes)) {
      lastFrame = f;
      emit(InstrumentSample(
        time: _clock(),
        fid: f.fid,
        pid: f.pid,
        fidOk: f.fidOk,
        pidOk: f.pidOk,
        lat: f.hasFix ? f.lat : null,
        lon: f.hasFix ? f.lon : null,
      ));
      if (f.runningFor(mode)) {
        final c = _ignition;
        _ignition = null;
        if (c != null && !c.isCompleted) c.complete(true);
      }
    }
  }

  Future<bool> send(ThbCommand c) async {
    final link = _link;
    if (link == null) return false;
    await link.write(c.bytes);
    return true;
  }

  Future<bool> setDetector(ThbDetectorMode m) async {
    final ok = await send(thbDetectorCommand(m));
    if (ok) mode = m;
    return ok;
  }

  Future<bool> pump(bool on) => send(on ? ThbCommand.pumpOn : ThbCommand.pumpOff);

  /// No acknowledgement exists: the ignition counts once telemetry shows the deciding detector
  /// running (docs/instruments.md §3.4).
  @override
  Future<bool> ignite() async {
    if (_link == null) return false;
    final c = Completer<bool>();
    _ignition = c;
    if (!await send(ThbCommand.ignite)) return false;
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
    final link = _link;
    if (link != null) {
      try {
        await link.write(ThbCommand.telemetryStop.bytes);
      } catch (_) {}
    }
    await _drop();
    _failIgnition();
    setState(DriverState.disconnected);
  }
}
