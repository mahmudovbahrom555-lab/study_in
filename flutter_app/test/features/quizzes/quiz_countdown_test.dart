import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/core/localization/l10n.dart';
import 'package:mamu_learn/features/quizzes/presentation/widgets/quiz_countdown.dart';

void main() {
  testWidgets('counts down from the server time, sends once at zero', (
    tester,
  ) async {
    var timeUp = 0;
    var passed = Duration.zero;
    await tester.pumpWidget(
      MaterialApp(
        locale: const Locale('ru'),
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        home: Scaffold(
          appBar: AppBar(
            actions: [
              QuizCountdown(
                seconds: 61,
                onTimeUp: () => timeUp++,
                elapsed: () => passed,
              ),
            ],
          ),
        ),
      ),
    );
    expect(find.text('1:01'), findsOneWidget);

    passed = const Duration(seconds: 2);
    await tester.pump(const Duration(seconds: 1));
    expect(find.text('0:59'), findsOneWidget, reason: 'последняя минута');

    passed = const Duration(seconds: 64); // свернули приложение и вернулись
    await tester.pump(const Duration(seconds: 1));
    await tester.pump(const Duration(seconds: 3));
    expect(find.text('0:00'), findsOneWidget);
    expect(timeUp, 1, reason: 'сдать один раз, не каждую секунду');
  });
}
