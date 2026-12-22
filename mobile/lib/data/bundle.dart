// The offline task bundle, GET /api/my/tasks/{id}/bundle (docs/mobile-api.md §3).

import '../core/json.dart';

class BundleTask {
  BundleTask(this.json);

  final JsonMap json;

  String get id => asStrOr(json['id']);
  String get name => asStrOr(json['name']);
  String get kind => asStrOr(json['kind'], 'periodic');
  String? get dueOn => asStr(json['due_on']);
  String get enterpriseId => asStrOr(json['enterprise_id']);
  String get enterprise => asStrOr(json['enterprise']);
  String? get unitId => asStr(json['unit_id']);
  String get unit => asStrOr(json['unit']);
  String get plan => asStrOr(json['plan']);
}

class LastDetection {
  LastDetection(this.json);

  final JsonMap json;

  String? get id => asStr(json['id']);
  double? get sv => asDouble(json['sv']);
  bool get isLeak => asBool(json['is_leak']) ?? false;
  String? get startedAt => asStr(json['started_at']);
  String get detector => asStrOr(json['detector']);
}

class BundlePoint {
  BundlePoint(this.json);

  final JsonMap json;

  String get pointId => asStrOr(json['point_id']);
  int get seq => asInt(json['seq']) ?? 0;
  String get code => asStrOr(json['code']);
  String get component => asStrOr(json['component']);
  String get medium => asStrOr(json['medium']);
  bool get accessible => asBool(json['accessible']) ?? true;
  bool get done => asBool(json['done']) ?? false;
  String? get groupId => asStr(json['group_id']);
  String? get groupCode => asStr(json['group_code']);
  String? get tagNo => asStr(json['tag_no']);
  double? get sizeMm => asDouble(json['size_mm']);
  String? get material => asStr(json['material']);
  String? get photoId => asStr(json['photo_id']);
  double? get x => asDouble(json['x']);
  double? get y => asDouble(json['y']);
  double? get threshold => asDouble(json['threshold']);
  String? get thresholdRef => asStr(json['threshold_ref']);
  LastDetection? get last => json['last'] is Map ? LastDetection(asMap(json['last'])) : null;
}

class BundlePhoto {
  BundlePhoto(this.json);

  final JsonMap json;

  String get id => asStrOr(json['id']);
  String get sha256 => asStrOr(json['sha256']);
  int? get version => asInt(json['version']);
  int? get width => asInt(json['width']);
  int? get height => asInt(json['height']);
}

class BundleGroup {
  BundleGroup(this.json);

  final JsonMap json;

  String get id => asStrOr(json['id']);
  String get code => asStrOr(json['code']);
  String? get tagNo => asStr(json['tag_no']);
  String? get location => asStr(json['location']);
  BundlePhoto? get photo => json['photo'] is Map ? BundlePhoto(asMap(json['photo'])) : null;
}

class BundleInstrument {
  BundleInstrument(this.json);

  final JsonMap json;

  String get id => asStrOr(json['id']);
  String get model => asStrOr(json['model']);
  String get serial => asStrOr(json['serial']);
  String get detectorType => asStrOr(json['detector_type'], 'FID');
  String get driver => asStrOr(json['driver'], 'manual');
  String? get calibrationDue => asStr(json['calibration_due']);
}

class QcParams {
  const QcParams({this.minDwellSeconds = 10, this.minGapSeconds = 5});

  factory QcParams.fromJson(Object? v) {
    final m = asMap(v);
    return QcParams(
      minDwellSeconds: asDouble(m['min_dwell_seconds']) ?? 10,
      minGapSeconds: asDouble(m['min_gap_seconds']) ?? 5,
    );
  }

  final double minDwellSeconds;
  final double minGapSeconds;

  JsonMap toJson() => {'min_dwell_seconds': minDwellSeconds, 'min_gap_seconds': minGapSeconds};
}

class Bundle {
  Bundle(this.json)
      : task = BundleTask(asMap(json['task'])),
        points = asMapList(json['points']).map(BundlePoint.new).toList()..sort((a, b) => a.seq.compareTo(b.seq)),
        groups = asMapList(json['groups']).map(BundleGroup.new).toList(),
        instruments = asMapList(json['instruments']).map(BundleInstrument.new).toList(),
        responseFactors = asMapList(json['response_factors']),
        qc = QcParams.fromJson(json['qc']);

  final JsonMap json;
  final BundleTask task;
  final List<BundlePoint> points;
  final List<BundleGroup> groups;
  final List<BundleInstrument> instruments;
  final List<JsonMap> responseFactors;
  final QcParams qc;

  String? get serverTime => asStr(json['server_time']);

  /// Photo ids the points are marked on (one marked image each).
  Set<String> get markedPhotoIds => {for (final p in points) ?p.photoId};

  /// What the task row keeps besides the normalized tables.
  JsonMap get extra => {
        'instruments': json['instruments'],
        'response_factors': json['response_factors'],
        'qc': qc.toJson(),
      };
}

/// The extra bundle data stored with a task row.
class TaskExtra {
  TaskExtra(this.json);

  final JsonMap json;

  QcParams get qc => QcParams.fromJson(json['qc']);
  List<BundleInstrument> get instruments => asMapList(json['instruments']).map(BundleInstrument.new).toList();

  /// Response factor for an instrument model and material, when the bundle has one (hint only;
  /// the server fills it in).
  double? responseFactor(String model, String? material) {
    if (material == null) return null;
    for (final rf in asMapList(json['response_factors'])) {
      if (asStr(rf['instrument_model']) == model && asStr(rf['material']) == material) return asDouble(rf['factor']);
    }
    return null;
  }
}
