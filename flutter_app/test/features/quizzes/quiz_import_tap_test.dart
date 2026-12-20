import 'dart:io';

import 'package:dio/dio.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:hive_flutter/hive_flutter.dart';
import 'package:mamu_learn/core/localization/l10n.dart';
import 'package:mamu_learn/core/remote_config/remote_config_provider.dart';
import 'package:mamu_learn/features/quizzes/domain/entities/quiz.dart';
import 'package:mamu_learn/features/quizzes/domain/repositories/quizzes_repository.dart';
import 'package:mamu_learn/features/quizzes/presentation/providers/quizzes_provider.dart';
import 'package:mamu_learn/features/quizzes/presentation/widgets/quiz_import_sheet.dart';

/// Сервер «разбирает» текст: ключ «Ответы: 12-b» отмечает вариант b у
/// вопроса 12, без ключа — «не отмечен правильный ответ».
class _FakeRepo implements QuizzesRepository {
  final texts = <String>[];

  @override
  Future<QuizImport> importText(
    String quizId,
    String text, {
    bool dryRun = false,
  }) async {
    texts.add(text);
    final marked = text.contains('Ответы: 12-b');
    return QuizImport(
      added: 0,
      questions: [
        ParsedQuestion(
          number: 12,
          body: 'She ___ to school.',
          options: [
            (body: 'go', isCorrect: false, blank: null, match: null),
            (body: 'goes', isCorrect: marked, blank: null, match: null),
          ],
          problems: marked ? const [] : const ['no_correct'],
        ),
      ],
    );
  }

  @override
  dynamic noSuchMethod(Invocation i) => super.noSuchMethod(i);
}

void main() {
  late Box<dynamic> box;
  setUpAll(() async {
    Hive.init(Directory.systemTemp.createTempSync('import_tap').path);
    box = await Hive.openBox<dynamic>('settings');
  });

  testWidgets('a pasted test without answers: tap the option to mark it', (
    tester,
  ) async {
    final repo = _FakeRepo();
    await tester.pumpWidget(
      ProviderScope(
        overrides: [
          quizzesRepositoryProvider.overrideWith((ref, _) => repo),
          remoteConfigProvider.overrideWith(
            (ref) => RemoteConfigController(Dio(), box),
          ),
        ],
        child: const MaterialApp(
          locale: Locale('ru'),
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: Scaffold(
            body: QuizImportSheet(groupId: 'g', quizId: 'q'),
          ),
        ),
      ),
    );
    await tester.enterText(
      find.byType(TextField),
      '12. She ___ to school.\na) go\nb) goes',
    );
    await tester.pump();
    await tester.ensureVisible(find.text('Проверить'));
    await tester.tap(find.text('Проверить'));
    await tester.pumpAndSettle();
    expect(find.text('⚠ Не отмечен правильный ответ'), findsOneWidget);
    expect(
      find.text('Нажмите на вариант, чтобы отметить правильный ответ.'),
      findsOneWidget,
    );

    await tester.ensureVisible(find.text('goes'));
    await tester.tap(find.text('goes'));
    await tester.pumpAndSettle();
    expect(
      repo.texts.last,
      '12. She ___ to school.\na) go\nb) goes\nОтветы: 12-b',
      reason: 'the key line is added to the text, which is what gets saved',
    );
    expect(find.text('⚠ Не отмечен правильный ответ'), findsNothing);

    // Передумали: строка ключа заменяется, а не копится.
    await tester.ensureVisible(find.text('go'));
    await tester.tap(find.text('go'));
    await tester.pumpAndSettle();
    expect(repo.texts.last.endsWith('\nОтветы: 12-a'), isTrue);
    expect('Ответы'.allMatches(repo.texts.last).length, 1);
  });
}
