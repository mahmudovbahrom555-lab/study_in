import 'dart:io';

import 'package:dio/dio.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:hive_flutter/hive_flutter.dart';
import 'package:mamu_learn/core/localization/l10n.dart';
import 'package:mamu_learn/core/remote_config/remote_config_provider.dart';
import 'package:mamu_learn/core/router/routes.dart';
import 'package:mamu_learn/features/quizzes/domain/entities/quiz.dart';
import 'package:mamu_learn/features/quizzes/domain/repositories/quizzes_repository.dart';
import 'package:mamu_learn/features/quizzes/presentation/providers/quizzes_provider.dart';
import 'package:mamu_learn/features/quizzes/presentation/widgets/create_quiz_sheet.dart';
import 'package:mamu_learn/features/quizzes/presentation/widgets/quiz_import_sheet.dart';

class _FakeRepo implements QuizzesRepository {
  @override
  Future<AiQuota> aiQuota() async =>
      const AiQuota(enabled: true, used: 0, limit: 0);

  @override
  dynamic noSuchMethod(Invocation i) => super.noSuchMethod(i);
}

Widget _app(Widget home) => MaterialApp(
  locale: const Locale('ru'),
  localizationsDelegates: AppLocalizations.localizationsDelegates,
  supportedLocales: AppLocalizations.supportedLocales,
  home: Scaffold(body: home),
);

void main() {
  late Box<dynamic> box;
  setUpAll(() async {
    Hive.init(Directory.systemTemp.createTempSync('create_ai').path);
    box = await Hive.openBox<dynamic>('settings');
  });

  Widget sheet({required bool ai, void Function(String, bool)? done}) => _app(
    CreateQuizSheet(
      aiEnabled: ai,
      onSubmit:
          ({
            required String title,
            String? description,
            int maxAttempts = 1,
            int? timeLimit,
            bool instantFeedback = false,
            bool shuffle = false,
            bool withAi = false,
          }) => done?.call(title, withAi),
    ),
  );

  testWidgets('ИИ выключен — в «Новом тесте» только «Создать»', (tester) async {
    await tester.pumpWidget(sheet(ai: false));
    expect(find.text('Создать'), findsOneWidget);
    expect(find.text('Создать с ИИ'), findsNothing);
  });

  testWidgets('«Создать с ИИ» создаёт тест и просит открыть ИИ', (
    tester,
  ) async {
    (String, bool)? got;
    await tester.pumpWidget(sheet(ai: true, done: (t, ai) => got = (t, ai)));
    await tester.enterText(find.byType(TextFormField).first, 'Present Simple');
    await tester.tap(find.text('Создать с ИИ'));
    await tester.pump();
    expect(got, ('Present Simple', true));
  });

  testWidgets('без названия «Создать с ИИ» не создаёт тест', (tester) async {
    var called = false;
    await tester.pumpWidget(sheet(ai: true, done: (_, _) => called = true));
    await tester.tap(find.text('Создать с ИИ'));
    await tester.pump();
    expect(called, isFalse);
  });

  test('ссылка на тест с ИИ', () {
    expect(Routes.quiz('g', 'q', ai: true), '/groups/g/quizzes/q?ai=1');
    expect(Routes.quiz('g', 'q'), '/groups/g/quizzes/q');
  });

  testWidgets('вставка с темой сразу открывает ИИ, тема уже в поле', (
    tester,
  ) async {
    await tester.pumpWidget(
      ProviderScope(
        overrides: [
          quizzesRepositoryProvider.overrideWith((ref, _) => _FakeRepo()),
          remoteConfigProvider.overrideWith(
            (ref) => RemoteConfigController(Dio(), box),
          ),
        ],
        child: _app(
          const QuizImportSheet(
            groupId: 'g',
            quizId: 'q',
            aiTopic: 'Present Simple',
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.byType(AlertDialog), findsOneWidget);
    final field = tester.widget<TextField>(
      find.descendant(
        of: find.byType(AlertDialog),
        matching: find.byType(TextField),
      ),
    );
    expect(field.controller!.text, 'Present Simple');
  });
}
