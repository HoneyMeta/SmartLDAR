import 'package:flutter/material.dart';

import '../../app/services.dart';
import '../../data/db.dart';
import '../../sync/recorder.dart';
import '../common.dart';
import 'qc_tab.dart';

/// Instrument zero and span check (HJ 1230 6.1.4, docs/mobile-api.md §4.4). The server judges.
class ZeroSpanPage extends StatefulWidget {
  const ZeroSpanPage({super.key});

  @override
  State<ZeroSpanPage> createState() => _ZeroSpanPageState();
}

class _SpanRow {
  final gas = TextEditingController();
  final reading = TextEditingController();

  void dispose() {
    gas.dispose();
    reading.dispose();
  }
}

class _ZeroSpanPageState extends State<ZeroSpanPage> {
  InstrumentRow? _instrument;
  final _zero = TextEditingController();
  final List<_SpanRow> _spans = [_SpanRow()];
  String? _enterpriseId;
  bool _saving = false;

  @override
  void dispose() {
    _zero.dispose();
    for (final r in _spans) {
      r.dispose();
    }
    super.dispose();
  }

  void _read(TextEditingController c) {
    final v = liveReading(Services.of(context), _instrument?.detectorType);
    if (v == null) {
      showSnack(context, tr(context).noLiveReading);
    } else {
      setState(() => c.text = fmtNum(v));
    }
  }

  Future<void> _save() async {
    final t = tr(context);
    final s = Services.of(context);
    final uid = s.session.user?.id;
    if (uid == null) return;
    if (_instrument == null) {
      showSnack(context, t.chooseInstrument);
      return;
    }
    final zero = parseNum(_zero.text);
    final spans = <SpanReading>[];
    for (final r in _spans) {
      final g = parseNum(r.gas.text), v = parseNum(r.reading.text);
      if (g == null || v == null || g <= 0) {
        showSnack(context, t.badSpan);
        return;
      }
      spans.add(SpanReading(g, v));
    }
    if (zero == null || spans.isEmpty) {
      showSnack(context, t.badSpan);
      return;
    }
    setState(() => _saving = true);
    try {
      await s.recorder.saveZeroSpan(uid,
          instrumentId: _instrument!.id,
          enterpriseId: _enterpriseId,
          checkedAt: DateTime.now(),
          zero: zero,
          spans: spans,
          label: '${_instrument!.model} ${_instrument!.serial}');
      await s.db.setKv('last_instrument', _instrument!.id);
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
    return Scaffold(
      appBar: AppBar(title: Text(t.zeroSpanCheck)),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          InstrumentPicker(value: _instrument, onChanged: (i) => setState(() => _instrument = i)),
          const SizedBox(height: 12),
          StreamBuilder<List<TaskRow>>(
            stream: s.db.watchTasks(s.session.user!.id),
            builder: (context, snap) {
              final ents = <String, String>{for (final tk in snap.data ?? const <TaskRow>[]) if (tk.enterpriseId.isNotEmpty) tk.enterpriseId: tk.enterprise};
              return DropdownButtonFormField<String>(
                initialValue: _enterpriseId,
                isExpanded: true,
                decoration: InputDecoration(labelText: t.enterpriseOptional),
                items: [
                  DropdownMenuItem<String>(value: null, child: Text(t.none)),
                  for (final e in ents.entries) DropdownMenuItem(value: e.key, child: Text(e.value, overflow: TextOverflow.ellipsis)),
                ],
                onChanged: (v) => setState(() => _enterpriseId = v),
              );
            },
          ),
          const SizedBox(height: 16),
          Row(children: [
            Expanded(
              child: TextField(
                controller: _zero,
                keyboardType: const TextInputType.numberWithOptions(decimal: true, signed: true),
                decoration: InputDecoration(labelText: t.zeroReading, suffixText: 'μmol/mol'),
              ),
            ),
            IconButton(tooltip: t.readLive, onPressed: () => _read(_zero), icon: const Icon(Icons.sensors)),
          ]),
          SectionTitle(t.spans, trailing: IconButton(onPressed: () => setState(() => _spans.add(_SpanRow())), icon: const Icon(Icons.add))),
          for (final (i, r) in _spans.indexed)
            Padding(
              padding: const EdgeInsets.only(bottom: 8),
              child: Row(children: [
                Expanded(
                  child: TextField(
                    controller: r.gas,
                    keyboardType: const TextInputType.numberWithOptions(decimal: true),
                    decoration: InputDecoration(labelText: t.gasPpm),
                  ),
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: TextField(
                    controller: r.reading,
                    keyboardType: const TextInputType.numberWithOptions(decimal: true),
                    decoration: InputDecoration(labelText: t.reading),
                  ),
                ),
                IconButton(tooltip: t.readLive, onPressed: () => _read(r.reading), icon: const Icon(Icons.sensors)),
                if (_spans.length > 1)
                  IconButton(
                    onPressed: () => setState(() => _spans.removeAt(i).dispose()),
                    icon: const Icon(Icons.remove_circle_outline),
                  ),
              ]),
            ),
          const SizedBox(height: 8),
          Text(t.zeroSpanLimits, style: Theme.of(context).textTheme.bodySmall),
          const SizedBox(height: 16),
          FilledButton(onPressed: _saving ? null : _save, child: Text(t.save)),
        ],
      ),
    );
  }
}
