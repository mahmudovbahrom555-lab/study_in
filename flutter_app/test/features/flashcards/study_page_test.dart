import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/core/localization/l10n.dart';
import 'package:mamu_learn/features/flashcards/data/flashcards_api.dart';
import 'package:mamu_learn/features/flashcards/domain/deck.dart';
import 'package:mamu_learn/features/flashcards/presentation/flashcards_providers.dart';
import 'package:mamu_learn/features/flashcards/presentation/pages/study_page.dart';

class _Api extends Fake implements FlashcardsApi {
  final graded = <String>[];

  @override
  Future<List<FlashCard>> study(String groupId, String deckId) async => const [
    FlashCard(id: 'a', front: 'apple', back: 'olma'),
    FlashCard(id: 'b', front: 'book', back: 'kitob'),
  ];

  @override
  Future<void> review(
    String groupId,
    String deckId,
    String cardId,
    CardGrade grade,
  ) async => graded.add('$cardId:${grade.name}');
}

void main() {
  testWidgets('forgot puts the word back at the end; done after all', (
    tester,
  ) async {
    final api = _Api();
    await tester.pumpWidget(
      ProviderScope(
        overrides: [flashcardsApiProvider.overrideWithValue(api)],
        child: const MaterialApp(
          locale: Locale('ru'),
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: StudyPage(
            groupId: 'g',
            deck: Deck(id: 'd', title: 'Food', cards: 2),
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();

    final first = find.text('apple').evaluate().isNotEmpty ? 'a' : 'b';
    final second = first == 'a' ? 'b' : 'a';
    expect(find.text('olma'), findsNothing, reason: 'answer hidden first');

    Future<void> answer(String grade) async {
      await tester.tap(find.text('Показать ответ'));
      await tester.pump();
      await tester.tap(find.text(grade));
      await tester.pumpAndSettle();
    }

    await answer('Не помню');
    await answer('Помню');
    await answer('Помню'); // тот же забытый — второй раз в этом подходе
    expect(find.text('Готово! Повторено: 3'), findsOneWidget);
    expect(api.graded, ['$first:again', '$second:good', '$first:good']);
  });
}
