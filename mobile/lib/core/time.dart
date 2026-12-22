// RFC 3339 timestamps with the local offset, as the server expects (docs/mobile-api.md §4.2).

String _two(int n) => n.toString().padLeft(2, '0');

/// Formats [t] in local time with its UTC offset, e.g. `2026-12-21T09:00:05+08:00`.
/// Seconds precision unless [millis] is set (used for raw instrument series).
String rfc3339(DateTime t, {bool millis = false}) {
  final l = t.toLocal();
  final off = l.timeZoneOffset;
  final sign = off.isNegative ? '-' : '+';
  final mins = off.inMinutes.abs();
  final b = StringBuffer()
    ..write(l.year.toString().padLeft(4, '0'))
    ..write('-${_two(l.month)}-${_two(l.day)}')
    ..write('T${_two(l.hour)}:${_two(l.minute)}:${_two(l.second)}');
  if (millis) b.write('.${l.millisecond.toString().padLeft(3, '0')}');
  b.write('$sign${_two(mins ~/ 60)}:${_two(mins % 60)}');
  return b.toString();
}

/// Truncates to whole seconds (detection start/end are recorded to the second).
DateTime truncSeconds(DateTime t) =>
    DateTime.fromMillisecondsSinceEpoch(t.millisecondsSinceEpoch ~/ 1000 * 1000, isUtc: t.isUtc);

DateTime? parseTime(String? s) => s == null || s.isEmpty ? null : DateTime.tryParse(s)?.toLocal();

String displayTime(DateTime? t) {
  if (t == null) return '';
  final l = t.toLocal();
  return '${l.year}-${_two(l.month)}-${_two(l.day)} ${_two(l.hour)}:${_two(l.minute)}:${_two(l.second)}';
}

String displayDate(String? s) {
  final t = parseTime(s);
  if (t == null) return s ?? '';
  return '${t.year}-${_two(t.month)}-${_two(t.day)}';
}
