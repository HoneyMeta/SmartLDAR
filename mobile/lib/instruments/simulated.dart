import 'dart:async';
import 'dart:math';

import 'driver.dart';

/// A stand-in instrument for demos and tests. With [period] set it produces a noisy background
/// around [base] and, while [leak] is set, a plume around [leakLevel]. Tests call [push].
class SimulatedDriver extends DriverBase {
  SimulatedDriver({this.period, this.base = 2.0, this.leakLevel = 3500, int seed = 7, DateTime Function()? clock})
      : _rnd = Random(seed),
        _clock = clock ?? DateTime.now;

  final Duration? period;
  final double base;
  final double leakLevel;
  final Random _rnd;
  final DateTime Function() _clock;
  Timer? _timer;
  bool lit = true;
  bool leak = false;

  @override
  String get kind => 'simulated';

  @override
  String get label => 'SIM-0001';

  @override
  Future<void> connect() async {
    setState(DriverState.connected);
    final p = period;
    if (p != null) {
      _timer?.cancel();
      _timer = Timer.periodic(p, (_) => _tick());
    }
  }

  void _tick() {
    if (!lit) {
      push(flameoutSentinel, flameoutSentinel);
      return;
    }
    final noise = _rnd.nextDouble();
    final fid = leak ? leakLevel * (0.8 + 0.4 * noise) : base + noise;
    push(double.parse(fid.toStringAsFixed(1)), double.parse((fid * 0.8).toStringAsFixed(1)));
  }

  /// Emits one sample (tests and the demo timer).
  void push(double? fid, double? pid, {bool? fidOk, bool? pidOk}) {
    if (state != DriverState.connected) return;
    emit(InstrumentSample(time: _clock(), fid: fid, pid: pid, fidOk: fidOk, pidOk: pidOk));
  }

  @override
  Future<bool> ignite() async {
    lit = true;
    return state == DriverState.connected;
  }

  @override
  Future<void> disconnect() async {
    _timer?.cancel();
    _timer = null;
    setState(DriverState.disconnected);
  }
}
