// Fixtures: docs/instruments.md §4.1.
import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:smartldar/instruments/driver.dart';
import 'package:smartldar/instruments/expec3100.dart';

List<int> hex(String s) => s.split(' ').where((x) => x.isNotEmpty).map((x) => int.parse(x, radix: 16)).toList();

const fid12_5 = [0x41, 0x48, 0x00, 0x00];
const pid3_25 = [0x40, 0x50, 0x00, 0x00];
const minus99 = [0xC2, 0xC6, 0x00, 0x00];

/// A telemetry frame (command/function: any non-reply values).
Uint8List telemetryFrame(List<int> fid, List<int> pid) => ExpecCodec.encode(0x30, 0x01, [...fid, ...pid]);

class FakeLink implements ByteLink {
  final ctrl = StreamController<List<int>>();
  final sent = <List<int>>[];
  bool closed = false;

  @override
  Stream<List<int>> get input => ctrl.stream;

  @override
  void send(List<int> bytes) => sent.add(List.of(bytes));

  @override
  Future<void> close() async => closed = true;
}

void main() {
  group('CRC-16/MODBUS', () {
    test('standard check value', () {
      expect(crc16Modbus(ascii.encode('123456789')), 0x4B37);
    });

    test('values of the two documented commands', () {
      expect(crc16Modbus(hex('01 F5 01 F3 3A 66 00 01 03')), 0x044B);
      expect(crc16Modbus(hex('01 F5 01 F3 3D 55 00 01 00')), 0x81B1);
    });
  });

  group('encoding', () {
    test('ignite frame is byte-identical to the documented one', () {
      expect(ExpecCodec.ignite(), hex('7D 7B 01 F5 01 F3 3A 66 00 01 03 4B 04 7D 7D'));
    });

    test('read FID calibration frame', () {
      expect(ExpecCodec.readCalibration(ExpecCodec.detectorFid), hex('7D 7B 01 F5 01 F3 3D 55 00 01 00 B1 81 7D 7D'));
    });

    test('write calibration frame: length 4k+2, big-endian floats, decodes back', () {
      final f = ExpecCodec.writeCalibration(ExpecCodec.detectorPid, [0, 100, 1000]);
      expect(f.length, 14 + 4 * 3 + 2);
      expect(f.sublist(8, 10), [0x00, 14]);
      final frames = ExpecFrameDecoder().add(f);
      expect(frames.single.crcOk, isTrue);
      expect(frames.single.data.sublist(0, 2), [0x01, 3]);
      expect(ExpecCodec.f32(frames.single.data, 6), 100);
      expect(() => ExpecCodec.writeCalibration(0, []), throwsArgumentError);
      expect(() => ExpecCodec.writeCalibration(0, List.filled(16, 1.0)), throwsArgumentError);
    });
  });

  group('decoding', () {
    test('telemetry frame: FID 12.5, PID 3.25', () {
      final frame = telemetryFrame(fid12_5, pid3_25);
      expect(frame.length, 22);
      final f = ExpecFrameDecoder().add(frame).single;
      expect(f.crcOk, isTrue);
      final t = ExpecCodec.telemetry(f)!;
      expect(t.fid, 12.5);
      expect(t.pid, 3.25);
    });

    test('flame-out frame carries the -99 sentinel', () {
      final t = ExpecCodec.telemetry(ExpecFrameDecoder().add(telemetryFrame(minus99, pid3_25)).single)!;
      expect(t.fid, -99);
      expect(isFlameoutValue(t.fid), isTrue);
      expect(isFlameoutValue(t.pid), isFalse);
    });

    test('half frames are reassembled', () {
      final d = ExpecFrameDecoder();
      final frame = telemetryFrame(fid12_5, pid3_25);
      expect(d.add(frame.sublist(0, 7)), isEmpty);
      expect(d.add(frame.sublist(7, 15)), isEmpty);
      final out = d.add(frame.sublist(15));
      expect(out, hasLength(1));
      expect(ExpecCodec.telemetry(out.single)!.fid, 12.5);
      expect(d.pending, 0);
    });

    test('a head split across reads (7D | 7B) is kept', () {
      final d = ExpecFrameDecoder();
      final frame = telemetryFrame(fid12_5, pid3_25);
      expect(d.add([0x00, 0x11, frame[0]]), isEmpty);
      expect(d.add(frame.sublist(1)), hasLength(1));
    });

    test('several frames in one read, with garbage before and between', () {
      final d = ExpecFrameDecoder();
      final out = d.add([
        0x01, 0x02, 0x7D, 0x00, // garbage, including a lone 7D
        ...telemetryFrame(fid12_5, pid3_25),
        0xFF,
        ...telemetryFrame(minus99, pid3_25),
        ...ExpecCodec.ignite(),
      ]);
      expect(out, hasLength(3));
      expect(ExpecCodec.telemetry(out[0])!.fid, 12.5);
      expect(ExpecCodec.telemetry(out[1])!.fid, -99);
      expect(out[2].command, ExpecCodec.cmdIgnite);
      expect(d.discardedBytes, 5);
    });

    test('a bad tail resynchronises on the next head', () {
      final d = ExpecFrameDecoder();
      final broken = telemetryFrame(fid12_5, pid3_25)..[21] = 0x00;
      final out = d.add([...broken, ...telemetryFrame(fid12_5, pid3_25)]);
      expect(out, hasLength(1));
      expect(out.single.crcOk, isTrue);
    });

    test('an absurd length field does not stall the decoder', () {
      final d = ExpecFrameDecoder();
      final out = d.add([0x7D, 0x7B, 0x01, 0xF5, 0x01, 0xF3, 0x30, 0x01, 0xFF, 0xFF, ...telemetryFrame(fid12_5, pid3_25)]);
      expect(out, hasLength(1));
    });

    test('CRC errors are counted; telemetry is still used, replies are not', () {
      final bad = telemetryFrame(fid12_5, pid3_25);
      bad[18] ^= 0xFF;
      final d = ExpecFrameDecoder();
      final f = d.add(bad).single;
      expect(f.crcOk, isFalse);
      expect(d.crcErrors, 1);
      expect(ExpecCodec.telemetry(f)!.fid, 12.5);
    });

    test('replies: write ack 0x88 and read reply points', () {
      final ack = ExpecFrameDecoder().add(ExpecCodec.encode(0x3D, ExpecCodec.fnWriteAck, [0x88])).single;
      expect(ExpecCodec.writeAckOk(ack), isTrue);
      expect(ExpecCodec.telemetry(ack), isNull);
      final nack = ExpecFrameDecoder().add(ExpecCodec.encode(0x3D, ExpecCodec.fnWriteAck, [0x02])).single;
      expect(ExpecCodec.writeAckOk(nack), isFalse);
      final reply = ExpecFrameDecoder()
          .add(ExpecCodec.encode(0x3D, ExpecCodec.fnReadReply, [0x00, 2, ...fid12_5, ...pid3_25]))
          .single;
      expect(ExpecCodec.readReplyPoints(reply), [12.5, 3.25]);
      expect(ExpecCodec.telemetry(reply), isNull);
    });

    test('short frames are not telemetry', () {
      final f = ExpecFrameDecoder().add(ExpecCodec.ignite()).single;
      expect(ExpecCodec.telemetry(f), isNull);
    });
  });

  group('driver', () {
    late List<FakeLink> links;
    late Expec3100Driver driver;

    setUp(() {
      links = [];
      driver = Expec3100Driver(
        reconnectDelay: const Duration(milliseconds: 20),
        igniteTimeout: const Duration(milliseconds: 200),
        linkFactory: (host, port, timeout) async {
          expect((host, port), ('192.168.1.1', 8899));
          final l = FakeLink();
          links.add(l);
          return l;
        },
      );
    });

    tearDown(() => driver.dispose());

    test('connects, emits samples, ignites on a lit telemetry frame', () async {
      await driver.connect();
      expect(driver.state, DriverState.connected);
      final samples = <InstrumentSample>[];
      final sub = driver.samples.listen(samples.add);

      final ignition = driver.ignite();
      await Future<void>.delayed(Duration.zero);
      expect(links.single.sent.single, ExpecCodec.ignite());
      links.single.ctrl.add(telemetryFrame(minus99, pid3_25)); // still out: not yet lit
      await Future<void>.delayed(Duration.zero);
      final frame = telemetryFrame(fid12_5, pid3_25);
      links.single.ctrl.add(frame.sublist(0, 10));
      links.single.ctrl.add(frame.sublist(10));
      expect(await ignition, isTrue);
      await Future<void>.delayed(Duration.zero);
      expect(samples.map((s) => s.fid), [-99, 12.5]);
      expect(samples.first.flameout(DetectorChannel.fid), isTrue);
      expect(samples.last.pid, 3.25);
      await sub.cancel();
    });

    test('ignition fails without a lit frame', () async {
      await driver.connect();
      final ignition = driver.ignite();
      links.single.ctrl.add(telemetryFrame(minus99, minus99));
      expect(await ignition, isFalse);
    });

    test('reconnects after the link drops; ignition in flight fails', () async {
      await driver.connect();
      final ignition = driver.ignite();
      await links.single.ctrl.close();
      expect(await ignition, isFalse);
      expect(driver.state, DriverState.disconnected);
      await Future<void>.delayed(const Duration(milliseconds: 80));
      expect(links, hasLength(2));
      expect(driver.state, DriverState.connected);
    });

    test('disconnect stops reconnecting and runs the unbind hook', () async {
      var unbound = 0;
      final d = Expec3100Driver(
        reconnectDelay: const Duration(milliseconds: 10),
        linkFactory: (h, p, t) async => FakeLink(),
        afterDisconnect: () async => unbound++,
      );
      await d.connect();
      await d.disconnect();
      await Future<void>.delayed(const Duration(milliseconds: 40));
      expect(d.state, DriverState.disconnected);
      expect(unbound, 1);
      await d.dispose();
    });

    test('a failed connect is retried', () async {
      var calls = 0;
      final d = Expec3100Driver(
        reconnectDelay: const Duration(milliseconds: 10),
        linkFactory: (h, p, t) async {
          if (++calls == 1) throw StateError('no route');
          return FakeLink();
        },
      );
      await d.connect();
      expect(d.state, DriverState.disconnected);
      expect(d.lastError, contains('no route'));
      await Future<void>.delayed(const Duration(milliseconds: 50));
      expect(d.state, DriverState.connected);
      await d.dispose();
    });
  });
}
