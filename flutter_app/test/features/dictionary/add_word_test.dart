import 'package:dio/dio.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/core/localization/l10n.dart';
import 'package:mamu_learn/features/dictionary/data/dictionary_api.dart';
import 'package:mamu_learn/features/dictionary/domain/word.dart';
import 'package:mamu_learn/features/dictionary/presentation/dictionary_providers.dart';
import 'package:mamu_learn/features/dictionary/presentation/pages/dictionary_page.dart';

class _FakeApi extends DictionaryApi {
  _FakeApi({this.found = true}) : super(Dio());

  final bool found;

  final saved = <String>[];

  @override
  Future<List<DictWord>> list() async => const [];

  @override
  Future<WordLookup> lookup(String word, String lang) async => found
      ? const WordLookup(
          translations: ['достигать', 'добиваться'],
          decoys: ['получать'],
        )
      : const WordLookup(translations: [], decoys: []);

  @override
  Future<DictWord> add(
    String word,
    String translation,
    List<String> decoys,
  ) async {
    saved.add('$word=$translation|${decoys.join(',')}');
    return DictWord(
      id: '1',
      word: word,
      translation: translation,
      percent: 0,
      learned: false,
    );
  }
}

Future<_FakeApi> _open(WidgetTester tester, {bool found = true}) async {
  final api = _FakeApi(found: found);
  await tester.pumpWidget(
    ProviderScope(
      overrides: [dictionaryApiProvider.overrideWithValue(api)],
      child: const MaterialApp(
        locale: Locale('ru'),
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        home: DictionaryPage(),
      ),
    ),
  );
  await tester.pumpAndSettle();
  await tester.enterText(find.byType(TextField).first, 'achieve');
  await tester.tap(find.byTooltip('Добавить'));
  await tester.pumpAndSettle();
  return api;
}

Future<void> _write(WidgetTester tester, String text) async {
  await tester.enterText(
    find.widgetWithText(TextField, 'Напишите перевод сами'),
    text,
  );
  await tester.tap(find.byTooltip('Сохранить'));
  await tester.pumpAndSettle();
}

void main() {
  testWidgets('the right translation is saved at once, other meanings shown', (
    tester,
  ) async {
    final api = await _open(tester);
    await _write(tester, 'Достигать');
    expect(api.saved, ['achieve=Достигать|получать']);
    expect(find.text('Верно! Ещё значения: добиваться'), findsOneWidget);
    // Фокус не вернулся в поле слова — клавиатура не выскакивает сама
    // (без _dropFocus тест падает, проверено).
    expect(tester.testTextInput.isVisible, isFalse);
  });

  testWidgets('a typo offers the right word; keep mine still possible', (
    tester,
  ) async {
    final api = await _open(tester);
    await _write(tester, 'достегать');
    expect(api.saved, isEmpty);
    expect(find.text('Возможно, вы имели в виду:'), findsOneWidget);
    await tester.tap(find.text('Оставить моё: «достегать»'));
    await tester.pumpAndSettle();
    expect(api.saved, ['achieve=достегать|получать']);
  });

  testWidgets('another meaning: usual translations, tap one to save', (
    tester,
  ) async {
    final api = await _open(tester);
    await _write(tester, 'получить');
    expect(find.text('Обычно переводят:'), findsOneWidget);
    await tester.tap(find.text('добиваться'));
    await tester.pumpAndSettle();
    expect(api.saved, ['achieve=добиваться|получать']);
  });

  // «Подсказать», а подсказать нечего — раньше ничего не происходило.
  testWidgets('a hint with nothing found says so', (tester) async {
    await _open(tester, found: false);
    await tester.tap(find.text('Не знаю — подсказать'));
    await tester.pumpAndSettle();
    expect(find.text('Перевод не нашёлся — напишите его сами'), findsOneWidget);
  });
}
