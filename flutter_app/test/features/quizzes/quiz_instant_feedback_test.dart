import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/core/localization/l10n.dart';
import 'package:mamu_learn/features/quizzes/domain/entities/quiz.dart';
import 'package:mamu_learn/features/quizzes/domain/repositories/quizzes_repository.dart';
import 'package:mamu_learn/features/quizzes/presentation/pages/quiz_attempt_page.dart';
import 'package:mamu_learn/features/quizzes/presentation/providers/quizzes_provider.dart';

Question _q(String id, String body) => Question(
  id: id,
  quizId: 'q1',
  body: body,
  position: 0,
  points: 1,
  options: [
    Option(id: '$id-a', questionId: id, body: 'go', position: 0),
    Option(id: '$id-b', questionId: id, body: 'goes', position: 1),
  ],
);

final _quiz = Quiz(
  id: 'q1',
  groupId: 'g1',
  teacherId: 't1',
  title: 'Instant',
  isPublished: true,
  maxAttempts: 1,
  instantFeedback: true,
  createdAt: DateTime(2026, 12, 10),
  questions: [_q('a', 'She ___ home.'), _q('b', 'He ___ to work.')],
);

class _Repo extends Fake implements QuizzesRepository {
  final checked = <String>[];

  @override
  Future<Quiz> getQuiz(String quizId) async => _quiz;

  @override
  Future<QuizAttempt> startAttempt(String quizId) async => QuizAttempt(
    id: 'att',
    quizId: quizId,
    studentId: 's',
    maxScore: 2,
    startedAt: DateTime(2026, 12, 10),
  );

  @override
  Future<QuestionResult> checkAnswer({
    required String quizId,
    required String attemptId,
    required String questionId,
    required String answer,
  }) async {
    checked.add('$questionId=$answer');
    return QuestionResult(
      questionId: questionId,
      questionBody: '',
      points: 1,
      correctBody: 'goes',
      isCorrect: answer.endsWith('-b'),
      answered: true,
      explanation: 'He/she → goes',
    );
  }
}

void main() {
  testWidgets('one question at a time: check, see the answer, next', (
    tester,
  ) async {
    final repo = _Repo();
    await tester.pumpWidget(
      ProviderScope(
        overrides: [quizzesRepositoryProvider('g1').overrideWithValue(repo)],
        child: const MaterialApp(
          locale: Locale('ru'),
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: QuizAttemptPage(groupId: 'g1', quizId: 'q1'),
        ),
      ),
    );
    await tester.pumpAndSettle();
    await tester.tap(find.text('Начать'));
    await tester.pumpAndSettle();

    expect(find.textContaining('She ___ home.'), findsOneWidget);
    expect(find.textContaining('He ___ to work.'), findsNothing);

    await tester.tap(find.text('go'));
    await tester.pump();
    await tester.tap(find.text('Проверить'));
    await tester.pumpAndSettle();
    expect(find.text('Неверно'), findsOneWidget);
    expect(find.text('Правильный ответ: goes'), findsOneWidget);
    expect(find.text('He/she → goes'), findsOneWidget);

    await tester.tap(find.text('Дальше'));
    await tester.pumpAndSettle();
    expect(find.textContaining('He ___ to work.'), findsOneWidget);
    await tester.tap(find.text('goes'));
    await tester.pump();
    await tester.tap(find.text('Проверить'));
    await tester.pumpAndSettle();
    expect(find.text('Верно!'), findsOneWidget);
    expect(find.text('Завершить'), findsOneWidget);
    expect(repo.checked, ['a=a-a', 'b=b-b']);
  });
}
