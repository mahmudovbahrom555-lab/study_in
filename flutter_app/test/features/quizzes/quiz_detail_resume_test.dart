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
import 'package:mamu_learn/features/quizzes/presentation/pages/quiz_detail_page.dart';
import 'package:mamu_learn/features/quizzes/presentation/providers/quizzes_provider.dart';

final _quiz = Quiz(
  id: 'q1',
  groupId: 'g1',
  teacherId: 't1',
  title: 'Present Simple',
  isPublished: true,
  maxAttempts: 1,
  timeLimit: 10,
  createdAt: DateTime(2026, 12, 24),
  // Начал и закрыл приложение — попытка не сдана, она единственная.
  myAttempts: [
    QuizAttempt(
      id: 'a1',
      quizId: 'q1',
      studentId: 's1',
      maxScore: 1,
      startedAt: DateTime(2026, 12, 25, 10),
    ),
  ],
  questions: const [
    Question(
      id: 'qs1',
      quizId: 'q1',
      body: 'She ___ to school.',
      position: 0,
      points: 1,
      options: [Option(id: 'o1', questionId: 'qs1', body: 'goes', position: 0)],
    ),
  ],
);

class _Repo extends Fake implements QuizzesRepository {
  @override
  Future<Quiz> getQuiz(String quizId) async => _quiz;
}

void main() {
  late Box<dynamic> box;
  setUpAll(() async {
    Hive.init(Directory.systemTemp.createTempSync('quiz_resume').path);
    box = await Hive.openBox<dynamic>('settings');
  });

  testWidgets('an unfinished attempt can be continued, not «no attempts»', (
    tester,
  ) async {
    await tester.pumpWidget(
      ProviderScope(
        overrides: [
          quizzesRepositoryProvider('g1').overrideWithValue(_Repo()),
          remoteConfigProvider.overrideWith(
            (ref) => RemoteConfigController(Dio(), box),
          ),
        ],
        child: const MaterialApp(
          locale: Locale('ru'),
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: QuizDetailPage(groupId: 'g1', quizId: 'q1'),
        ),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('Продолжить тест'), findsOneWidget);
    expect(find.textContaining('Попытки закончились'), findsNothing);
  });
}
