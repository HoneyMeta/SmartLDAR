import 'dart:convert';

import 'package:drift/drift.dart' hide Column, Table;
import 'package:flutter/material.dart';

import '../../app/services.dart';
import '../../core/json.dart';
import '../../core/time.dart';
import '../../data/db.dart';
import '../../instruments/driver.dart';
import '../../sync/upload_queue.dart';
import '../common.dart';
import 'background_page.dart';
import 'zero_span_page.dart';

/// Live reading of the connected instrument for a detector type, or null.
double? liveReading(AppServices s, String? detectorType) {
  final v = s.hub.last?.value(channelForDetectorType(detectorType));
  if (v == null || isFlameoutValue(v) || !v.isFinite) return null;
  return v;
}

class QcTab extends StatelessWidget {
  const QcTab({super.key});

  @override
  Widget build(BuildContext context) {
    final s = Services.of(context);
    final t = tr(context);
    final uid = s.session.user!.id;
    final q = s.db.select(s.db.outbox)
      ..where((o) => o.userId.equals(uid) & o.kind.isIn([OutboxKind.qcCheck, OutboxKind.background]) & o.status.isNotIn(['dismissed']))
      ..orderBy([(o) => OrderingTerm(expression: o.seq, mode: OrderingMode.desc)])
      ..limit(30);
    return ListView(
      padding: const EdgeInsets.only(bottom: 24),
      children: [
        Card(
          margin: const EdgeInsets.fromLTRB(12, 12, 12, 0),
          child: ListTile(
            leading: const Icon(Icons.tune),
            title: Text(t.zeroSpanCheck),
            subtitle: Text(t.zeroSpanHint),
            trailing: const Icon(Icons.chevron_right),
            onTap: () => Navigator.push(context, MaterialPageRoute<void>(builder: (_) => const ZeroSpanPage())),
          ),
        ),
        Card(
          margin: const EdgeInsets.fromLTRB(12, 8, 12, 0),
          child: ListTile(
            leading: const Icon(Icons.air),
            title: Text(t.backgroundRecord),
            subtitle: Text(t.backgroundHint),
            trailing: const Icon(Icons.chevron_right),
            onTap: () => Navigator.push(context, MaterialPageRoute<void>(builder: (_) => const BackgroundPage())),
          ),
        ),
        SectionTitle(t.recentQc),
        StreamBuilder<List<OutboxItem>>(
          stream: q.watch(),
          builder: (context, snap) {
            final items = snap.data ?? const <OutboxItem>[];
            if (items.isEmpty) return Padding(padding: const EdgeInsets.all(16), child: Text(t.none));
            return Column(children: [for (final o in items) _QcTile(item: o)]);
          },
        ),
      ],
    );
  }
}

class _QcTile extends StatelessWidget {
  const _QcTile({required this.item});

  final OutboxItem item;

  @override
  Widget build(BuildContext context) {
    final t = tr(context);
    final theme = Theme.of(context);
    final res = item.resultJson == null ? null : asMap(jsonDecode(item.resultJson!));
    Widget status;
    String detail = '';
    if (item.status == 'pending') {
      status = StatusChip(t.statusPendingUpload, color: pendingColor);
    } else if (item.status == 'rejected') {
      status = StatusChip(t.statusRejected, color: theme.colorScheme.error);
      detail = item.lastError ?? '';
    } else if (item.kind == OutboxKind.qcCheck) {
      final passed = asBool(res?['passed']) ?? false;
      status = StatusChip(passed ? t.passed : t.failed, color: passed ? okColor : leakColor);
      final r = asMap(res?['result']);
      detail = [
        if (r['zero'] != null) '${t.zero} ${fmtNum(asDouble(r['zero']))}',
        if (r['span_error_pct'] != null) '${t.spanError} ${fmtNum(asDouble(r['span_error_pct']))}%',
        asStrOr(r['limit']),
      ].where((x) => x.isNotEmpty).join(' · ');
    } else {
      status = StatusChip(t.uploaded, color: okColor);
      detail = '${t.backgroundValue} ${fmtNum(asDouble(res?['value']))} μmol/mol';
    }
    return ListTile(
      dense: true,
      leading: Icon(item.kind == OutboxKind.qcCheck ? Icons.tune : Icons.air),
      title: Text('${item.kind == OutboxKind.qcCheck ? t.zeroSpanCheck : t.backgroundRecord} ${item.label}'),
      subtitle: Text([displayTime(item.createdAt), if (detail.isNotEmpty) detail].join('\n')),
      trailing: status,
    );
  }
}

/// Instrument picker with a refresh from the server.
class InstrumentPicker extends StatefulWidget {
  const InstrumentPicker({super.key, required this.value, required this.onChanged});

  final InstrumentRow? value;
  final ValueChanged<InstrumentRow?> onChanged;

  @override
  State<InstrumentPicker> createState() => _InstrumentPickerState();
}

class _InstrumentPickerState extends State<InstrumentPicker> {
  List<InstrumentRow> _items = [];
  bool _init = false;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_init) return;
    _init = true;
    _reload();
  }

  Future<void> _reload({bool fetch = false}) async {
    final s = Services.of(context);
    if (fetch) {
      try {
        await s.bundles.refreshInstruments();
      } catch (e) {
        if (mounted) showSnack(context, errorText(context, e));
      }
    }
    final items = await s.db.allInstruments();
    if (!mounted) return;
    setState(() => _items = items);
    if (widget.value == null && items.isNotEmpty) {
      final last = await s.db.getKv('last_instrument');
      widget.onChanged(items.where((i) => i.id == last).firstOrNull ?? items.first);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = tr(context);
    return Row(children: [
      Expanded(
        child: DropdownButtonFormField<String>(
          key: ValueKey('${widget.value?.id}-${_items.length}'),
          initialValue: _items.any((i) => i.id == widget.value?.id) ? widget.value?.id : null,
          isExpanded: true,
          decoration: InputDecoration(labelText: t.instrument),
          items: [for (final i in _items) DropdownMenuItem(value: i.id, child: Text('${i.model} ${i.serial} (${i.detectorType})', overflow: TextOverflow.ellipsis))],
          onChanged: (id) => widget.onChanged(_items.where((i) => i.id == id).firstOrNull),
        ),
      ),
      IconButton(tooltip: t.refresh, onPressed: () => _reload(fetch: true), icon: const Icon(Icons.refresh)),
    ]);
  }
}
