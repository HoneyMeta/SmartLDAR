import 'dart:convert';

import '../../core/json.dart';
import '../../data/bundle.dart';
import '../../data/db.dart';

/// A task point with what the phone knows about it: the server state from the bundle and the
/// latest record made here.
class PointView {
  PointView(this.point, this.local);

  final PointRow point;

  /// Latest local record of this point in this task (newest first).
  final DetectionRow? local;

  LastDetection? get last => point.lastJson == null ? null : LastDetection(asMap(jsonDecode(point.lastJson!)));

  JsonMap? get result => local?.resultJson == null ? null : asMap(jsonDecode(local!.resultJson!));

  bool get localPending => local?.status == 'pending';
  bool get localRejected => local?.status == 'rejected';
  bool get localDone => local?.status == 'done';

  /// Still to be measured in this task.
  bool get todo => (local == null || localRejected) && !point.done;

  /// The server's verdict as far as the phone knows (null: unknown or not yet uploaded).
  bool? get isLeak {
    if (localDone) return asBool(result?['is_leak']) ?? false;
    if (localPending) return null;
    if (local != null && localRejected && point.done) return last?.isLeak;
    if (point.done || last != null) return last?.isLeak;
    return null;
  }

  double? get sv {
    if (localDone) return asDouble(result?['sv']);
    if (localPending) return null;
    return last?.sv;
  }
}

enum PointFilter { all, todo, leak, inaccessible }

List<PointView> buildViews(List<PointRow> points, List<DetectionRow> localNewestFirst) {
  final latest = <String, DetectionRow>{};
  for (final d in localNewestFirst) {
    latest.putIfAbsent(d.pointId, () => d);
  }
  return [for (final p in points) PointView(p, latest[p.pointId])];
}

bool pointMatches(PointView v, PointFilter f) => switch (f) {
      PointFilter.all => true,
      PointFilter.todo => v.todo,
      PointFilter.leak => v.isLeak == true,
      PointFilter.inaccessible => !v.point.accessible,
    };

/// The next point to measure after [seq] in route order (wraps around), or null when done.
PointView? nextTodo(List<PointView> views, int seq) {
  final after = views.where((v) => v.todo && v.point.seq > seq);
  if (after.isNotEmpty) return after.first;
  final before = views.where((v) => v.todo && v.point.seq < seq);
  return before.isEmpty ? null : before.first;
}
