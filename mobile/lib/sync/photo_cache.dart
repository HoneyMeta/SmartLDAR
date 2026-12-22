import 'dart:io';

import 'package:path/path.dart' as p;

import '../core/api.dart';

/// Group photos and marked images on disk. Originals are addressed by sha256 and never change;
/// marked images are rendered by the server per photo id and refreshed with each bundle.
class PhotoCache {
  PhotoCache(this.dir, this.api);

  final Directory dir;
  final ApiClient api;

  static const maxSide = 1600;

  File thumbFile(String sha256) => File(p.join(dir.path, 'photo_${sha256}_$maxSide.jpg'));
  File markedFile(String photoId) => File(p.join(dir.path, 'marked_${photoId}_$maxSide.jpg'));

  Future<File> ensureThumb(String sha256) async {
    final f = thumbFile(sha256);
    if (await f.exists()) return f;
    final bytes = await api.getBytes('/api/files/$sha256/thumb', query: {'max': '$maxSide'});
    return _write(f, bytes);
  }

  Future<File> ensureMarked(String photoId, {bool refresh = false}) async {
    final f = markedFile(photoId);
    if (!refresh && await f.exists()) return f;
    final bytes = await api.getBytes('/api/photos/$photoId/marked.jpg', query: {'max': '$maxSide'});
    return _write(f, bytes);
  }

  Future<File> _write(File f, List<int> bytes) async {
    await dir.create(recursive: true);
    final tmp = File('${f.path}.part');
    await tmp.writeAsBytes(bytes, flush: true);
    return tmp.rename(f.path);
  }
}
