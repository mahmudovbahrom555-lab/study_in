import 'entities/schedule_slot.dart';

/// Начало ближайшего урока по расписанию: идущий сейчас урок тоже считается.
/// Время расписания — ташкентское, [now] — время телефона (как и у
/// «Опаздываю / Не приду»). null — расписания нет.
DateTime? nextLesson(List<ScheduleSlot> slots, DateTime now) {
  DateTime? best;
  for (final s in slots) {
    final parts = s.startTime.split(':');
    final h = int.tryParse(parts.first);
    final m = parts.length > 1 ? int.tryParse(parts[1]) : 0;
    if (h == null || m == null) continue;
    for (var d = 0; d < 8; d++) {
      final day = DateTime(now.year, now.month, now.day + d);
      if (day.weekday != s.weekday) continue;
      final start = DateTime(day.year, day.month, day.day, h, m);
      final end = start.add(Duration(minutes: s.durationMin));
      if (end.isAfter(now)) {
        if (best == null || start.isBefore(best)) best = start;
        break;
      }
    }
  }
  return best;
}
