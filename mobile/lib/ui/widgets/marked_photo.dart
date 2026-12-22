import 'dart:io';
import 'dart:ui' as ui;

import 'package:flutter/material.dart';

import '../common.dart';

final Map<String, Size> _sizes = {};

Future<Size> imageSize(File f) async {
  final cached = _sizes[f.path];
  if (cached != null) return cached;
  final buffer = await ui.ImmutableBuffer.fromUint8List(await f.readAsBytes());
  final desc = await ui.ImageDescriptor.encoded(buffer);
  final size = Size(desc.width.toDouble(), desc.height.toDouble());
  desc.dispose();
  buffer.dispose();
  _sizes[f.path] = size;
  return size;
}

/// A group photo (or the server-rendered marked image) with the current point ringed.
/// [x]/[y] are relative to the image (0–1). Pinch to zoom.
class MarkedPhoto extends StatelessWidget {
  const MarkedPhoto({super.key, required this.file, this.x, this.y, this.height = 260});

  final File? file;
  final double? x;
  final double? y;
  final double height;

  @override
  Widget build(BuildContext context) {
    final f = file;
    final theme = Theme.of(context);
    if (f == null || !f.existsSync()) {
      return Container(
        height: 120,
        color: theme.colorScheme.surfaceContainerHighest,
        alignment: Alignment.center,
        child: Text(tr(context).noPhoto, style: TextStyle(color: theme.colorScheme.outline)),
      );
    }
    return FutureBuilder<Size>(
      future: imageSize(f),
      builder: (context, snap) {
        final size = snap.data;
        if (size == null) return SizedBox(height: height);
        return Container(
          height: height,
          color: Colors.black,
          child: InteractiveViewer(
            maxScale: 6,
            child: Center(
              child: AspectRatio(
                aspectRatio: size.width / size.height,
                child: LayoutBuilder(
                  builder: (context, c) => Stack(
                    children: [
                      Positioned.fill(child: Image.file(f, fit: BoxFit.fill)),
                      if (x != null && y != null)
                        Positioned(
                          left: x! * c.maxWidth - 18,
                          top: y! * c.maxHeight - 18,
                          child: IgnorePointer(
                            child: Container(
                              width: 36,
                              height: 36,
                              decoration: BoxDecoration(
                                shape: BoxShape.circle,
                                border: Border.all(color: Colors.yellowAccent, width: 3),
                                color: Colors.yellowAccent.withValues(alpha: 0.15),
                              ),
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
  }
}
