// EXPEC 3100 (FID + PID) over the instrument's WiFi hotspot, TCP 192.168.1.1:8899.
// Frame layout and commands: docs/instruments.md §2.

import 'dart:async';
import 'dart:io';
import 'dart:typed_data';

import 'driver.dart';

/// CRC-16/MODBUS: reflected polynomial 0xA001, initial value 0xFFFF.
int crc16Modbus(List<int> bytes) {
  var crc = 0xFFFF;
  for (final b in bytes) {
    crc ^= b & 0xFF;
    for (var i = 0; i < 8; i++) {
      crc = (crc & 1) != 0 ? (crc >> 1) ^ 0xA001 : crc >> 1;
    }
  }
  return crc & 0xFFFF;
}

class ExpecFrame {
  const ExpecFrame({required this.address, required this.command, required this.function, required this.data, required this.crcOk});

  final List<int> address;
  final int command;
  final int function;
  final Uint8List data;
  final bool crcOk;
}

class ExpecTelemetry {
  const ExpecTelemetry(this.fid, this.pid);

  final double fid;
  final double pid;
}

/// Encoding and decoding of single frames.
class ExpecCodec {
  static const head = [0x7D, 0x7B];
  static const tail = [0x7D, 0x7D];
  static const address = [0x01, 0xF5, 0x01, 0xF3];

  static const cmdIgnite = 0x3A;
  static const cmdCalibration = 0x3D;
  static const fnExecute = 0x66;
  static const fnRead = 0x55;
  static const fnWriteAck = 0x99;
  static const fnReadReply = 0xAA;

  static const detectorFid = 0x00;
  static const detectorPid = 0x01;

  /// Builds a frame: head, address, command, function, big-endian length, data, CRC (low byte
  /// first, over address..data), tail.
  static Uint8List encode(int command, int function, List<int> data) {
    final body = <int>[...address, command & 0xFF, function & 0xFF, (data.length >> 8) & 0xFF, data.length & 0xFF, ...data];
    final crc = crc16Modbus(body);
    return Uint8List.fromList([...head, ...body, crc & 0xFF, (crc >> 8) & 0xFF, ...tail]);
  }

  static Uint8List ignite() => encode(cmdIgnite, fnExecute, const [0x03]);

  static Uint8List readCalibration(int detector) => encode(cmdCalibration, fnRead, [detector]);

  static Uint8List writeCalibration(int detector, List<double> points) {
    if (points.isEmpty || points.length > 15 || points.any((p) => !p.isFinite)) {
      throw ArgumentError('calibration points: 1-15 finite values');
    }
    final data = BytesBuilder()
      ..addByte(detector)
      ..addByte(points.length);
    for (final p in points) {
      data.add((ByteData(4)..setFloat32(0, p, Endian.big)).buffer.asUint8List());
    }
    return encode(cmdCalibration, fnExecute, data.toBytes());
  }

  static double f32(List<int> b, int offset) {
    final v = ByteData.sublistView(Uint8List.fromList(b.sublist(offset, offset + 4))).getFloat32(0, Endian.big);
    // float32 carries ~7 significant digits; drop the binary noise of the widening.
    return v.isFinite ? double.parse(v.toStringAsPrecision(7)) : v;
  }

  /// FID/PID of a telemetry frame, or null when the frame is a command reply or too short.
  static ExpecTelemetry? telemetry(ExpecFrame f) {
    if (f.function == fnWriteAck || f.function == fnReadReply) return null;
    if (f.data.length < 8) return null;
    return ExpecTelemetry(f32(f.data, 0), f32(f.data, 4));
  }

  /// Result of a calibration write: true when the instrument answered 0x88.
  static bool? writeAckOk(ExpecFrame f) {
    if (f.function != fnWriteAck || f.data.isEmpty) return null;
    return f.data[0] == 0x88;
  }

  /// Calibration points of a read reply.
  static List<double>? readReplyPoints(ExpecFrame f) {
    if (f.function != fnReadReply || f.data.length < 2) return null;
    final n = f.data[1];
    if (n < 1 || n > 15 || f.data.length < 2 + 4 * n) return null;
    return [for (var i = 0; i < n; i++) f32(f.data, 2 + 4 * i)];
  }
}

/// Reassembles frames from the TCP byte stream: partial frames, several frames per read,
/// garbage between frames and bad tails are all handled by resynchronising on the next head.
class ExpecFrameDecoder {
  static const maxData = 1024;
  static const maxBuffer = 64 * 1024;

  final List<int> _buf = [];
  int crcErrors = 0;
  int discardedBytes = 0;

  void reset() {
    _buf.clear();
    crcErrors = 0;
    discardedBytes = 0;
  }

  int get pending => _buf.length;

  List<ExpecFrame> add(List<int> bytes) {
    _buf.addAll(bytes);
    final out = <ExpecFrame>[];
    while (true) {
      final h = _findHead();
      if (h < 0) {
        // Keep a trailing 0x7D: it may be the first half of the next head.
        final keep = _buf.isNotEmpty && _buf.last == 0x7D ? 1 : 0;
        discardedBytes += _buf.length - keep;
        _buf.removeRange(0, _buf.length - keep);
        break;
      }
      if (h > 0) {
        discardedBytes += h;
        _buf.removeRange(0, h);
      }
      if (_buf.length < 10) break;
      final n = (_buf[8] << 8) | _buf[9];
      if (n > maxData) {
        _skip(1);
        continue;
      }
      final total = n + 14;
      if (_buf.length < total) break;
      if (_buf[total - 2] != 0x7D || _buf[total - 1] != 0x7D) {
        _skip(1);
        continue;
      }
      final body = _buf.sublist(2, 10 + n);
      final crc = _buf[10 + n] | (_buf[11 + n] << 8);
      final ok = crc16Modbus(body) == crc;
      if (!ok) crcErrors++;
      out.add(ExpecFrame(
        address: _buf.sublist(2, 6),
        command: _buf[6],
        function: _buf[7],
        data: Uint8List.fromList(_buf.sublist(10, 10 + n)),
        crcOk: ok,
      ));
      _buf.removeRange(0, total);
    }
    if (_buf.length > maxBuffer) {
      discardedBytes += _buf.length - maxBuffer;
      _buf.removeRange(0, _buf.length - maxBuffer);
    }
    return out;
  }

  void _skip(int n) {
    discardedBytes += n;
    _buf.removeRange(0, n);
  }

  int _findHead() {
    for (var i = 0; i + 1 < _buf.length; i++) {
      if (_buf[i] == 0x7D && _buf[i + 1] == 0x7B) return i;
    }
    return -1;
  }
}

/// A bidirectional byte stream (a TCP socket on the phone, a fake in tests).
abstract class ByteLink {
  Stream<List<int>> get input;
  void send(List<int> bytes);
  Future<void> close();
}

typedef ByteLinkFactory = Future<ByteLink> Function(String host, int port, Duration timeout);

class _SocketLink implements ByteLink {
  _SocketLink(this._s);

  final Socket _s;

  @override
  Stream<List<int>> get input => _s;

  @override
  void send(List<int> bytes) => _s.add(bytes);

  @override
  Future<void> close() async => _s.destroy();
}

Future<ByteLink> connectTcp(String host, int port, Duration timeout) async =>
    _SocketLink(await Socket.connect(host, port, timeout: timeout));

class Expec3100Driver extends DriverBase {
  Expec3100Driver({
    this.host = '192.168.1.1',
    this.port = 8899,
    ByteLinkFactory? linkFactory,
    this.reconnectDelay = const Duration(seconds: 5),
    this.igniteTimeout = const Duration(seconds: 5),
    this.beforeConnect,
    this.afterDisconnect,
    DateTime Function()? clock,
  })  : _factory = linkFactory ?? connectTcp,
        _clock = clock ?? DateTime.now;

  final String host;
  final int port;
  final ByteLinkFactory _factory;
  final Duration reconnectDelay;
  final Duration igniteTimeout;

  /// Hooks to bind the app to the instrument's WiFi (it has no internet, so Android may
  /// otherwise route the socket over mobile data).
  final Future<void> Function()? beforeConnect;
  final Future<void> Function()? afterDisconnect;
  final DateTime Function() _clock;

  final decoder = ExpecFrameDecoder();
  ByteLink? _link;
  StreamSubscription<List<int>>? _sub;
  Timer? _retry;
  bool _wanted = false;
  bool _opening = false;
  Completer<bool>? _ignition;

  /// Calibration replies (kept for a later maintenance page).
  final _replies = StreamController<ExpecFrame>.broadcast();
  Stream<ExpecFrame> get replies => _replies.stream;

  @override
  String get kind => 'expec3100';

  @override
  String get label => '$host:$port';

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
      await beforeConnect?.call();
      final link = await _factory(host, port, const Duration(seconds: 5));
      if (!_wanted || disposed) {
        await link.close();
        return;
      }
      _link = link;
      decoder.reset();
      _sub = link.input.listen(_onBytes, onError: (Object e) => _lost(e.toString()), onDone: () => _lost('closed'));
      setState(DriverState.connected);
    } catch (e) {
      setState(DriverState.disconnected, error: e.toString());
      _scheduleRetry();
    } finally {
      _opening = false;
    }
  }

  void _lost(String reason) {
    final link = _link;
    _link = null;
    unawaited(_sub?.cancel());
    _sub = null;
    if (link != null) unawaited(link.close());
    _failIgnition();
    setState(DriverState.disconnected, error: reason);
    _scheduleRetry();
  }

  void _scheduleRetry() {
    if (!_wanted || disposed) return;
    _retry?.cancel();
    _retry = Timer(reconnectDelay, () => unawaited(_open()));
  }

  void _onBytes(List<int> bytes) {
    for (final f in decoder.add(bytes)) {
      final t = ExpecCodec.telemetry(f);
      if (t != null) {
        emit(InstrumentSample(time: _clock(), fid: t.fid, pid: t.pid));
        if (!isFlameoutValue(t.fid)) {
          final c = _ignition;
          _ignition = null;
          if (c != null && !c.isCompleted) c.complete(true);
        }
      } else if (f.crcOk && !_replies.isClosed) {
        _replies.add(f);
      }
    }
  }

  void _failIgnition() {
    final c = _ignition;
    _ignition = null;
    if (c != null && !c.isCompleted) c.complete(false);
  }

  /// Sends a raw command frame.
  bool send(List<int> frame) {
    final link = _link;
    if (link == null) return false;
    link.send(frame);
    return true;
  }

  @override
  Future<bool> ignite() async {
    if (_link == null) return false;
    final c = Completer<bool>();
    _ignition = c;
    send(ExpecCodec.ignite());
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
    _link = null;
    await _sub?.cancel();
    _sub = null;
    if (link != null) await link.close();
    _failIgnition();
    try {
      await afterDisconnect?.call();
    } catch (_) {
      // best effort
    }
    setState(DriverState.disconnected);
  }

  @override
  Future<void> dispose() async {
    await super.dispose();
    await _replies.close();
  }
}
