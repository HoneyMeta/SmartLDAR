import 'dart:async';

/// Flame-out / stopped sentinel shared by both instruments (docs/instruments.md §1.1).
const double flameoutSentinel = -99.0;

bool isFlameoutValue(double? v) => v != null && (v - flameoutSentinel).abs() <= 1e-6;

enum DetectorChannel { fid, pid }

DetectorChannel channelForDetectorType(String? detectorType) =>
    detectorType?.toUpperCase() == 'PID' ? DetectorChannel.pid : DetectorChannel.fid;

/// One telemetry sample. A null value means that detector reported nothing. [fidOk]/[pidOk]
/// carry the instrument's own status word when it has one (THB8021); null means unknown.
class InstrumentSample {
  const InstrumentSample({
    required this.time,
    this.fid,
    this.pid,
    this.fidOk,
    this.pidOk,
    this.lat,
    this.lon,
  });

  final DateTime time;
  final double? fid;
  final double? pid;
  final bool? fidOk;
  final bool? pidOk;
  final double? lat;
  final double? lon;

  double? value(DetectorChannel c) => c == DetectorChannel.fid ? fid : pid;
  bool? ok(DetectorChannel c) => c == DetectorChannel.fid ? fidOk : pidOk;

  /// True when this sample says the detector of [c] is not operating.
  bool flameout(DetectorChannel c) => isFlameoutValue(value(c)) || ok(c) == false;

  bool get hasFix => lat != null && lon != null && (lat != 0 || lon != 0);
}

enum DriverState { disconnected, connecting, connected }

/// A connected instrument. Implementations: EXPEC 3100 (TCP), THB8021 (BLE), simulated.
abstract class InstrumentDriver {
  /// `expec3100`, `thb8021` or `simulated`.
  String get kind;

  /// Human-readable identity (address, BLE name).
  String get label;

  Stream<InstrumentSample> get samples;
  Stream<DriverState> get states;
  DriverState get state;
  String? get lastError;

  Future<void> connect();
  Future<void> disconnect();

  /// Sends the ignite command and reports whether the detector came up.
  Future<bool> ignite();

  Future<void> dispose();
}

/// Shared plumbing for drivers.
abstract class DriverBase implements InstrumentDriver {
  final _samples = StreamController<InstrumentSample>.broadcast();
  final _states = StreamController<DriverState>.broadcast();
  DriverState _state = DriverState.disconnected;
  String? _lastError;
  bool _disposed = false;

  @override
  Stream<InstrumentSample> get samples => _samples.stream;

  @override
  Stream<DriverState> get states => _states.stream;

  @override
  DriverState get state => _state;

  @override
  String? get lastError => _lastError;

  bool get disposed => _disposed;

  void setState(DriverState s, {String? error}) {
    if (error != null) _lastError = error;
    if (s == DriverState.connected) _lastError = null;
    if (_state == s && error == null) return;
    _state = s;
    if (!_states.isClosed) _states.add(s);
  }

  void emit(InstrumentSample s) {
    if (!_samples.isClosed) _samples.add(s);
  }

  @override
  Future<void> dispose() async {
    if (_disposed) return;
    _disposed = true;
    await disconnect();
    await _samples.close();
    await _states.close();
  }
}
