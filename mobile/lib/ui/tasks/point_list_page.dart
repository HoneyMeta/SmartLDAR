import 'package:flutter/material.dart';

import '../../app/services.dart';
import '../../app/session.dart';
import '../../data/db.dart';
import '../common.dart';
import '../ledger/group_list_page.dart';
import 'detection_page.dart';
import 'point_status.dart';

class PointListPage extends StatefulWidget {
  const PointListPage({super.key, required this.taskId});

  final String taskId;

  @override
  State<PointListPage> createState() => _PointListPageState();
}

class _PointListPageState extends State<PointListPage> {
  PointFilter _filter = PointFilter.todo;

  @override
  Widget build(BuildContext context) {
    final s = Services.of(context);
    final t = tr(context);
    final canLedger = s.session.user?.can(Perm.ledgerWrite) ?? false;
    return StreamBuilder<TaskRow?>(
      stream: s.db.watchTask(widget.taskId),
      builder: (context, taskSnap) {
        final task = taskSnap.data;
        return Scaffold(
          appBar: AppBar(
            title: Text(task?.name ?? ''),
            actions: [
              if (canLedger)
                IconButton(
                  tooltip: t.groupPhotos,
                  icon: const Icon(Icons.photo_library_outlined),
                  onPressed: () => Navigator.push(context, MaterialPageRoute<void>(builder: (_) => GroupListPage(taskId: widget.taskId))),
                ),
            ],
          ),
          body: StreamBuilder<List<PointRow>>(
            stream: s.db.watchPoints(widget.taskId),
            builder: (context, pointSnap) => StreamBuilder<List<DetectionRow>>(
              stream: s.db.watchTaskDetections(widget.taskId),
              builder: (context, detSnap) {
                final views = buildViews(pointSnap.data ?? const [], detSnap.data ?? const []);
                final shown = views.where((v) => pointMatches(v, _filter)).toList();
                final counts = {for (final f in PointFilter.values) f: views.where((v) => pointMatches(v, f)).length};
                return Column(
                  children: [
                    SingleChildScrollView(
                      scrollDirection: Axis.horizontal,
                      padding: const EdgeInsets.fromLTRB(12, 8, 12, 4),
                      child: Row(children: [
                        for (final f in PointFilter.values)
                          Padding(
                            padding: const EdgeInsets.only(right: 8),
                            child: ChoiceChip(
                              label: Text('${_filterLabel(t, f)} ${counts[f]}'),
                              selected: _filter == f,
                              onSelected: (_) => setState(() => _filter = f),
                            ),
                          ),
                      ]),
                    ),
                    Expanded(
                      child: shown.isEmpty
                          ? EmptyHint(_filter == PointFilter.todo ? t.allDone : t.noPoints, icon: Icons.done_all)
                          : ListView.separated(
                              itemCount: shown.length,
                              separatorBuilder: (_, _) => const Divider(height: 1),
                              itemBuilder: (context, i) => _PointTile(
                                view: shown[i],
                                onTap: () => Navigator.push(
                                  context,
                                  MaterialPageRoute<void>(builder: (_) => DetectionPage.task(taskId: widget.taskId, pointId: shown[i].point.pointId)),
                                ),
                              ),
                            ),
                    ),
                  ],
                );
              },
            ),
          ),
        );
      },
    );
  }

  String _filterLabel(L10n t, PointFilter f) => switch (f) {
        PointFilter.all => t.filterAll,
        PointFilter.todo => t.filterTodo,
        PointFilter.leak => t.filterLeak,
        PointFilter.inaccessible => t.filterInaccessible,
      };
}

class _PointTile extends StatelessWidget {
  const _PointTile({required this.view, required this.onTap});

  final PointView view;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final t = tr(context);
    final p = view.point;
    final theme = Theme.of(context);
    final Widget status;
    if (view.localPending) {
      status = StatusChip(t.statusPendingUpload, color: pendingColor);
    } else if (view.localRejected) {
      status = StatusChip(t.statusRejected, color: theme.colorScheme.error);
    } else if (view.isLeak == true) {
      status = StatusChip('${t.leak} ${fmtNum(view.sv)}', color: leakColor);
    } else if (!view.todo) {
      status = StatusChip(view.sv == null ? t.statusMeasured : '${t.statusMeasured} ${fmtNum(view.sv)}', color: okColor);
    } else {
      status = StatusChip(t.statusTodo);
    }
    return ListTile(
      onTap: onTap,
      leading: CircleAvatar(
        radius: 18,
        backgroundColor: p.accessible ? theme.colorScheme.primaryContainer : theme.colorScheme.surfaceContainerHighest,
        child: Text('${p.seq}', style: const TextStyle(fontSize: 12)),
      ),
      // A point code must never break across lines: shrink it a little instead when the status chip is
      // wide (English labels, large readings, narrow phones).
      title: FittedBox(
        fit: BoxFit.scaleDown,
        alignment: Alignment.centerLeft,
        child: Text(p.code, maxLines: 1, softWrap: false, style: const TextStyle(fontFamily: 'monospace', fontSize: 14)),
      ),
      subtitle: Text([
        t.component(p.component),
        t.medium(p.medium),
        if (p.material != null && p.material!.isNotEmpty) p.material!,
        if (!p.accessible) t.inaccessible,
      ].join(' · ')),
      trailing: status,
    );
  }
}
