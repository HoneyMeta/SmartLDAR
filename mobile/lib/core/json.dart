// Small helpers for reading decoded JSON without unchecked casts.

typedef JsonMap = Map<String, Object?>;

JsonMap asMap(Object? v) {
  if (v is Map<String, Object?>) return v;
  if (v is Map) return v.map((k, val) => MapEntry(k.toString(), val as Object?));
  return <String, Object?>{};
}

List<Object?> asList(Object? v) => v is List ? List<Object?>.from(v) : const [];

String? asStr(Object? v) {
  if (v == null) return null;
  if (v is String) return v;
  return v.toString();
}

String asStrOr(Object? v, [String fallback = '']) => asStr(v) ?? fallback;

double? asDouble(Object? v) {
  if (v is num) return v.toDouble();
  if (v is String) return double.tryParse(v);
  return null;
}

int? asInt(Object? v) {
  if (v is int) return v;
  if (v is num) return v.toInt();
  if (v is String) return int.tryParse(v);
  return null;
}

bool? asBool(Object? v) {
  if (v is bool) return v;
  if (v is num) return v != 0;
  if (v is String) return v == 'true' || v == '1';
  return null;
}

List<JsonMap> asMapList(Object? v) => asList(v).map(asMap).toList();
