import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/core/widgets/brand_mark.dart';
import 'package:mamu_learn/generated/l10n/app_localizations.dart';

Widget _wrap({bool reduceMotion = false}) => MaterialApp(
  localizationsDelegates: AppLocalizations.localizationsDelegates,
  supportedLocales: AppLocalizations.supportedLocales,
  home: MediaQuery(
    data: MediaQueryData(disableAnimations: reduceMotion),
    child: const Center(child: LaunchLogo()),
  ),
);

void main() {
  testWidgets('быстрый запуск — значок стоит на месте, без кадров', (
    tester,
  ) async {
    await tester.pumpWidget(_wrap());
    await tester.pump(const Duration(milliseconds: 600));
    expect(tester.binding.hasScheduledFrame, isFalse);
  });

  testWidgets('ждать дольше 0,7 с — листья качаются', (tester) async {
    await tester.pumpWidget(_wrap());
    await tester.pump(const Duration(milliseconds: 800));
    expect(tester.binding.hasScheduledFrame, isTrue);
  });

  testWidgets('анимация выключена в системе — значок неподвижен', (
    tester,
  ) async {
    await tester.pumpWidget(_wrap(reduceMotion: true));
    await tester.pump(const Duration(seconds: 2));
    expect(tester.binding.hasScheduledFrame, isFalse);
  });

  testWidgets('для TalkBack — название приложения', (tester) async {
    await tester.pumpWidget(_wrap());
    expect(find.bySemanticsLabel('MaMu Learn'), findsOneWidget);
  });
}
