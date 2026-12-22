import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:flutter/material.dart';

import '../../app/services.dart';
import '../../app/session.dart';
import '../../core/json.dart';
import '../../core/time.dart';
import '../../data/db.dart';
import '../../sync/upload_queue.dart';
import '../camera_page.dart';
import '../common.dart';
import 'marking_page.dart';

/// The point groups of a task, for taking new group photos and confirming point positions
/// (ledger.write, docs/mobile-api.md §4.5).
class GroupListPage extends StatelessWidget {
  const GroupListPage({super.key, required this.taskId});

  final String taskId;

  @override
  Widget build(BuildContext context) {
    final s = Services.of(context);
    final t = tr(context);
    return Scaffold(
      appBar: AppBar(title: Text(t.groupPhotos)),
      body: StreamBuilder<List<PointRow>>(
        stream: s.db.watchPoints(taskId),
        builder: (context, snap) {
          final groups = <String, (String, int)>{};
          for (final p in snap.data ?? const <PointRow>[]) {
            final id = p.groupId;
            if (id == null) continue;
            final cur = groups[id];
            groups[id] = (p.groupCode ?? cur?.$1 ?? '', (cur?.$2 ?? 0) + 1);
          }
          if (snap.hasData && groups.isEmpty) return EmptyHint(t.noGroups);
          final ids = groups.keys.toList()..sort((a, b) => groups[a]!.$1.compareTo(groups[b]!.$1));
          return ListView.separated(
            itemCount: ids.length,
            separatorBuilder: (_, _) => const Divider(height: 1),
            itemBuilder: (context, i) {
              final id = ids[i];
              final (code, n) = groups[id]!;
              return FutureBuilder<GroupRow?>(
                future: s.db.group(id),
                builder: (context, g) => ListTile(
                  leading: Icon(g.data?.photoId == null ? Icons.hide_image_outlined : Icons.photo_outlined),
                  title: Text(code),
                  subtitle: Text([
                    if ((g.data?.tagNo ?? '').isNotEmpty) g.data!.tagNo!,
                    t.pointCount(n),
                    if (g.data?.photoVersion != null) t.photoVersion(g.data!.photoVersion!),
                  ].join(' · ')),
                  trailing: const Icon(Icons.chevron_right),
                  onTap: () => Navigator.push(context, MaterialPageRoute<void>(builder: (_) => GroupPage(groupId: id, code: code))),
                ),
              );
            },
          );
        },
      ),
    );
  }
}

/// One group: its photo versions on the server, photos waiting to upload, and the actions.
class GroupPage extends StatefulWidget {
  const GroupPage({super.key, required this.groupId, required this.code});

  final String groupId;
  final String code;

  @override
  State<GroupPage> createState() => _GroupPageState();
}

class _GroupPageState extends State<GroupPage> {
  JsonMap? _detail;
  bool _loading = false;
  bool _offline = false;
  Object? _error;

  String get _cacheKey => 'cache.group.${widget.groupId}';

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_detail == null && !_loading) unawaited(_load());
  }

  Future<void> _load() async {
    final s = Services.of(context);
    setState(() => _loading = true);
    final cached = await s.db.getKv(_cacheKey);
    if (cached != null && mounted) setState(() => _detail = asMap(jsonDecode(cached)));
    try {
      final d = asMap(await s.api.getJson('/api/groups/${widget.groupId}'));
      await s.db.setKv(_cacheKey, jsonEncode(d));
      if (mounted) {
        setState(() {
          _detail = d;
          _offline = false;
          _error = null;
        });
      }
    } catch (e) {
      if (mounted) {
        setState(() {
          _offline = true;
          _error = e;
        });
      }
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  List<JsonMap> get _photos => asMapList(_detail?['photos']);

  JsonMap? get _activeOverview =>
      _photos.where((p) => asStr(p['kind']) == 'overview' && asStr(p['status']) == 'active').firstOrNull ??
      _photos.where((p) => asStr(p['kind']) == 'overview').firstOrNull;

  Future<void> _newPhoto() async {
    final s = Services.of(context);
    final t = tr(context);
    final uid = s.session.user?.id;
    if (uid == null) return;
    final photo = await CameraPage.take(context);
    if (photo == null || !mounted) return;
    final choice = await showDialog<(String, String)>(context: context, builder: (_) => const _PhotoKindDialog());
    if (choice == null) {
      try {
        await File(photo.path).delete();
      } catch (_) {}
      return;
    }
    await s.recorder.saveGroupPhoto(uid, widget.groupId, photo,
        kind: choice.$1, scopeNote: choice.$2, deviceId: s.session.device?.deviceId, label: widget.code);
    if (mounted) showSnack(context, t.photoQueued);
  }

  Future<void> _mark(JsonMap photo) async {
    final saved = await Navigator.push<bool>(
      context,
      MaterialPageRoute(builder: (_) => MarkingPage(groupId: widget.groupId, code: widget.code, photo: photo, points: asMapList(_detail?['points']))),
    );
    if (saved == true && mounted) showSnack(context, tr(context).savedPending);
  }

  @override
  Widget build(BuildContext context) {
    final s = Services.of(context);
    final t = tr(context);
    final canWrite = s.session.user?.can(Perm.ledgerWrite) ?? false;
    final overview = _activeOverview;
    return Scaffold(
      appBar: AppBar(
        title: Text(widget.code),
        actions: [IconButton(onPressed: _loading ? null : _load, icon: const Icon(Icons.refresh), tooltip: t.refresh)],
      ),
      floatingActionButton: canWrite
          ? FloatingActionButton.extended(onPressed: _newPhoto, icon: const Icon(Icons.add_a_photo_outlined), label: Text(t.newGroupPhoto))
          : null,
      body: RefreshIndicator(
        onRefresh: _load,
        child: ListView(
          physics: const AlwaysScrollableScrollPhysics(),
          padding: const EdgeInsets.only(bottom: 96),
          children: [
            if (_loading && _detail == null) const LinearProgressIndicator(),
            if (_offline)
              MaterialBanner(
                content: Text(_detail == null ? errorText(context, _error ?? '') : t.offlineCached),
                actions: [TextButton(onPressed: _load, child: Text(t.retry))],
              ),
            _PendingPhotos(groupId: widget.groupId),
            if (_detail != null) ...[
              SectionTitle(t.photoVersions),
              if (_photos.isEmpty) Padding(padding: const EdgeInsets.all(16), child: Text(t.noPhoto)),
              for (final p in _photos) _PhotoTile(photo: p),
              if (canWrite) ...[
                const SizedBox(height: 8),
                Padding(
                  padding: const EdgeInsets.symmetric(horizontal: 16),
                  child: FilledButton.icon(
                    onPressed: overview == null || _offline ? null : () => _mark(overview),
                    icon: const Icon(Icons.place_outlined),
                    label: Text(t.confirmMarking),
                  ),
                ),
                Padding(
                  padding: const EdgeInsets.fromLTRB(16, 6, 16, 0),
                  child: Text(t.markingHint, style: Theme.of(context).textTheme.bodySmall),
                ),
              ],
            ],
          ],
        ),
      ),
    );
  }
}

class _PhotoTile extends StatelessWidget {
  const _PhotoTile({required this.photo});

  final JsonMap photo;

  @override
  Widget build(BuildContext context) {
    final s = Services.of(context);
    final t = tr(context);
    final sha = asStrOr(photo['file_sha256']);
    final active = asStr(photo['status']) == 'active';
    final taken = parseTime(asStr(photo['taken_at']));
    return ListTile(
      leading: SizedBox(
        width: 64,
        height: 48,
        child: sha.isEmpty
            ? const Icon(Icons.image_not_supported_outlined)
            : FutureBuilder<File>(
                future: s.photos.ensureThumb(sha),
                builder: (context, f) => f.hasData ? Image.file(f.data!, fit: BoxFit.cover) : const Icon(Icons.image_outlined),
              ),
      ),
      title: Text('v${asInt(photo['version'])?.toString() ?? '?'} ·${asStr(photo['kind']) == 'detail' ? t.photoDetail : t.photoOverview}'),
      subtitle: Text([
        if (taken != null) displayTime(taken),
        if (asStrOr(photo['scope_note']).isNotEmpty) asStrOr(photo['scope_note']),
      ].join(' · ')),
      trailing: StatusChip(active ? t.photoActive : t.photoRetired, color: active ? okColor : null),
    );
  }
}

/// Group photos of this group still in the upload queue.
class _PendingPhotos extends StatelessWidget {
  const _PendingPhotos({required this.groupId});

  final String groupId;

  @override
  Widget build(BuildContext context) {
    final s = Services.of(context);
    final t = tr(context);
    final uid = s.session.user!.id;
    final path = '/api/groups/$groupId/photos';
    return StreamBuilder<List<OutboxItem>>(
      stream: s.db.watchOutbox(uid, 'pending'),
      builder: (context, snap) {
        final items = (snap.data ?? const <OutboxItem>[]).where((o) => o.kind == OutboxKind.groupPhoto && o.path == path).toList();
        if (items.isEmpty) return const SizedBox.shrink();
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            SectionTitle(t.waitingTitle),
            for (final o in items)
              ListTile(
                dense: true,
                leading: const Icon(Icons.cloud_upload_outlined),
                title: Text(asStr(asMap(jsonDecode(o.body ?? '{}'))['kind']) == 'detail' ? t.photoDetail : t.photoOverview),
                subtitle: Text(displayTime(o.createdAt)),
                trailing: StatusChip(t.statusPendingUpload, color: pendingColor),
              ),
          ],
        );
      },
    );
  }
}

/// Asks for the photo kind (overview replaces the active overview photo) and a scope note.
class _PhotoKindDialog extends StatefulWidget {
  const _PhotoKindDialog();

  @override
  State<_PhotoKindDialog> createState() => _PhotoKindDialogState();
}

class _PhotoKindDialogState extends State<_PhotoKindDialog> {
  String _kind = 'overview';
  final _note = TextEditingController();

  @override
  void dispose() {
    _note.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final t = tr(context);
    return AlertDialog(
      title: Text(t.newGroupPhoto),
      content: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SegmentedButton<String>(
            segments: [
              ButtonSegment(value: 'overview', label: Text(t.photoOverview)),
              ButtonSegment(value: 'detail', label: Text(t.photoDetail)),
            ],
            selected: {_kind},
            onSelectionChanged: (v) => setState(() => _kind = v.first),
          ),
          const SizedBox(height: 6),
          Text(_kind == 'overview' ? t.overviewHint : t.detailHint, style: Theme.of(context).textTheme.bodySmall),
          const SizedBox(height: 12),
          TextField(controller: _note, decoration: InputDecoration(labelText: t.scopeNote)),
        ],
      ),
      actions: [
        TextButton(onPressed: () => Navigator.pop(context), child: Text(t.cancel)),
        FilledButton(onPressed: () => Navigator.pop(context, (_kind, _note.text.trim())), child: Text(t.save)),
      ],
    );
  }
}
