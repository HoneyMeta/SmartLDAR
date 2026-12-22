import 'package:flutter_test/flutter_test.dart';
import 'package:smartldar/ui/repairs/repairs_tab.dart';

void main() {
  final now = DateTime.utc(2026, 12, 22, 12);
  final past = DateTime.utc(2026, 11, 26);
  final future = DateTime.utc(2027, 1, 10);

  test('open and attempted repairs past the deadline are overdue', () {
    expect(repairOverdue('open', past, now), isTrue);
    expect(repairOverdue('attempted', past, now), isTrue);
  });

  test('an approved delay or a repair waiting for its re-test is not overdue', () {
    expect(repairOverdue('delayed', past, now), isFalse);
    expect(repairOverdue('repaired', past, now), isFalse);
    expect(repairOverdue('closed', past, now), isFalse);
  });

  test('no deadline or a future deadline is not overdue', () {
    expect(repairOverdue('open', null, now), isFalse);
    expect(repairOverdue('open', future, now), isFalse);
  });
}
