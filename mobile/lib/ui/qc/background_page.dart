import 'package:flutter/material.dart';

import '../../app/services.dart';
import '../../data/db.dart';
import '../common.dart';
import 'qc_tab.dart';

/// Daily background reading: at least five points, the server stores their mean
/// (HJ 1230 6.1.5.2, docs/mobile-api.md §4.4).
class BackgroundPage extends StatefulWidget {
  const BackgroundPage({super.key});

  static const minValues = 5;

  @override
  State<BackgroundPage> createState() => _BackgroundPageState();
}

class _BackgroundPageState extends State<BackgroundPage> {
  InstrumentRow? _instrument;
  String? _unitKey;
  final List<TextEditingController> _values = List.generate(BackgroundPage.minValues, (_) => TextEditingController());
  bool _saving = false;

  @override
  void dispose() {
    for (final c in _values) {
      c.dispose();
    }
    super.dispose();
  }

  void _capture() {
    final v = liveReading(Services.of(context), _instrument?.detectorType);
    if (v == null) {
      showSnack(context, tr(context).noLiveReading);
      return;
    }
    setState(() {
      final empty = _values.where((c) => c.text.trim().isEmpty).firstOrNull;
      if (empty != null) {
        empty.text = fmtNum(v);
      } else {
        _values.add(TextEditingController(text: fmtNum(v)));
      }
    });
  }

  List<double>? get _parsed {
    final out = <double>[];
    for (final c in _values) {
      if (c.text.trim().isEmpty) continue;
      final v = parseNum(c.text);
      if (v == null) return null;
      out.add(v);
    }
    return out;
  }

  Future<void> _save(Map<String, TaskRow> units) async {
    final t = tr(context);
    final s = Services.of(context);
    final uid = s.session.user?.id;
    final unit = units[_unitKey];
    final values = _parsed;
    if (uid == null) return;
    if (unit == null) {
      showSnack(context, t.chooseUnit);
      return;
    }
    if (values == null || values.length < BackgroundPage.minValues) {
      showSnack(context, t.needFiveValues);
      return;
    }
    setState(() => _saving = true);
    try {
      await s.recorder.saveBackground(uid,
          enterpriseId: unit.enterpriseId,
          unitId: unit.unitId!,
          instrumentId: _instrument?.id,
          measuredAt: DateTime.now(),
          values: values,
          label: unit.unit);
      final mean = values.reduce((a, b) => a + b) / values.length;
      await s.db.setKv('last_background', fmtNum(mean));
      if (mounted) {
        showSnack(context, t.savedPending);
        Navigator.pop(context);
      }
    } catch (e) {
      if (mounted) showSnack(context, errorText(context, e));
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = tr(context);
    final s = Services.of(context);
    final values = _parsed;
    final mean = values == null || values.isEmpty ? null : values.reduce((a, b) => a + b) / values.length;
    return StreamBuilder<List<TaskRow>>(
      stream: s.db.watchTasks(s.session.user!.id),
      builder: (context, snap) {
        final units = <String, TaskRow>{for (final tk in snap.data ?? const <TaskRow>[]) if (tk.unitId != null) tk.unitId!: tk};
        return Scaffold(
          appBar: AppBar(title: Text(t.backgroundRecord)),
          body: ListView(
            padding: const EdgeInsets.all(16),
            children: [
              DropdownButtonFormField<String>(
                initialValue: units.containsKey(_unitKey) ? _unitKey : null,
                isExpanded: true,
                decoration: InputDecoration(labelText: t.unit),
                items: [for (final e in units.entries) DropdownMenuItem(value: e.key, child: Text('${e.value.unit} · ${e.value.enterprise}', overflow: TextOverflow.ellipsis))],
                onChanged: (v) => setState(() => _unitKey = v),
              ),
              if (units.isEmpty) Padding(padding: const EdgeInsets.only(top: 6), child: Text(t.noUnits, style: Theme.of(context).textTheme.bodySmall)),
              const SizedBox(height: 12),
              InstrumentPicker(value: _instrument, onChanged: (i) => setState(() => _instrument = i)),
              SectionTitle(t.backgroundValues, trailing: TextButton.icon(onPressed: _capture, icon: const Icon(Icons.sensors), label: Text(t.capture))),
              for (final (i, c) in _values.indexed)
                Padding(
                  padding: const EdgeInsets.only(bottom: 8),
                  child: Row(children: [
                    Expanded(
                      child: TextField(
                        controller: c,
                        onChanged: (_) => setState(() {}),
                        keyboardType: const TextInputType.numberWithOptions(decimal: true, signed: true),
                        decoration: InputDecoration(labelText: t.pointN(i + 1), suffixText: 'μmol/mol'),
                      ),
                    ),
                    if (_values.length > BackgroundPage.minValues)
                      IconButton(onPressed: () => setState(() => _values.removeAt(i).dispose()), icon: const Icon(Icons.remove_circle_outline)),
                  ]),
                ),
              TextButton.icon(onPressed: () => setState(() => _values.add(TextEditingController())), icon: const Icon(Icons.add), label: Text(t.addValue)),
              if (mean != null) Text(t.meanValue(fmtNum(mean)), style: Theme.of(context).textTheme.titleMedium),
              const SizedBox(height: 16),
              FilledButton(onPressed: _saving ? null : () => _save(units), child: Text(t.save)),
            ],
          ),
        );
      },
    );
  }
}
