import 'package:flutter_test/flutter_test.dart';
import 'package:smartldar/instruments/driver.dart';
import 'package:smartldar/instruments/dwell.dart';
import 'package:smartldar/instruments/simulated.dart';

void main() {
  late DateTime now;
  late DwellRecorder rec;

  InstrumentSample s(double? fid, {double? pid, bool? fidOk}) => InstrumentSample(time: now, fid: fid, pid: pid, fidOk: fidOk);

  void tick([int ms = 500]) => now = now.add(Duration(milliseconds: ms));

  setUp(() {
    now = DateTime(2026, 12, 21, 9, 0, 0);
    rec = DwellRecorder(clock: () => now);
  });

  test('keeps the maximum over the dwell and every raw sample', () {
    rec.add(s(9999)); // before start: ignored
    rec.start();
    for (final v in [3.0, 5.5, 120.25, 80.0, 2.0]) {
      tick();
      rec.add(s(v));
    }
    tick(12000);
    final r = rec.stop();
    expect(r.max, 120.25);
    expect(r.flameout, isFalse);
    expect(r.sampleCount, 5);
    expect(r.validCount, 5);
    expect(r.raw.map((p) => p.v), [3.0, 5.5, 120.25, 80.0, 2.0]);
    expect(r.duration, const Duration(milliseconds: 14500));
    expect(rec.running, isFalse);
  });

  test('raw series is encoded with millisecond timestamps', () {
    rec.start();
    tick(250);
    rec.add(s(1.5));
    final j = rec.stop().rawJson().single;
    expect(j['v'], 1.5);
    expect(j['t'], matches(RegExp(r'^2026-12-21T09:00:00\.250[+-]\d\d:\d\d$')));
  });

  test('the -99 sentinel flags flame-out, stays in raw, never counts toward the maximum', () {
    rec.start();
    rec.add(s(40));
    tick();
    rec.add(s(-99));
    final r = rec.stop();
    expect(r.flameout, isTrue);
    expect(r.flameoutReason, 'sentinel');
    expect(r.max, 40);
    expect(r.raw.map((p) => p.v), [40, -99]);
    expect(r.validCount, 1);
  });

  test('flame-out is sticky until the next start', () {
    rec.start();
    rec.add(s(-99));
    tick();
    rec.add(s(25));
    tick();
    rec.add(s(30));
    expect(rec.flameout, isTrue);
    expect(rec.stop().flameout, isTrue);
    rec.start();
    rec.add(s(25));
    expect(rec.stop().flameout, isFalse);
  });

  test('a status word saying the detector is off counts as flame-out', () {
    rec.start();
    rec.add(s(12, fidOk: false));
    final r = rec.stop();
    expect(r.flameout, isTrue);
    expect(r.flameoutReason, 'status');
  });

  test('only the chosen channel is recorded', () {
    rec.channel = DetectorChannel.pid;
    rec.start();
    rec.add(s(500, pid: 7));
    rec.add(s(-99, pid: 8)); // FID out does not matter for a PID dwell
    final r = rec.stop();
    expect(r.max, 8);
    expect(r.flameout, isFalse);
  });

  test('missing and non-finite values are skipped', () {
    rec.start();
    rec.add(s(null));
    rec.add(s(double.nan));
    rec.add(s(double.infinity));
    rec.add(s(3));
    final r = rec.stop();
    expect(r.max, 3);
    expect(r.raw, hasLength(1));
    expect(r.sampleCount, 3);
  });

  test('a dropped link interrupts the dwell as flame-out', () {
    rec.start();
    rec.add(s(10));
    rec.interrupt('link lost');
    final r = rec.stop();
    expect(r.flameout, isTrue);
    expect(r.flameoutReason, 'link lost');
    expect(r.max, 10);
  });

  test('no valid reading gives no maximum', () {
    rec.start();
    rec.add(s(-99));
    expect(rec.stop().max, isNull);
  });

  test('works with the simulated driver', () async {
    final d = SimulatedDriver(clock: () => now);
    await d.connect();
    rec.start();
    final sub = d.samples.listen(rec.add);
    d.push(2, 1);
    d.push(3400, 1);
    d.push(10, 1);
    await Future<void>.delayed(Duration.zero);
    final r = rec.stop();
    expect(r.max, 3400);
    expect(r.validCount, 3);
    await sub.cancel();
    await d.dispose();
  });
}
