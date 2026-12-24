import 'package:dio/dio.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/core/localization/l10n.dart';
import 'package:mamu_learn/features/dictionary/data/dictionary_api.dart';
import 'package:mamu_learn/features/dictionary/domain/word.dart';
import 'package:mamu_learn/features/dictionary/presentation/dictionary_providers.dart';
import 'package:mamu_learn/features/dictionary/presentation/pages/pairs_page.dart';

class _FakeApi extends DictionaryApi {
  _FakeApi() : super(Dio());

  Map<String, bool>? sent;

  @override
  Future<PairsRound> round() async => PairsRound.fromJson({
    'words': [
      {'id': 'w1', 'word': 'achieve', 'translation': 'достигать'},
      {'id': 'w2', 'word': 'apple', 'translation': 'яблоко'},
    ],
    'choices': ['яблоко', 'получать', 'достигать', 'груша'],
  });

  @override
  Future<List<DictWord>> answers(Map<String, bool> correct) async {
    sent = correct;
    return [
      for (final e in correct.entries)
        DictWord(
          id: e.key,
          word: e.key,
          translation: '',
          percent: e.value ? 33 : 0,
          learned: false,
        ),
    ];
  }
}

void main() {
  testWidgets('a wrong pair marks the word, a right one counts; result sent', (
    tester,
  ) async {
    final api = _FakeApi();
    await tester.pumpWidget(
      ProviderScope(
        overrides: [dictionaryApiProvider.overrideWithValue(api)],
        child: const MaterialApp(
          locale: Locale('ru'),
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: PairsPage(),
        ),
      ),
    );
    await tester.pumpAndSettle();

    // achieve → «получать»: ошибка; потом верно, начиная с перевода.
    await tester.tap(find.text('achieve'));
    await tester.tap(find.text('получать'));
    await tester.pump(const Duration(milliseconds: 500));
    await tester.tap(find.text('достигать'));
    await tester.tap(find.text('achieve'));
    await tester.pump();
    // apple → «яблоко» с первого раза.
    await tester.tap(find.text('apple'));
    await tester.tap(find.text('яблоко'));
    await tester.pumpAndSettle();

    expect(api.sent, {'w1': false, 'w2': true});
    expect(find.text('С первого раза: 1 из 2'), findsOneWidget);
  });
}
