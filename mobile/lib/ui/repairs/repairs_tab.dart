import 'dart:async';
import 'dart:convert';

import 'package:flutter/material.dart';

import '../../app/services.dart';
import '../../core/json.dart';
import '../../core/time.dart';
import '../common.dart';
import 'repair_detail_page.dart';

/// Whether a repair is past its deadline. Same rule as the server and the web app: only open and
/// attempted repairs can be overdue; an approved delay or a repair waiting for its re-test is not.
bool repairOverdue(String status, DateTime? due, DateTime now) =>
    (status == 'open' || status == 'attempted') && due != null && due.isBefore(now);

/// Open, attempted and delayed repairs (docs/mobile-api.md §4.3). Cached for offline viewing.
class RepairsTab extends StatefulWidget {
  const RepairsTab({super.key});

  @override
  State<RepairsTab> createState() => _RepairsTabState();
}

class _RepairsTabState extends State<RepairsTab> {
  static const statuses = ['open', 'attempted', 'delayed'];
  static const cacheKey = 'cache.repairs';

  List<JsonMap> _items = [];
  bool _loading = false;
  bool _offline = false;
  String _filter = 'all';
  bool _init = false;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_init) return;
    _init = true;
    unawaited(_loadCache().then((_) => _refresh()));
  }

  Future<void> _loadCache() async {
    final c = await Services.of(context).db.getKv(cacheKey);
    if (c != null && mounted) setState(() => _items = asMapList(jsonDecode(c)));
  }

  Future<void> _refresh() async {
    final s = Services.of(context);
    setState(() => _loading = true);
    try {
      final all = <JsonMap>[];
      for (final st in statuses) {
        final res = asMap(await s.api.getJson('/api/e/repair', query: {'f.status': st, 'size': '200'}));
        all.addAll(asMapList(res['items']));
      }
      all.sort((a, b) => asStrOr(a['repair_due']).compareTo(asStrOr(b['repair_due'])));
      await s.db.setKv(cacheKey, jsonEncode(all));
      if (mounted) {
        setState(() {
          _items = all;
          _offline = false;
        });
      }
    } catch (e) {
      if (mounted) {
        setState(() => _offline = true);
        showSnack(context, errorText(context, e));
      }
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = tr(context);
    final shown = _filter == 'all' ? _items : _items.where((r) => r['status'] == _filter).toList();
    return Column(children: [
      SingleChildScrollView(
        scrollDirection: Axis.horizontal,
        padding: const EdgeInsets.fromLTRB(12, 8, 12, 4),
        child: Row(children: [
          for (final f in ['all', ...statuses])
            Padding(
              padding: const EdgeInsets.only(right: 8),
              child: ChoiceChip(
                label: Text(f == 'all' ? t.filterAll : t.repairStatus(f)),
                selected: _filter == f,
                onSelected: (_) => setState(() => _filter = f),
              ),
            ),
        ]),
      ),
      if (_loading) const LinearProgressIndicator(),
      if (_offline) Padding(padding: const EdgeInsets.all(8), child: Text(t.offlineCached, style: Theme.of(context).textTheme.bodySmall)),
      Expanded(
        child: RefreshIndicator(
          onRefresh: _refresh,
          child: shown.isEmpty
              ? ListView(children: [EmptyHint(t.noRepairs, icon: Icons.build_outlined)])
              : ListView.separated(
                  itemCount: shown.length,
                  separatorBuilder: (_, _) => const Divider(height: 1),
                  itemBuilder: (context, i) => _RepairTile(repair: shown[i]),
                ),
        ),
      ),
    ]);
  }
}

class _RepairTile extends StatelessWidget {
  const _RepairTile({required this.repair});

  final JsonMap repair;

  @override
  Widget build(BuildContext context) {
    final t = tr(context);
    final due = parseTime(asStr(repair['repair_due']));
    final status = asStrOr(repair['status']);
    final overdue = repairOverdue(status, due, DateTime.now());
    return ListTile(
      title: FittedBox(
        fit: BoxFit.scaleDown,
        alignment: Alignment.centerLeft,
        child: Text(asStrOr(repair['point_id__label'], asStrOr(repair['point_id'])),
            maxLines: 1, softWrap: false, style: const TextStyle(fontFamily: 'monospace', fontSize: 14)),
      ),
      subtitle: Text([
        t.foundAt(displayTime(parseTime(asStr(repair['found_at'])))),
        if (due != null) t.repairDue(displayTime(due)),
      ].join('\n')),
      isThreeLine: true,
      trailing: Column(mainAxisAlignment: MainAxisAlignment.center, crossAxisAlignment: CrossAxisAlignment.end, children: [
        StatusChip(t.repairStatus(status), color: status == 'open' ? leakColor : pendingColor),
        if (overdue) Padding(padding: const EdgeInsets.only(top: 4), child: StatusChip(t.overdue, color: leakColor)),
      ]),
      onTap: () => Navigator.push(context, MaterialPageRoute<void>(builder: (_) => RepairDetailPage(repairId: asStrOr(repair['id']), summary: repair))),
    );
  }
}
