import 'package:intl/intl.dart';

import '../localization/l10n.dart';

/// Срок по-человечески: «сегодня, 23:59», «завтра, 18:00», «пт, 12.12, 23:59»;
/// год — только если не текущий. [due] — в местном времени.
String formatDue(
  AppLocalizations l10n,
  String locale,
  DateTime due, {
  DateTime? now,
}) {
  final n = now ?? DateTime.now();
  final time = DateFormat('HH:mm').format(due);
  final today = DateTime(n.year, n.month, n.day);
  final day = DateTime(due.year, due.month, due.day);
  final days = day.difference(today).inDays;
  if (days == 0) return l10n.dueToday(time);
  if (days == 1) return l10n.dueTomorrow(time);
  final pattern = due.year == n.year ? 'dd.MM' : 'dd.MM.yyyy';
  final date = DateFormat(pattern).format(due);
  return '${DateFormat.E(locale).format(due)}, $date, $time';
}
