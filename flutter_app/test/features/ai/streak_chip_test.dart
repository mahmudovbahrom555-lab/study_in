import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/core/localization/l10n.dart';
import 'package:mamu_learn/features/ai/domain/entities/class_insights.dart';
import 'package:mamu_learn/features/ai/presentation/providers/ai_insights_provider.dart';
import 'package:mamu_learn/features/ai/presentation/widgets/gamification_card.dart';

Widget _wrap(Gamification g) => ProviderScope(
  overrides: [gamificationProvider.overrideWith((ref) async => g)],
  child: MaterialApp(
    locale: const Locale('ru'),
    localizationsDelegates: AppLocalizations.localizationsDelegates,
    supportedLocales: AppLocalizations.supportedLocales,
    home: Scaffold(appBar: AppBar(actions: const [StreakChip()])),
  ),
);

Gamification _g({required int today, required int streak}) => Gamification(
  xpTotal: 120,
  xpToday: today,
  streakDays: streak,
  longestStreak: 5,
  dailyGoalXp: 50,
);

void main() {
  testWidgets('серия в панели, по нажатию — очки за сегодня', (tester) async {
    await tester.pumpWidget(_wrap(_g(today: 30, streak: 3)));
    await tester.pumpAndSettle();
    expect(find.text('3'), findsOneWidget);

    await tester.tap(find.text('3'));
    await tester.pumpAndSettle();
    expect(find.text('120 XP'), findsOneWidget);
    expect(find.text('Сегодня: 30 XP'), findsOneWidget);
  });

  testWidgets('без занятий сегодня — подсказка, как продлить серию', (
    tester,
  ) async {
    await tester.pumpWidget(_wrap(_g(today: 0, streak: 2)));
    await tester.pumpAndSettle();
    await tester.tap(find.text('2'));
    await tester.pumpAndSettle();
    expect(find.textContaining('день засчитается в серию'), findsOneWidget);
  });
}
