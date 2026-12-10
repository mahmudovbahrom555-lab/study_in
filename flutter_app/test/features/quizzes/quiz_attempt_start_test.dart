import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/core/localization/l10n.dart';
import 'package:mamu_learn/features/quizzes/domain/entities/quiz.dart';
import 'package:mamu_learn/features/quizzes/domain/repositories/quizzes_repository.dart';
import 'package:mamu_learn/features/quizzes/presentation/pages/quiz_attempt_page.dart';
import 'package:mamu_learn/features/quizzes/presentation/providers/quizzes_provider.dart';

final _quiz = Quiz(
  id: 'q1',
  groupId: 'g1',
  teacherId: 't1',
  title: 'Present Simple',
  isPublished: true,
  maxAttempts: 2,
  createdAt: DateTime(2026, 12, 10),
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

/// Сервер отвечает на «начать» не сразу — как в жизни.
class _Repo extends Fake implements QuizzesRepository {
  _Repo({this.fail = false});

  final bool fail;
  int started = 0;

  @override
  Future<Quiz> getQuiz(String quizId) async => _quiz;

  @override
  Future<QuizAttempt> startAttempt(String quizId) async {
    started++;
    await Future<void>.delayed(const Duration(milliseconds: 300));
    if (fail) throw Exception('attempts exhausted');
    return QuizAttempt(
      id: 'a1',
      quizId: quizId,
      studentId: 's1',
      maxScore: 1,
      startedAt: DateTime(2026, 12, 10),
    );
  }
}

Widget _app(_Repo repo) => ProviderScope(
  overrides: [quizzesRepositoryProvider('g1').overrideWithValue(repo)],
  child: MaterialApp(
    locale: const Locale('ru'),
    localizationsDelegates: AppLocalizations.localizationsDelegates,
    supportedLocales: AppLocalizations.supportedLocales,
    home: const QuizAttemptPage(groupId: 'g1', quizId: 'q1'),
  ),
);

void main() {
  testWidgets('Start opens the questions even when the server is slow', (
    tester,
  ) async {
    final repo = _Repo();
    await tester.pumpWidget(_app(repo));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Начать'));
    await tester.tap(find.text('Начать'), warnIfMissed: false); // двойное
    await tester.pump(const Duration(milliseconds: 400));
    await tester.pumpAndSettle();

    expect(find.textContaining('She ___ to school.'), findsOneWidget);
    expect(repo.started, 1, reason: 'второе нажатие не тратит попытку');
  });

  testWidgets('failed start stays on the start screen with a message', (
    tester,
  ) async {
    await tester.pumpWidget(_app(_Repo(fail: true)));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Начать'));
    await tester.pump(const Duration(milliseconds: 400));
    await tester.pump();

    expect(find.text('Начать'), findsOneWidget);
    expect(find.byType(SnackBar), findsOneWidget);
  });
}
