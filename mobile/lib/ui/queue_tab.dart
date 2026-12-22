import 'package:flutter/material.dart';

import '../app/services.dart';
import '../core/time.dart';
import '../data/db.dart';
import '../sync/upload_queue.dart';
import 'common.dart';

/// The upload queue: what is still waiting, and what the server refused (待处理).
/// Refused items are never retried; the user reads the reason and dismisses them.
class QueueTab extends StatelessWidget {
  const QueueTab({super.key});

  @override
  Widget build(BuildContext context) {
    final s = Services.of(context);
    final t = tr(context);
    final uid = s.session.user!.id;
    return RefreshIndicator(
      onRefresh: s.queue.kick,
      child: ListenableBuilder(
        listenable: s.queue,
        builder: (context, _) => StreamBuilder<List<OutboxItem>>(
          stream: s.db.watchOutbox(uid, 'rejected'),
          builder: (context, rejSnap) => StreamBuilder<List<OutboxItem>>(
            stream: s.db.watchOutbox(uid, 'pending'),
            builder: (context, pendSnap) {
              final pending = pendSnap.data ?? const <OutboxItem>[];
              final rejected = rejSnap.data ?? const <OutboxItem>[];
              return ListView(
                physics: const AlwaysScrollableScrollPhysics(),
                padding: const EdgeInsets.only(bottom: 24),
                children: [
                  Card(
                    margin: const EdgeInsets.fromLTRB(12, 12, 12, 0),
                    child: ListTile(
                      leading: s.queue.running
                          ? const SizedBox(width: 24, height: 24, child: CircularProgressIndicator(strokeWidth: 2))
                          : Icon(pending.isEmpty ? Icons.cloud_done_outlined : Icons.cloud_upload_outlined),
                      title: Text(pending.isEmpty ? t.allUploaded : t.pendingCount(pending.length)),
                      subtitle: Text(s.queue.lastSuccessAt == null ? t.uploadHint : t.lastUpload(displayTime(s.queue.lastSuccessAt!))),
                      trailing: FilledButton.tonal(
                        onPressed: s.queue.running ? null : () => s.queue.kick(),
                        child: Text(t.uploadNow),
                      ),
                    ),
                  ),
                  if (rejected.isNotEmpty) ...[
                    SectionTitle(t.rejectedTitle(rejected.length)),
                    Padding(
                      padding: const EdgeInsets.symmetric(horizontal: 16),
                      child: Text(t.rejectedHint, style: Theme.of(context).textTheme.bodySmall),
                    ),
                    for (final o in rejected) _ItemTile(item: o, rejected: true),
                  ],
                  if (pending.isNotEmpty) ...[
                    SectionTitle(t.waitingTitle),
                    for (final o in pending) _ItemTile(item: o, rejected: false),
                  ],
                ],
              );
            },
          ),
        ),
      ),
    );
  }
}

String kindLabel(L10n t, String kind) => switch (kind) {
      OutboxKind.file => t.kindFile,
      OutboxKind.detection => t.kindDetection,
      OutboxKind.repairAction => t.kindRepairAction,
      OutboxKind.qcCheck => t.zeroSpanCheck,
      OutboxKind.background => t.backgroundRecord,
      OutboxKind.groupPhoto => t.kindGroupPhoto,
      OutboxKind.marking => t.kindMarking,
      _ => kind,
    };

IconData _kindIcon(String kind) => switch (kind) {
      OutboxKind.file => Icons.image_outlined,
      OutboxKind.detection => Icons.sensors,
      OutboxKind.repairAction => Icons.build_outlined,
      OutboxKind.qcCheck => Icons.tune,
      OutboxKind.background => Icons.air,
      OutboxKind.groupPhoto => Icons.photo_camera_outlined,
      OutboxKind.marking => Icons.place_outlined,
      _ => Icons.description_outlined,
    };

class _ItemTile extends StatelessWidget {
  const _ItemTile({required this.item, required this.rejected});

  final OutboxItem item;
  final bool rejected;

  @override
  Widget build(BuildContext context) {
    final t = tr(context);
    final s = Services.of(context);
    final theme = Theme.of(context);
    final lines = <String>[
      displayTime(item.createdAt),
      if (item.lastError != null && item.lastError!.isNotEmpty) item.lastError!,
      if (!rejected && item.attempts > 0) t.attempts(item.attempts),
    ];
    return ListTile(
      leading: Icon(_kindIcon(item.kind), color: rejected ? theme.colorScheme.error : null),
      title: Text([kindLabel(t, item.kind), if (item.label.isNotEmpty) item.label].join(' · ')),
      subtitle: Text(lines.join('\n'), style: rejected ? TextStyle(color: theme.colorScheme.error) : null),
      isThreeLine: lines.length > 2,
      trailing: rejected
          ? IconButton(
              tooltip: t.dismiss,
              icon: const Icon(Icons.done),
              onPressed: () async {
                if (await confirmDialog(context, t.dismiss, t.dismissConfirm)) await s.queue.dismiss(item.seq);
              },
            )
          : null,
    );
  }
}
