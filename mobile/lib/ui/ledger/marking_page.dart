import 'dart:io';

import 'package:flutter/material.dart';

import '../../app/services.dart';
import '../../core/json.dart';
import '../common.dart';
import '../widgets/marked_photo.dart';

/// Confirms point positions on a group photo: pick a point, tap the photo to place or move it.
/// Only existing points are moved here (new points are created on the web marking editor).
/// Coordinates are relative to the photo (0–1); label positions are left to the server's
/// automatic layout.
class MarkingPage extends StatefulWidget {
  const MarkingPage({super.key, required this.groupId, required this.code, required this.photo, required this.points});

  final String groupId;
  final String code;
  final JsonMap photo;
  final List<JsonMap> points;

  @override
  State<MarkingPage> createState() => _MarkingPageState();
}

class _MarkingPageState extends State<MarkingPage> {
  late final List<JsonMap> _points;
  final Map<String, Offset> _pos = {};
  final Set<String> _moved = {};
  String? _selected;
  late final Future<File> _image;
  bool _saving = false;

  String get _photoId => asStrOr(widget.photo['id']);

  @override
  void initState() {
    super.initState();
    _points = widget.points.where((p) => asBool(p['removed']) != true && asStrOr(p['id']).isNotEmpty).toList()
      ..sort((a, b) => asStrOr(a['code']).compareTo(asStrOr(b['code'])));
    for (final p in _points) {
      final x = asDouble(p['x']), y = asDouble(p['y']);
      if (asStr(p['photo_id']) == _photoId && x != null && y != null) _pos[asStrOr(p['id'])] = Offset(x, y);
    }
    _selected = _points.where((p) => !_pos.containsKey(asStrOr(p['id']))).map((p) => asStrOr(p['id'])).firstOrNull;
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    _imageInit();
  }

  bool _imageStarted = false;
  void _imageInit() {
    if (_imageStarted) return;
    _imageStarted = true;
    _image = Services.of(context).photos.ensureThumb(asStrOr(widget.photo['file_sha256']));
  }

  void _place(Offset rel) {
    final id = _selected;
    if (id == null) {
      showSnack(context, tr(context).selectPointFirst);
      return;
    }
    setState(() {
      _pos[id] = Offset(rel.dx.clamp(0.0, 1.0), rel.dy.clamp(0.0, 1.0));
      _moved.add(id);
      // Move on to the next point that has no position on this photo yet.
      _selected = _points.map((p) => asStrOr(p['id'])).where((i) => !_pos.containsKey(i)).firstOrNull ?? id;
    });
  }

  Future<void> _save() async {
    final s = Services.of(context);
    final uid = s.session.user?.id;
    if (uid == null || _moved.isEmpty) return;
    setState(() => _saving = true);
    try {
      final points = [
        for (final id in _moved)
          {
            'id': id,
            'x': double.parse(_pos[id]!.dx.toStringAsFixed(5)),
            'y': double.parse(_pos[id]!.dy.toStringAsFixed(5)),
          },
      ];
      await s.recorder.saveMarking(uid, widget.groupId, _photoId, points, label: widget.code);
      if (mounted) Navigator.pop(context, true);
    } catch (e) {
      if (mounted) {
        showSnack(context, errorText(context, e));
        setState(() => _saving = false);
      }
    }
  }

  String _codeOf(String id) {
    final p = _points.where((p) => asStrOr(p['id']) == id).firstOrNull;
    final code = asStrOr(p?['code']);
    // The group code prefix is the same for all points; show the short part.
    return code.startsWith('${widget.code}-') ? code.substring(widget.code.length + 1) : code;
  }

  @override
  Widget build(BuildContext context) {
    final t = tr(context);
    final theme = Theme.of(context);
    return PopScope(
      canPop: _moved.isEmpty || _saving,
      onPopInvokedWithResult: (didPop, _) async {
        if (didPop) return;
        if (await confirmDialog(context, t.discardChanges, t.discardChangesHint) && context.mounted) {
          setState(() => _moved.clear());
          Navigator.pop(context);
        }
      },
      child: Scaffold(
        appBar: AppBar(
          title: Text('${widget.code} · ${t.confirmMarking}'),
          actions: [
            TextButton(onPressed: _moved.isEmpty || _saving ? null : _save, child: Text(t.saveCount(_moved.length))),
          ],
        ),
        body: Column(
          children: [
            Expanded(
              child: Container(
                color: Colors.black,
                child: FutureBuilder<File>(
                  future: _image,
                  builder: (context, snap) {
                    if (snap.hasError) {
                      return Center(child: Text(errorText(context, snap.error!), style: const TextStyle(color: Colors.white)));
                    }
                    final f = snap.data;
                    if (f == null) return const Center(child: CircularProgressIndicator());
                    return FutureBuilder<Size>(
                      future: imageSize(f),
                      builder: (context, size) {
                        final sz = size.data;
                        if (sz == null) return const SizedBox.shrink();
                        return InteractiveViewer(
                          maxScale: 8,
                          child: Center(
                            child: AspectRatio(
                              aspectRatio: sz.width / sz.height,
                              child: LayoutBuilder(
                                builder: (context, c) => GestureDetector(
                                  behavior: HitTestBehavior.opaque,
                                  onTapUp: (d) => _place(Offset(d.localPosition.dx / c.maxWidth, d.localPosition.dy / c.maxHeight)),
                                  child: Stack(
                                    clipBehavior: Clip.none,
                                    children: [
                                      Positioned.fill(child: Image.file(f, fit: BoxFit.fill)),
                                      for (final e in _pos.entries)
                                        Positioned(
                                          left: e.value.dx * c.maxWidth - 14,
                                          top: e.value.dy * c.maxHeight - 14,
                                          child: GestureDetector(
                                            onTap: () => setState(() => _selected = e.key),
                                            child: _Marker(
                                              text: _codeOf(e.key),
                                              selected: e.key == _selected,
                                              moved: _moved.contains(e.key),
                                            ),
                                          ),
                                        ),
                                    ],
                                  ),
                                ),
                              ),
                            ),
                          ),
                        );
                      },
                    );
                  },
                ),
              ),
            ),
            Padding(
              padding: const EdgeInsets.fromLTRB(12, 8, 12, 0),
              child: Text(
                _selected == null ? t.selectPointFirst : t.tapToPlace(_codeOf(_selected!)),
                style: theme.textTheme.bodySmall,
              ),
            ),
            SizedBox(
              height: 56,
              child: ListView(
                scrollDirection: Axis.horizontal,
                padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 8),
                children: [
                  for (final p in _points)
                    Padding(
                      padding: const EdgeInsets.symmetric(horizontal: 4),
                      child: ChoiceChip(
                        avatar: Icon(
                          _pos.containsKey(asStrOr(p['id'])) ? Icons.place : Icons.help_outline,
                          size: 18,
                          color: _moved.contains(asStrOr(p['id'])) ? theme.colorScheme.primary : null,
                        ),
                        label: Text(_codeOf(asStrOr(p['id']))),
                        selected: _selected == asStrOr(p['id']),
                        onSelected: (_) => setState(() => _selected = asStrOr(p['id'])),
                      ),
                    ),
                ],
              ),
            ),
            const SizedBox(height: 8),
          ],
        ),
      ),
    );
  }
}

class _Marker extends StatelessWidget {
  const _Marker({required this.text, required this.selected, required this.moved});

  final String text;
  final bool selected;
  final bool moved;

  @override
  Widget build(BuildContext context) {
    final color = selected ? Colors.yellowAccent : (moved ? Colors.lightGreenAccent : Colors.white);
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Container(
          width: 28,
          height: 28,
          decoration: BoxDecoration(
            shape: BoxShape.circle,
            border: Border.all(color: color, width: selected ? 3 : 2),
            color: color.withValues(alpha: 0.2),
          ),
        ),
        const SizedBox(width: 2),
        Container(
          padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 1),
          color: Colors.black54,
          child: Text(text, style: TextStyle(color: color, fontSize: 11, fontWeight: FontWeight.w600)),
        ),
      ],
    );
  }
}
