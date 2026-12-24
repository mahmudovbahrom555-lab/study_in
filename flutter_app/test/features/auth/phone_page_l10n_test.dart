import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:hive_flutter/hive_flutter.dart';
import 'package:mamu_learn/core/localization/l10n.dart';
import 'package:mamu_learn/core/localization/locale_provider.dart';
import 'package:mamu_learn/core/localization/locale_resolver.dart';
import 'package:mamu_learn/features/auth/data/birth_year.dart';
import 'package:mamu_learn/features/auth/presentation/pages/phone_page.dart';

class _MemoryLanguageStore implements LanguageStore {
  _MemoryLanguageStore(this.value);

  String? value;

  @override
  String? read() => value;

  @override
  Future<void> write(String languageCode) async => value = languageCode;
}

class _MemoryBirthYearStore implements BirthYearStore {
  _MemoryBirthYearStore(this.value);

  int? value;

  @override
  int? read() => value;

  @override
  Future<void> write(int year) async => value = year;

  @override
  Future<void> clear() async => value = null;
}

/// Мини-приложение: язык MaterialApp берётся из localeProvider, как в App.
class _TestApp extends ConsumerWidget {
  const _TestApp();

  @override
  Widget build(BuildContext context, WidgetRef ref) => MaterialApp(
    locale: ref.watch(localeProvider),
    localizationsDelegates: AppLocalizations.localizationsDelegates,
    supportedLocales: appLocales,
    home: const PhonePage(),
  );
}

Future<_MemoryLanguageStore> _pump(
  WidgetTester tester,
  String saved, {
  int? birthYear = 1990,
}) async {
  final store = _MemoryLanguageStore(saved);
  await tester.pumpWidget(
    ProviderScope(
      overrides: [
        localeProvider.overrideWith((ref) => LocaleController(store)),
        birthYearProvider.overrideWith(
          (ref) => BirthYearController(_MemoryBirthYearStore(birthYear)),
        ),
      ],
      child: const _TestApp(),
    ),
  );
  await tester.pumpAndSettle();
  return store;
}

void main() {
  // Меню языков читает флаги приложения (lang_uz) — их хранилище нужно открыть.
  setUpAll(() async {
    Hive.init(Directory.systemTemp.createTempSync('mamu_l10n').path);
    await Hive.openBox<dynamic>(settingsBoxName);
  });

  testWidgets('экран входа на русском', (tester) async {
    await _pump(tester, 'ru');
    expect(find.text('Вход'), findsOneWidget);
    expect(find.text('Получить код'), findsOneWidget);
  });

  testWidgets('экран входа на английском', (tester) async {
    await _pump(tester, 'en');
    expect(find.text('Sign in'), findsOneWidget);
    expect(find.text('Get code'), findsOneWidget);
  });

  testWidgets('экран входа на узбекском', (tester) async {
    await _pump(tester, 'uz');
    expect(find.text('Kirish'), findsOneWidget);
    expect(find.text('Kodni olish'), findsOneWidget);
    // Выбранный узбекский виден в меню и без флага.
    expect(find.text('O‘zbekcha'), findsOneWidget);
  });

  testWidgets('неполный номер: под полем — сколько цифр осталось', (
    tester,
  ) async {
    await _pump(tester, 'ru');
    await tester.enterText(find.byType(TextFormField), '90123');
    await tester.pump();
    expect(find.text('Ещё 4 цифры'), findsOneWidget);

    await tester.enterText(find.byType(TextFormField), '901234567');
    await tester.pump();
    expect(find.textContaining('Ещё'), findsNothing, reason: 'номер полный');
  });

  testWidgets('переключатель меняет язык и сохраняет выбор', (tester) async {
    final store = await _pump(tester, 'ru');

    await tester.tap(find.text('Русский')); // открыть меню языков
    await tester.pumpAndSettle();
    expect(find.text('English'), findsWidgets);
    // Узбекский — только с флагом lang_uz, пока перевод вычитывают.
    expect(find.text('O‘zbekcha'), findsNothing);
    await tester.tap(find.text('English'));
    await tester.pumpAndSettle();

    expect(find.text('Sign in'), findsOneWidget);
    expect(store.value, 'en');
  });

  testWidgets('сначала спрашивает год рождения, потом вход', (tester) async {
    await _pump(tester, 'ru', birthYear: null);
    expect(find.text('Год рождения'), findsOneWidget);
    expect(find.text('Получить код'), findsNothing);

    // Десятилетие, затем год — два касания.
    final year = DateTime.now().year - 3;
    await tester.tap(find.text('${year - year % 10}-е'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('$year'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Продолжить'));
    await tester.pumpAndSettle();

    expect(find.text('Получить код'), findsOneWidget);
  });

  testWidgets('маленький экран и крупный шрифт — без переполнения', (
    tester,
  ) async {
    // Как телефон с открытой клавиатурой: по высоте остаётся мало места.
    tester.view.physicalSize = const Size(360, 420);
    tester.view.devicePixelRatio = 1;
    tester.platformDispatcher.textScaleFactorTestValue = 1.5;
    addTearDown(tester.view.reset);
    addTearDown(tester.platformDispatcher.clearTextScaleFactorTestValue);

    await _pump(tester, 'ru');

    // Переполнение («BOTTOM OVERFLOWED») Flutter сообщает как исключение.
    expect(tester.takeException(), isNull);
    expect(find.text('Получить код'), findsOneWidget);
  });

  testWidgets('«другой год рождения» — снова экран выбора года', (
    tester,
  ) async {
    await _pump(tester, 'ru', birthYear: DateTime.now().year - 9);

    await tester.ensureVisible(find.text('Указать другой год рождения'));
    await tester.tap(find.text('Указать другой год рождения'));
    await tester.pumpAndSettle();
    expect(find.text('Год рождения'), findsOneWidget);
  });

  testWidgets('год: десятилетие показывает свои годы, «Раньше» — до 100 лет', (
    tester,
  ) async {
    await _pump(tester, 'ru', birthYear: null);
    await tester.tap(find.text('1990-е'));
    await tester.pumpAndSettle();
    expect(find.text('1990'), findsOneWidget);
    expect(find.text('1999'), findsOneWidget);
    expect(find.text('2000'), findsNothing);
    await tester.tap(find.text('Раньше'));
    await tester.pumpAndSettle();
    expect(find.text('1959'), findsOneWidget);
    expect(find.text('1990'), findsNothing);
  });

  test('младше 13 — по году рождения, с запасом в год', () {
    final now = DateTime(2026, 11, 24);
    expect(isChildBirthYear(2014, now: now), isTrue);
    expect(isChildBirthYear(2013, now: now), isTrue);
    expect(isChildBirthYear(2012, now: now), isFalse);
  });
}
