import 'dart:async';
import 'dart:convert';

import 'package:drift/drift.dart' hide Column, Table;
import 'package:flutter/material.dart';

import '../../app/services.dart';
import '../../app/session.dart';
import '../../core/json.dart';
import '../../core/time.dart';
import '../../data/bundle.dart';
import '../../data/db.dart';
import '../common.dart';
import '../tasks/detection_page.dart';
import 'repair_action_page.dart';

/// Builds the retest target of a repair; the photo and position come from any downloaded task
/// that contains the point.
Future<DetectionTarget> retestTarget(AppServices s, String repairId, JsonMap repair) async {
  final pointId = asStrOr(repair['point_id']);
  final tp = await (s.db.select(s.db.taskPoints)..where((t) => t.pointId.equals(pointId))).get();
  final p = tp.firstOrNull;
  QcParams qc = const QcParams();
  if (p != null) {
    final task = await s.db.task(p.taskId);
    if (task?.extraJson != null) qc = TaskExtra(asMap(jsonDecode(task!.extraJson!))).qc;
  }
  var instruments = await s.db.allInstruments();
  if (instruments.isEmpty) {
    try {
      await s.bundles.refreshInstruments();
      instruments = await s.db.allInstruments();
    } catch (_) {}
  }
  final group = p?.groupId == null ? null : await s.db.group(p!.groupId!);
  return DetectionTarget(
    pointId: pointId,
    code: asStrOr(repair['point_code'], p?.code ?? ''),
    kind: 'retest',
    repairId: repairId,
    qc: qc,
    instruments: instruments,
    component: asStrOr(repair['component'], p?.component ?? ''),
    medium: asStrOr(repair['medium'], p?.medium ?? ''),
    material: p?.material,
    sizeMm: p?.sizeMm,
    tagNo: p?.tagNo,
    groupCode: p?.groupCode,
    location: group?.location,
    photoId: p?.photoId,
    photoSha: group?.photoSha,
    x: p?.x,
    y: p?.y,
    threshold: p?.threshold,
    thresholdRef: p?.thresholdRef,
  );
}

class RepairDetailPage extends StatefulWidget {
  const RepairDetailPage({super.key, required this.repairId, this.summary});

  final String repairId;
  final JsonMap? summary;

  @override
  State<RepairDetailPage> createState() => _RepairDetailPageState();
}

class _RepairDetailPageState extends State<RepairDetailPage> {
  JsonMap? _detail;
  bool _loading = false;
  bool _init = false;

  String get _cacheKey => 'cache.repair.${widget.repairId}';

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_init) return;
    _init = true;
    unawaited(_load());
  }

  Future<void> _load() async {
    final s = Services.of(context);
    final cached = await s.db.getKv(_cacheKey);
    if (cached != null && mounted) setState(() => _detail = asMap(jsonDecode(cached)));
    if (!mounted) return;
    setState(() => _loading = true);
    try {
      final d = asMap(await s.api.getJson('/api/repairs/${widget.repairId}'));
      await s.db.setKv(_cacheKey, jsonEncode(d));
      if (mounted) setState(() => _detail = d);
    } catch (e) {
      if (mounted) showSnack(context, errorText(context, e));
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  Future<void> _retest(JsonMap repair) async {
    final s = Services.of(context);
    final target = await retestTarget(s, widget.repairId, repair);
    if (!mounted) return;
    await Navigator.push(context, MaterialPageRoute<void>(builder: (_) => DetectionPage.target(target: target)));
  }

  @override
  Widget build(BuildContext context) {
    final t = tr(context);
    final s = Services.of(context);
    final user = s.session.user;
    final repair = asMap(_detail?['repair'] ?? widget.summary);
    final leak = asMap(repair['leak']);
    final actions = asMapList(_detail?['actions']);
    final retests = asMapList(_detail?['retests']);
    final status = asStrOr(repair['status']);
    final open = status != 'closed' && status != 'cancelled';
    final theme = Theme.of(context);
    return Scaffold(
      appBar: AppBar(title: Text(t.repairDetail)),
      body: RefreshIndicator(
        onRefresh: _load,
        child: ListView(
          padding: const EdgeInsets.only(bottom: 32),
          children: [
            if (_loading) const LinearProgressIndicator(),
            Padding(
              padding: const EdgeInsets.all(16),
              child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                SelectableText(asStrOr(repair['point_code'], asStrOr(repair['point_id__label'])),
                    style: theme.textTheme.titleMedium?.copyWith(fontFamily: 'monospace')),
                const SizedBox(height: 6),
                InfoRow(t.statusLabel, t.repairStatus(status)),
                if (repair['component'] != null) InfoRow(t.componentLabel, '${t.component(asStrOr(repair['component']))} · ${t.medium(asStrOr(repair['medium']))}'),
                if (repair['unit'] != null) InfoRow(t.unit, asStrOr(repair['unit'])),
                InfoRow(t.foundAtLabel, displayTime(parseTime(asStr(repair['found_at'])))),
                InfoRow(t.firstAttemptDue, displayTime(parseTime(asStr(repair['first_attempt_due'])))),
                InfoRow(t.repairDueLabel, displayTime(parseTime(asStr(repair['repair_due'])))),
                if (leak.isNotEmpty) InfoRow(t.leakRecord, '${fmtNum(asDouble(leak['sv']))} / ${fmtNum(asDouble(leak['threshold']))} μmol/mol · ${asStrOr(leak['detector'])}'),
                if (asStr(repair['rule_ref']) != null) InfoRow(t.ruleRef, asStrOr(repair['rule_ref'])),
                if (asStrOr(repair['delay_status']).isNotEmpty) InfoRow(t.delay, '${asStrOr(repair['delay_status'])} ${asStrOr(repair['delay_reason'])}'),
              ]),
            ),
            if (open)
              Padding(
                padding: const EdgeInsets.symmetric(horizontal: 16),
                child: Row(children: [
                  if (user?.can(Perm.repairWrite) ?? false)
                    Expanded(
                      child: FilledButton.tonalIcon(
                        icon: const Icon(Icons.build),
                        label: Text(t.addRepairAction),
                        onPressed: () => Navigator.push(
                          context,
                          MaterialPageRoute<void>(builder: (_) => RepairActionPage(repairId: widget.repairId, label: asStrOr(repair['point_code'], asStrOr(repair['point_id__label'])))),
                        ),
                      ),
                    ),
                  if ((user?.can(Perm.repairWrite) ?? false) && (user?.can(Perm.detectWrite) ?? false)) const SizedBox(width: 12),
                  if (user?.can(Perm.detectWrite) ?? false)
                    Expanded(
                      child: FilledButton.icon(icon: const Icon(Icons.sensors), label: Text(t.retest), onPressed: () => _retest(repair)),
                    ),
                ]),
              ),
            SectionTitle(t.repairActions),
            _PendingActions(repairId: widget.repairId),
            if (actions.isEmpty) Padding(padding: const EdgeInsets.symmetric(horizontal: 16), child: Text(t.none, style: theme.textTheme.bodySmall)),
            for (final a in actions)
              ListTile(
                dense: true,
                leading: Icon(asBool(a['substantive']) == true ? Icons.verified : Icons.build_outlined),
                title: Text(asStrOr(a['method'])),
                subtitle: Text('${displayTime(parseTime(asStr(a['at'])))} ${asStrOr(a['done_by'])} ${asStrOr(a['note'])}'),
                trailing: asBool(a['substantive']) == true ? Text(t.substantive) : null,
              ),
            SectionTitle(t.retests),
            StreamBuilder<List<DetectionRow>>(
              stream: s.db.watchRepairRetests(widget.repairId),
              builder: (context, snap) => Column(children: [
                for (final d in (snap.data ?? const <DetectionRow>[]).where((d) => d.status != 'done'))
                  ListTile(
                    dense: true,
                    leading: const Icon(Icons.cloud_upload_outlined, color: pendingColor),
                    title: Text('${fmtNum(d.reading)} μmol/mol'),
                    subtitle: Text(displayTime(d.startedAt)),
                    trailing: StatusChip(d.status == 'rejected' ? t.statusRejected : t.statusPendingUpload,
                        color: d.status == 'rejected' ? theme.colorScheme.error : pendingColor),
                  ),
              ]),
            ),
            if (retests.isEmpty) Padding(padding: const EdgeInsets.symmetric(horizontal: 16), child: Text(t.none, style: theme.textTheme.bodySmall)),
            for (final r in retests)
              ListTile(
                dense: true,
                leading: Icon(asBool(r['is_leak']) == true ? Icons.warning_amber : Icons.check_circle_outline,
                    color: asBool(r['is_leak']) == true ? leakColor : okColor),
                title: Text('${fmtNum(asDouble(r['sv']))} μmol/mol'),
                subtitle: Text('${displayTime(parseTime(asStr(r['started_at'])))} ${asStrOr(r['detector'])}'),
              ),
          ],
        ),
      ),
    );
  }
}

/// Repair actions recorded here and not yet accepted by the server.
class _PendingActions extends StatelessWidget {
  const _PendingActions({required this.repairId});

  final String repairId;

  @override
  Widget build(BuildContext context) {
    final s = Services.of(context);
    final t = tr(context);
    final uid = s.session.user?.id ?? '';
    final q = s.db.select(s.db.outbox)
      ..where((o) => o.userId.equals(uid) & o.path.equals('/api/repairs/$repairId/actions') & o.status.isIn(['pending', 'rejected']))
      ..orderBy([(o) => OrderingTerm(expression: o.seq)]);
    return StreamBuilder<List<OutboxItem>>(
      stream: q.watch(),
      builder: (context, snap) => Column(children: [
        for (final o in snap.data ?? const <OutboxItem>[])
          ListTile(
            dense: true,
            leading: const Icon(Icons.cloud_upload_outlined, color: pendingColor),
            title: Text(asStrOr(asMap(jsonDecode(o.body ?? '{}'))['method'])),
            subtitle: o.lastError == null ? null : Text(o.lastError!),
            trailing: StatusChip(o.status == 'rejected' ? t.statusRejected : t.statusPendingUpload,
                color: o.status == 'rejected' ? Theme.of(context).colorScheme.error : pendingColor),
          ),
      ]),
    );
  }
}
