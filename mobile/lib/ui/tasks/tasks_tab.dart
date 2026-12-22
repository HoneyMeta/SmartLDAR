import 'dart:async';

import 'package:flutter/material.dart';

import '../../app/services.dart';
import '../../core/time.dart';
import '../../data/db.dart';
import '../common.dart';
import 'point_list_page.dart';

class TasksTab extends StatefulWidget {
  const TasksTab({super.key});

  @override
  State<TasksTab> createState() => _TasksTabState();
}

class _TasksTabState extends State<TasksTab> {
  bool _refreshed = false;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_refreshed) return;
    _refreshed = true;
    unawaited(_refresh(quiet: true));
  }

  Future<void> _refresh({bool quiet = false}) async {
    final s = Services.of(context);
    final uid = s.session.user?.id;
    if (uid == null) return;
    try {
      await s.bundles.refreshTasks(uid);
    } catch (e) {
      if (mounted && !quiet) showSnack(context, errorText(context, e));
    }
  }

  @override
  Widget build(BuildContext context) {
    final s = Services.of(context);
    final t = tr(context);
    final uid = s.session.user!.id;
    return StreamBuilder<List<TaskRow>>(
      stream: s.db.watchTasks(uid),
      builder: (context, snap) {
        final tasks = snap.data ?? const [];
        return RefreshIndicator(
          onRefresh: _refresh,
          child: tasks.isEmpty
              ? ListView(children: [EmptyHint(t.noTasks, icon: Icons.checklist)])
              : ListView.builder(
                  padding: const EdgeInsets.only(bottom: 16),
                  itemCount: tasks.length,
                  itemBuilder: (context, i) => _TaskCard(task: tasks[i]),
                ),
        );
      },
    );
  }
}

class _TaskCard extends StatelessWidget {
  const _TaskCard({required this.task});

  final TaskRow task;

  Future<void> _open(BuildContext context, {bool redownload = false}) async {
    if (task.downloadedAt == null || redownload) {
      final ok = await downloadTask(context, task.id);
      if (!ok || !context.mounted) return;
    }
    await Navigator.push(context, MaterialPageRoute<void>(builder: (_) => PointListPage(taskId: task.id)));
  }

  @override
  Widget build(BuildContext context) {
    final t = tr(context);
    final theme = Theme.of(context);
    final progress = task.pointCount == 0 ? 0.0 : task.doneCount / task.pointCount;
    return Card(
      margin: const EdgeInsets.fromLTRB(12, 8, 12, 0),
      child: InkWell(
        borderRadius: BorderRadius.circular(12),
        onTap: () => _open(context),
        child: Padding(
          padding: const EdgeInsets.all(14),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Row(children: [
                Expanded(child: Text(task.name, style: theme.textTheme.titleMedium)),
                PopupMenuButton<String>(
                  onSelected: (v) => _open(context, redownload: true),
                  itemBuilder: (_) => [PopupMenuItem(value: 'download', child: Text(t.redownload))],
                ),
              ]),
              Text(task.plan, style: theme.textTheme.bodyMedium),
              Text(task.enterprise, style: theme.textTheme.bodySmall?.copyWith(color: theme.colorScheme.outline)),
              const SizedBox(height: 8),
              LinearProgressIndicator(value: progress),
              const SizedBox(height: 6),
              Wrap(spacing: 8, runSpacing: 4, crossAxisAlignment: WrapCrossAlignment.center, children: [
                Text(t.taskProgress(task.doneCount, task.pointCount), style: theme.textTheme.bodySmall),
                if (task.dueOn != null) Text(t.dueOn(displayDate(task.dueOn)), style: theme.textTheme.bodySmall),
                task.downloadedAt == null
                    ? StatusChip(t.notDownloaded)
                    : StatusChip(t.downloadedAt(displayTime(task.downloadedAt)), color: okColor),
                if (!task.onServer) StatusChip(t.taskGone, color: theme.colorScheme.error),
              ]),
            ],
          ),
        ),
      ),
    );
  }
}

/// Downloads a bundle with a progress dialog. Returns true on success.
Future<bool> downloadTask(BuildContext context, String taskId) async {
  final s = Services.of(context);
  final t = tr(context);
  final uid = s.session.user?.id;
  if (uid == null) return false;
  final progress = ValueNotifier<(int, int)>((0, 0));
  Object? error;
  var done = false;
  final dialog = showDialog<void>(
    context: context,
    barrierDismissible: false,
    builder: (c) => AlertDialog(
      title: Text(t.downloading),
      content: ValueListenableBuilder<(int, int)>(
        valueListenable: progress,
        builder: (c, p, _) => Column(mainAxisSize: MainAxisSize.min, children: [
          LinearProgressIndicator(value: p.$2 == 0 ? null : p.$1 / p.$2),
          const SizedBox(height: 8),
          Text(p.$2 == 0 ? t.downloadingBundle : t.downloadingPhotos(p.$1, p.$2)),
        ]),
      ),
    ),
  );
  try {
    await s.bundles.download(uid, taskId, onProgress: (a, b) => progress.value = (a, b));
    done = true;
  } catch (e) {
    error = e;
  }
  if (context.mounted) Navigator.of(context, rootNavigator: true).pop();
  await dialog;
  progress.dispose();
  if (error != null && context.mounted) showSnack(context, '${t.downloadFailed}: ${errorText(context, error)}');
  return done;
}
