// Fixtures: docs/instruments.md §4.2.
import 'dart:async';
import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:smartldar/instruments/driver.dart';
import 'package:smartldar/instruments/thb8021.dart';

// The nine fixed-width fields of the documented sample line.
const fields = ['      1.20', 'OK        ', '     15.30', 'OK        ', '  30.27400', '  120.15500', '  15', ' 3', ' 8'];
final fixedLine = fields.join(); // 69 characters
final separatedLine = fields.join(' '); // 77 characters
const delimitedLine = '1.2 OK 15.3 OK 30.274 120.155 15 3 8';

String withFields(Map<int, String> replace) => [for (var i = 0; i < fields.length; i++) replace[i] ?? fields[i]].join();

void expectSample(ThbFrame f) {
  expect(f.pid, 1.2);
  expect(f.pidOk, isTrue);
  expect(f.fid, 15.3);
  expect(f.fidOk, isTrue);
  expect(f.lat, 30.274);
  expect(f.lon, 120.155);
  expect(f.alt, 15);
  expect(f.accuracy, 3);
  expect(f.satellites, 8);
  expect(f.hasFix, isTrue);
}

class FakeBleLink implements BleLink {
  final ctrl = StreamController<List<int>>();
  final written = <String>[];

  @override
  Stream<List<int>> get notifications => ctrl.stream;

  @override
  Future<void> write(List<int> bytes) async => written.add(ascii.decode(bytes));

  @override
  Future<void> close() async {}
}

class FakeTransport implements ThbTransport {
  final links = <FakeBleLink>[];

  @override
  Stream<BleDevice> scan() => Stream.fromIterable(const [BleDevice('AA:BB', 'THB8021-123456', -60)]);

  @override
  Future<BleLink> connect(String deviceId) async {
    final l = FakeBleLink();
    links.add(l);
    return l;
  }
}

void main() {
  group('line layouts', () {
    test('fixed width without separators (69 chars)', () {
      expect(fixedLine.length, 69);
      expectSample(ThbLineParser.parseLine(fixedLine)!);
    });

    test('fixed width with single separators (77 chars)', () {
      expect(separatedLine.length, 77);
      expectSample(ThbLineParser.parseLine(separatedLine)!);
    });

    test('whitespace-delimited', () {
      expectSample(ThbLineParser.parseLine(delimitedLine)!);
    });

    test('flame-out line: FID -99, status DET_OFF', () {
      final f = ThbLineParser.parseLine(withFields({2: '       -99', 3: 'DET_OFF   '}))!;
      expect(f.fid, -99);
      expect(f.fidOk, isFalse);
      expect(f.runningFor(ThbDetectorMode.fid), isFalse);
      expect(f.runningFor(ThbDetectorMode.pid), isTrue);
    });

    test('PID not enabled: value and status blank', () {
      final f = ThbLineParser.parseLine(withFields({0: '          ', 1: '          '}))!;
      expect(f.pid, isNull);
      expect(f.pidOk, isNull);
      expect(f.fid, 15.3);
      expect(f.runningFor(ThbDetectorMode.both), isTrue);
    });

    test('no GPS fix', () {
      final f = ThbLineParser.parseLine(withFields({4: '    0.0000', 5: '    0.00000'}))!;
      expect(f.hasFix, isFalse);
    });

    test('garbage is rejected', () {
      expect(ThbLineParser.parseLine('hello world'), isNull);
      expect(ThbLineParser.parseLine('a b c d e f g h i'), isNull);
      expect(ThbLineParser.parseLine(''), isNull);
    });
  });

  group('stream reassembly', () {
    test('a line split over two notifications', () {
      final p = ThbLineParser();
      final bytes = latin1.encode('$fixedLine\r\n');
      expect(p.addBytes(bytes.sublist(0, 20)), isEmpty);
      final out = p.addBytes(bytes.sublist(20));
      expect(out, hasLength(1));
      expectSample(out.single);
      expect(p.pending, isEmpty);
    });

    test('two lines in one notification, mixed terminators', () {
      final p = ThbLineParser();
      final out = p.addText('$fixedLine\r\n$delimitedLine\n$separatedLine\r$delimitedLine\n\r');
      expect(out, hasLength(4));
      out.forEach(expectSample);
      expect(p.rejected, 0);
      expect(p.parsed, 4);
    });

    test('empty lines are skipped, bad lines counted', () {
      final p = ThbLineParser();
      final out = p.addText('\r\n\r\nnot telemetry\r\n$delimitedLine\r\n');
      expect(out, hasLength(1));
      expect(p.rejected, 1);
    });

    test('a line without terminator stays pending; the buffer is capped', () {
      final p = ThbLineParser();
      expect(p.addText(delimitedLine), isEmpty);
      expect(p.pending, delimitedLine);
      p.addText('x' * 5000);
      expect(p.pending.length, ThbLineParser.maxPending);
    });
  });

  group('commands and names', () {
    test('commands are ASCII with CR LF', () {
      expect(ThbCommand.ignite.bytes, ascii.encode('ignite\r\n'));
      expect(ThbCommand.telemetryStart.bytes, ascii.encode('logo start\r\n'));
      expect(thbDetectorCommand(ThbDetectorMode.both).text, 'detector pid_fid');
      expect(ThbCommand.pumpOff.text, 'pump off');
    });

    test('advertised names', () {
      expect(isThbName('THB8021-123456'), isTrue);
      expect(isThbName('FSC-BT986-LE'), isTrue);
      expect(isThbName('THB8021-12345'), isFalse);
      expect(isThbName('Phone'), isFalse);
      expect(thbSerialFromName('THB8021-123456'), '123456');
    });
  });

  group('driver', () {
    test('starts telemetry, emits samples, ignites when the detector runs, stops on disconnect', () async {
      final t = FakeTransport();
      final d = Thb8021Driver(transport: t, deviceId: 'AA:BB', igniteTimeout: const Duration(milliseconds: 300));
      await d.connect();
      expect(d.state, DriverState.connected);
      final link = t.links.single;
      expect(link.written, ['logo start\r\n']);

      final samples = <InstrumentSample>[];
      final sub = d.samples.listen(samples.add);
      expect(await d.setDetector(ThbDetectorMode.fid), isTrue);
      final ignition = d.ignite();
      await Future<void>.delayed(Duration.zero);
      expect(link.written.last, 'ignite\r\n');
      link.ctrl.add(latin1.encode('${withFields({2: '       -99', 3: 'DET_OFF   '})}\r\n'));
      await Future<void>.delayed(Duration.zero);
      final line = latin1.encode('$fixedLine\r\n');
      link.ctrl.add(line.sublist(0, 30));
      link.ctrl.add(line.sublist(30));
      expect(await ignition, isTrue);
      await Future<void>.delayed(Duration.zero);

      expect(samples, hasLength(2));
      expect(samples.first.flameout(DetectorChannel.fid), isTrue);
      expect(samples.last.fid, 15.3);
      expect(samples.last.fidOk, isTrue);
      expect(samples.last.lat, 30.274);

      await d.disconnect();
      expect(link.written.last, 'logo stop\r\n');
      expect(d.state, DriverState.disconnected);
      await sub.cancel();
      await d.dispose();
    });

    test('ignition times out while the detector stays off', () async {
      final t = FakeTransport();
      final d = Thb8021Driver(transport: t, deviceId: 'AA:BB', igniteTimeout: const Duration(milliseconds: 100));
      await d.connect();
      final ignition = d.ignite();
      t.links.single.ctrl.add(latin1.encode('${withFields({2: '       -99', 3: 'DET_OFF   '})}\r\n'));
      expect(await ignition, isFalse);
      await d.dispose();
    });

    test('reconnects after the link drops', () async {
      final t = FakeTransport();
      final d = Thb8021Driver(transport: t, deviceId: 'AA:BB', reconnectDelay: const Duration(milliseconds: 10));
      await d.connect();
      await t.links.single.ctrl.close();
      expect(d.state, DriverState.disconnected);
      await Future<void>.delayed(const Duration(milliseconds: 50));
      expect(t.links, hasLength(2));
      expect(d.state, DriverState.connected);
      expect(t.links.last.written, ['logo start\r\n']);
      await d.dispose();
    });
  });
}
