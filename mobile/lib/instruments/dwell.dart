import '../core/time.dart';
import 'driver.dart';

/// One raw sample kept for the `raw` field of a detection.
class RawPoint {
  const RawPoint(this.t, this.v);

  final DateTime t;
  final double v;

  Map<String, Object?> toJson() => {'t': rfc3339(t, millis: true), 'v': v};
}

/// Outcome of one dwell (docs/instruments.md §1.2).
class DwellResult {
  const DwellResult({
    required this.startedAt,
    required this.endedAt,
    required this.max,
    required this.flameout,
    required this.flameoutReason,
    required this.raw,
    required this.sampleCount,
    required this.validCount,
  });

  final DateTime startedAt;
  final DateTime endedAt;

  /// Maximum valid reading during the dwell; null when there was none.
  final double? max;
  final bool flameout;
  final String? flameoutReason;
  final List<RawPoint> raw;
  final int sampleCount;
  final int validCount;

  Duration get duration => endedAt.difference(startedAt);

  List<Map<String, Object?>> rawJson() => raw.map((p) => p.toJson()).toList();
}

/// Records the readings of one channel between start and stop: keeps every sample, the maximum
/// valid value, and a sticky flame-out flag that only a new start clears.
class DwellRecorder {
  DwellRecorder({this.channel = DetectorChannel.fid, DateTime Function()? clock}) : _clock = clock ?? DateTime.now;

  DetectorChannel channel;
  final DateTime Function() _clock;

  DateTime? _startedAt;
  final List<RawPoint> _raw = [];
  double? _max;
  bool _flameout = false;
  String? _reason;
  int _samples = 0;
  int _valid = 0;

  bool get running => _startedAt != null;
  DateTime? get startedAt => _startedAt;
  double? get currentMax => _max;
  bool get flameout => _flameout;
  int get sampleCount => _samples;

  Duration get elapsed => _startedAt == null ? Duration.zero : _clock().difference(_startedAt!);

  void start() {
    _startedAt = _clock();
    _raw.clear();
    _max = null;
    _flameout = false;
    _reason = null;
    _samples = 0;
    _valid = 0;
  }

  void add(InstrumentSample s) {
    if (!running) return;
    final v = s.value(channel);
    if (s.flameout(channel)) {
      _markFlameout(isFlameoutValue(v) ? 'sentinel' : 'status');
    }
    if (v == null) return;
    _samples++;
    if (!v.isFinite) return; // cannot be encoded in JSON, never a valid reading
    _raw.add(RawPoint(s.time, v));
    if (isFlameoutValue(v)) return;
    _valid++;
    if (_max == null || v > _max!) _max = v;
  }

  /// The link dropped or the instrument stopped mid-dwell.
  void interrupt(String reason) {
    if (running) _markFlameout(reason);
  }

  void _markFlameout(String reason) {
    if (_flameout) return;
    _flameout = true;
    _reason = reason;
  }

  DwellResult stop() {
    final started = _startedAt ?? _clock();
    final r = DwellResult(
      startedAt: started,
      endedAt: _clock(),
      max: _max,
      flameout: _flameout,
      flameoutReason: _reason,
      raw: List.unmodifiable(_raw),
      sampleCount: _samples,
      validCount: _valid,
    );
    _startedAt = null;
    return r;
  }

  void cancel() => _startedAt = null;
}
