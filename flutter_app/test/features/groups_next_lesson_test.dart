import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/features/groups/domain/entities/schedule_slot.dart';
import 'package:mamu_learn/features/groups/domain/next_lesson.dart';

ScheduleSlot slot(int wd, String t, [int min = 60]) =>
    ScheduleSlot(weekday: wd, startTime: t, durationMin: min);

void main() {
  // Четверг, 10.12.2026.
  final thu = DateTime(2026, 12, 10, 9, 0);
  final slots = [slot(1, '17:00'), slot(3, '17:00'), slot(4, '17:00')];

  test('lesson later today', () {
    expect(nextLesson(slots, thu), DateTime(2026, 12, 10, 17, 0));
  });

  test('lesson in progress still counts as next', () {
    expect(nextLesson(slots, DateTime(2026, 12, 10, 17, 30)), DateTime(2026, 12, 10, 17, 0));
  });

  test('after today\'s lesson -> next Monday', () {
    expect(nextLesson(slots, DateTime(2026, 12, 10, 18, 1)), DateTime(2026, 12, 14, 17, 0));
  });

  test('only slot is today but already over -> same weekday next week', () {
    expect(nextLesson([slot(4, '08:00')], thu), DateTime(2026, 12, 17, 8, 0));
  });

  test('no schedule or broken time', () {
    expect(nextLesson(const [], thu), isNull);
    expect(nextLesson([slot(4, 'xx')], thu), isNull);
  });
}
