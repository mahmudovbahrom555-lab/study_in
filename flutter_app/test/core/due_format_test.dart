import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:mamu_learn/core/utils/due_format.dart';
import 'package:mamu_learn/generated/l10n/app_localizations.dart';

void main() {
  final ru = lookupAppLocalizations(const Locale('ru'));
  final now = DateTime(2026, 12, 10, 9, 0); // четверг

  setUpAll(() => initializeDateFormatting('ru'));

  test('today and tomorrow are words, not dates', () {
    expect(formatDue(ru, 'ru', DateTime(2026, 12, 10, 23, 59), now: now), 'сегодня, 23:59');
    expect(formatDue(ru, 'ru', DateTime(2026, 12, 11, 18, 0), now: now), 'завтра, 18:00');
  });

  test('later this year: weekday and date without year', () {
    expect(formatDue(ru, 'ru', DateTime(2026, 12, 12, 23, 59), now: now), 'сб, 12.12, 23:59');
  });

  test('other year and the past keep the full date', () {
    expect(formatDue(ru, 'ru', DateTime(2027, 1, 5, 10, 0), now: now), 'вт, 05.01.2027, 10:00');
    expect(formatDue(ru, 'ru', DateTime(2026, 12, 4, 22, 10), now: now), 'пт, 04.12, 22:10');
  });
}
