import 'package:flutter/material.dart';

import '../../app/services.dart';
import '../../core/time.dart';
import '../common.dart';

/// Records a repair attempt (首次尝试维修 / 实质性维修), queued with a client id.
class RepairActionPage extends StatefulWidget {
  const RepairActionPage({super.key, required this.repairId, this.label = ''});

  final String repairId;
  final String label;

  @override
  State<RepairActionPage> createState() => _RepairActionPageState();
}

class _RepairActionPageState extends State<RepairActionPage> {
  final _method = TextEditingController();
  final _doneBy = TextEditingController();
  final _note = TextEditingController();
  DateTime _at = DateTime.now();
  bool _substantive = false;
  bool _saving = false;
  bool _init = false;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_init) return;
    _init = true;
    _doneBy.text = Services.of(context).session.user?.name ?? '';
  }

  @override
  void dispose() {
    _method.dispose();
    _doneBy.dispose();
    _note.dispose();
    super.dispose();
  }

  Future<void> _pickTime() async {
    final d = await showDatePicker(context: context, initialDate: _at, firstDate: DateTime.now().subtract(const Duration(days: 60)), lastDate: DateTime.now());
    if (d == null || !mounted) return;
    final tm = await showTimePicker(context: context, initialTime: TimeOfDay.fromDateTime(_at));
    if (tm == null) return;
    final picked = DateTime(d.year, d.month, d.day, tm.hour, tm.minute);
    setState(() => _at = picked.isAfter(DateTime.now()) ? DateTime.now() : picked);
  }

  Future<void> _save() async {
    final t = tr(context);
    final s = Services.of(context);
    final uid = s.session.user?.id;
    if (uid == null) return;
    if (_method.text.trim().isEmpty) {
      showSnack(context, t.needMethod);
      return;
    }
    setState(() => _saving = true);
    try {
      await s.recorder.saveRepairAction(uid, widget.repairId,
          at: _at, method: _method.text.trim(), substantive: _substantive, doneBy: _doneBy.text.trim(), note: _note.text.trim(), label: widget.label);
      if (mounted) Navigator.pop(context);
    } catch (e) {
      if (mounted) showSnack(context, errorText(context, e));
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = tr(context);
    final methods = [t.methodTighten, t.methodGasket, t.methodPacking, t.methodSealant, t.methodReplace];
    return Scaffold(
      appBar: AppBar(title: Text(t.addRepairAction)),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          if (widget.label.isNotEmpty) Text(widget.label, style: const TextStyle(fontFamily: 'monospace')),
          const SizedBox(height: 8),
          ListTile(
            contentPadding: EdgeInsets.zero,
            leading: const Icon(Icons.schedule),
            title: Text(t.repairTime),
            subtitle: Text(displayTime(_at)),
            trailing: TextButton(onPressed: _pickTime, child: Text(t.change)),
          ),
          TextField(controller: _method, decoration: InputDecoration(labelText: t.repairMethod)),
          const SizedBox(height: 8),
          Wrap(spacing: 8, children: [
            for (final m in methods) ActionChip(label: Text(m), onPressed: () => setState(() => _method.text = m)),
          ]),
          SwitchListTile(
            contentPadding: EdgeInsets.zero,
            title: Text(t.substantive),
            subtitle: Text(t.substantiveHint),
            value: _substantive,
            onChanged: (v) => setState(() => _substantive = v),
          ),
          TextField(controller: _doneBy, decoration: InputDecoration(labelText: t.doneBy)),
          const SizedBox(height: 12),
          TextField(controller: _note, maxLines: 2, decoration: InputDecoration(labelText: t.note)),
          const SizedBox(height: 20),
          FilledButton(onPressed: _saving ? null : _save, child: Text(t.save)),
        ],
      ),
    );
  }
}
