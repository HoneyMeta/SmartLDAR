import 'dart:async';

import 'package:flutter/material.dart';

import '../app/services.dart';
import '../instruments/ble_reactive.dart';
import '../instruments/driver.dart';
import '../instruments/hub.dart';
import '../instruments/link.dart';
import '../instruments/thb8021.dart';
import 'common.dart';

/// Connect, ignite and watch the live readings of the instrument.
class InstrumentPage extends StatefulWidget {
  const InstrumentPage({super.key});

  @override
  State<InstrumentPage> createState() => _InstrumentPageState();
}

class _InstrumentPageState extends State<InstrumentPage> {
  final Map<String, BleDevice> _found = {};
  StreamSubscription<BleDevice>? _scan;
  Timer? _scanStop;
  bool _busy = false;
  List<SppDevice>? _paired;

  @override
  void dispose() {
    unawaited(_scan?.cancel());
    _scanStop?.cancel();
    super.dispose();
  }

  Future<void> _run(Future<void> Function() f) async {
    setState(() => _busy = true);
    try {
      await f();
    } catch (e) {
      if (mounted) showSnack(context, errorText(context, e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _startScan() async {
    final t = tr(context);
    final hub = Services.of(context).hub;
    if (!await ReactiveBleTransport.ensurePermissions()) {
      if (mounted) showSnack(context, t.blePermissionDenied);
      return;
    }
    await _scan?.cancel();
    setState(_found.clear);
    _scan = hub.bleTransport.scan().listen((d) {
      if (mounted) setState(() => _found[d.id] = d);
    }, onError: (Object e) {
      if (mounted) showSnack(context, errorText(context, e));
    });
    _scanStop?.cancel();
    _scanStop = Timer(const Duration(seconds: 10), _stopScan);
    setState(() {});
  }

  /// TVA2020 and phx42 use classic Bluetooth: pick from the devices paired in Android settings.
  Future<void> _loadPaired() async {
    final t = tr(context);
    final hub = Services.of(context).hub;
    if (!await ChannelSppTransport.ensurePermissions()) {
      if (mounted) showSnack(context, t.blePermissionDenied);
      return;
    }
    final all = await hub.sppTransport.bonded();
    if (mounted) setState(() => _paired = all.where((d) => InstrumentHub.spp?.accepts(d.name) ?? false).toList());
  }

  void _stopScan() {
    unawaited(_scan?.cancel());
    _scan = null;
    if (mounted) setState(() {});
  }

  @override
  Widget build(BuildContext context) {
    final t = tr(context);
    final hub = Services.of(context).hub;
    final theme = Theme.of(context);
    return Scaffold(
      appBar: AppBar(title: Text(t.instrument)),
      body: ListenableBuilder(
        listenable: hub,
        builder: (context, _) {
          final d = hub.driver;
          final last = hub.last;
          final stateText = switch (hub.state) {
            DriverState.connected => t.connected,
            DriverState.connecting => t.connecting,
            DriverState.disconnected => t.disconnected,
          };
          return ListView(
            padding: const EdgeInsets.only(bottom: 24),
            children: [
              Card(
                margin: const EdgeInsets.all(12),
                child: Padding(
                  padding: const EdgeInsets.all(16),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Row(children: [
                        Expanded(child: Text(d == null ? t.noInstrument : '${t.driverName(d.kind)} · ${d.label}', style: theme.textTheme.titleMedium)),
                        StatusChip(stateText, color: hub.connected ? okColor : null),
                      ]),
                      if (d?.lastError != null && !hub.connected)
                        Padding(
                          padding: const EdgeInsets.only(top: 6),
                          child: Text(d!.lastError!, style: TextStyle(color: theme.colorScheme.error, fontSize: 12)),
                        ),
                      const SizedBox(height: 12),
                      Row(children: [
                        Expanded(child: _Reading('FID', last?.fid, last?.fidOk)),
                        Expanded(child: _Reading('PID', last?.pid, last?.pidOk)),
                      ]),
                      if (last != null && last.hasFix)
                        Padding(
                          padding: const EdgeInsets.only(top: 8),
                          child: Text('GPS ${last.lat!.toStringAsFixed(5)}, ${last.lon!.toStringAsFixed(5)}', style: theme.textTheme.bodySmall),
                        ),
                      if (d != null) ...[
                        const SizedBox(height: 12),
                        Wrap(spacing: 8, runSpacing: 8, children: [
                          FilledButton.tonalIcon(
                            icon: const Icon(Icons.local_fire_department_outlined),
                            label: Text(t.ignite),
                            onPressed: _busy || !hub.connected
                                ? null
                                : () => _run(() async {
                                      final ok = await d.ignite();
                                      if (context.mounted) showSnack(context, ok ? t.igniteOk : t.igniteFailed);
                                    }),
                          ),
                          if (d is Thb8021Driver) ...[
                            OutlinedButton(
                              onPressed: !hub.connected ? null : () => _run(() => d.pump(true)),
                              child: Text(t.pumpOn),
                            ),
                            OutlinedButton(
                              onPressed: !hub.connected ? null : () => _run(() => d.pump(false)),
                              child: Text(t.pumpOff),
                            ),
                          ],
                          OutlinedButton.icon(
                            icon: const Icon(Icons.link_off),
                            label: Text(t.disconnect),
                            onPressed: _busy ? null : () => _run(hub.release),
                          ),
                        ]),
                        if (d is Thb8021Driver) ...[
                          const SizedBox(height: 12),
                          SegmentedButton<ThbDetectorMode>(
                            segments: [
                              ButtonSegment(value: ThbDetectorMode.fid, label: Text(t.detectorFid)),
                              ButtonSegment(value: ThbDetectorMode.pid, label: Text(t.detectorPid)),
                              ButtonSegment(value: ThbDetectorMode.both, label: Text(t.detectorBoth)),
                            ],
                            selected: {d.mode},
                            onSelectionChanged: !hub.connected ? null : (s) => _run(() => d.setDetector(s.first)),
                          ),
                        ],
                      ],
                    ],
                  ),
                ),
              ),
              SectionTitle(t.connectExpec),
              ListTile(
                leading: const Icon(Icons.wifi),
                title: const Text('EXPEC 3100'),
                subtitle: Text(t.expecHint),
                trailing: FilledButton(
                  onPressed: _busy ? null : () => _run(hub.connectExpec),
                  child: Text(t.connect),
                ),
              ),
              SectionTitle(
                t.connectThb,
                trailing: _scan == null
                    ? TextButton.icon(onPressed: _startScan, icon: const Icon(Icons.bluetooth_searching), label: Text(t.scan))
                    : const SizedBox(width: 20, height: 20, child: CircularProgressIndicator(strokeWidth: 2)),
              ),
              if (_found.isEmpty)
                ListTile(leading: const Icon(Icons.bluetooth), title: const Text('THB8021'), subtitle: Text(_scan == null ? t.thbHint : t.scanning)),
              for (final dev in _found.values)
                ListTile(
                  leading: const Icon(Icons.bluetooth),
                  title: Text(dev.name),
                  subtitle: Text('${dev.id} · ${dev.rssi} dBm'),
                  trailing: FilledButton(
                    onPressed: _busy
                        ? null
                        : () => _run(() async {
                              _stopScan();
                              await hub.connectThb(dev);
                            }),
                    child: Text(t.connect),
                  ),
                ),
              if (InstrumentHub.spp != null) ...[
                SectionTitle(
                  t.connectSpp,
                  trailing: TextButton.icon(onPressed: _busy ? null : () => _run(_loadPaired), icon: const Icon(Icons.refresh), label: Text(t.pairedDevices)),
                ),
                if (_paired == null || _paired!.isEmpty)
                  ListTile(
                    leading: const Icon(Icons.bluetooth),
                    title: const Text('TVA2020 / phx42'),
                    subtitle: Text(_paired == null ? t.sppHint : t.sppNone),
                  ),
                for (final dev in _paired ?? const <SppDevice>[])
                  ListTile(
                    leading: const Icon(Icons.bluetooth_connected),
                    title: Text(dev.name),
                    subtitle: Text(dev.address),
                    trailing: FilledButton(onPressed: _busy ? null : () => _run(() => hub.connectSpp(dev)), child: Text(t.connect)),
                  ),
              ],
              SectionTitle(t.simulator),
              ListTile(
                leading: const Icon(Icons.science_outlined),
                title: Text(t.simulator),
                subtitle: Text(t.simulatorHint),
                trailing: OutlinedButton(onPressed: _busy ? null : () => _run(hub.useSimulator), child: Text(t.connect)),
              ),
            ],
          );
        },
      ),
    );
  }
}

class _Reading extends StatelessWidget {
  const _Reading(this.name, this.value, this.ok);

  final String name;
  final double? value;
  final bool? ok;

  @override
  Widget build(BuildContext context) {
    final t = tr(context);
    final theme = Theme.of(context);
    final out = isFlameoutValue(value) || ok == false;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(name, style: theme.textTheme.labelMedium),
        Text(
          out ? t.flameoutShort : fmtNum(value),
          style: theme.textTheme.headlineMedium?.copyWith(color: out ? leakColor : null, fontFeatures: const [FontFeature.tabularFigures()]),
        ),
        Text('μmol/mol', style: theme.textTheme.bodySmall),
      ],
    );
  }
}
