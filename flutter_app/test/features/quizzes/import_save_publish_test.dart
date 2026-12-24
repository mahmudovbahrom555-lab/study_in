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

class _Repo implements QuizzesRepository {
  final calls = <String>[];

  @override
  Future<QuizImport> importText(
    String quizId,
    String text, {
    bool dryRun = false,
  }) async {
    calls.add(dryRun ? 'check' : 'save');
    return QuizImport(
      added: dryRun ? 0 : 1,
      questions: const [
        ParsedQuestion(
          number: 1,
          body: '2 + 2 = ?',
          options: [
            (body: '3', isCorrect: false, blank: null, match: null),
            (body: '4', isCorrect: true, blank: null, match: null),
          ],
          problems: [],
        ),
      ],
    );
  }

  @override
  Future<Quiz> publishQuiz(String quizId) async {
    calls.add('publish');
    return Quiz(
      id: quizId,
      groupId: 'g',
      teacherId: 't',
      title: 'T',
      isPublished: true,
      maxAttempts: 1,
      createdAt: DateTime(2026),
    );
  }

  @override
  Future<List<Quiz>> listGroupQuizzes(String groupId) async => const [];

  @override
  dynamic noSuchMethod(Invocation i) => super.noSuchMethod(i);
}

void main() {
  late Box<dynamic> box;
  setUpAll(() async {
    Hive.init(Directory.systemTemp.createTempSync('save_publish').path);
    box = await Hive.openBox<dynamic>('settings');
  });

  Future<_Repo> open(WidgetTester tester) async {
    // Высокий экран, как у телефона: окно вставки помещается целиком.
    tester.view.physicalSize = const Size(400, 1600);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final repo = _Repo();
    await tester.pumpWidget(
      ProviderScope(
        overrides: [
          quizzesRepositoryProvider.overrideWith((ref, _) => repo),
          remoteConfigProvider.overrideWith(
            (ref) => RemoteConfigController(Dio(), box),
          ),
        ],
        child: MaterialApp(
          locale: const Locale('ru'),
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: Scaffold(
            body: Builder(
              builder: (context) => TextButton(
                onPressed: () => showModalBottomSheet<void>(
                  context: context,
                  isScrollControlled: true,
                  builder: (_) =>
                      const QuizImportSheet(groupId: 'g', quizId: 'q'),
                ),
                child: const Text('open'),
              ),
            ),
          ),
        ),
      ),
    );
    await tester.tap(find.text('open'));
    await tester.pumpAndSettle();
    await tester.enterText(find.byType(TextField), '1. 2 + 2 = ?\na) 3\nb) *4');
    await tester.pump();
    await tester.ensureVisible(find.text('Проверить'));
    await tester.tap(find.text('Проверить'));
    await tester.pumpAndSettle();
    return repo;
  }

  testWidgets('«Сохранить и опубликовать» — одно нажатие вместо двух', (
    tester,
  ) async {
    final repo = await open(tester);
    await tester.ensureVisible(find.text('Сохранить и опубликовать'));
    await tester.tap(find.text('Сохранить и опубликовать'));
    await tester.pumpAndSettle();
    expect(repo.calls, ['check', 'save', 'publish']);
    expect(
      find.text('Добавлен 1 вопрос. Тест опубликован — ученики его видят.'),
      findsOneWidget,
    );
  });

  testWidgets('«Сохранить» — без публикации, как раньше', (tester) async {
    final repo = await open(tester);
    await tester.ensureVisible(find.text('Сохранить'));
    await tester.tap(find.text('Сохранить'));
    await tester.pumpAndSettle();
    expect(repo.calls, ['check', 'save']);
  });
}
