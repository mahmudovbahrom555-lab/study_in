import 'dart:typed_data';

import '../entities/quiz.dart';

abstract class QuizzesRepository {
  Future<List<Quiz>> listGroupQuizzes(String groupId);
  Future<Quiz> getQuiz(String quizId);
  Future<Quiz> createQuiz({
    required String groupId,
    required String title,
    String? description,
    int? timeLimit,
    int maxAttempts,
    bool instantFeedback,
    bool shuffle,
  });
  Future<Quiz> publishQuiz(String quizId);
  Future<Quiz> unpublishQuiz(String quizId);
  Future<Question> addQuestion({
    required String quizId,
    required String body,
    int points,
    String? explanation,
    int position,
  });
  Future<Option> addOption({
    required String questionId,
    required String body,
    required bool isCorrect,
    int position,
  });

  /// Тест, вставленный текстом: [dryRun] — только разбор для проверки.
  Future<QuizImport> importText(String quizId, String text, {bool dryRun});

  /// Черновик теста от ИИ по теме или тексту [source]; [lang] — ru | uz | en,
  /// язык вопросов; [uiLang] — язык приложения, на нём служебные слова
  /// черновика («Ответ:»).
  Future<AiQuizDraft> draftWithAi(
    String quizId, {
    required String source,
    required int count,
    required String lang,
    required String uiLang,
  });

  /// Лимит тестов от ИИ на этот месяц.
  Future<AiQuota> aiQuota();
  Future<QuizStats> stats(String quizId);
  Future<QuizAttempt> startAttempt(String quizId);
  Future<QuizResult> submitAttempt({
    required String quizId,
    required String attemptId,
    required Map<String, String> answers,
  });

  /// «Проверить» один вопрос (тест с ответом сразу); ответ фиксируется.
  Future<QuestionResult> checkAnswer({
    required String quizId,
    required String attemptId,
    required String questionId,
    required String answer,
  });

  /// Загрузить запись и прикрепить к черновику теста; [path] — телефон,
  /// [bytes] — веб. Без файла — убрать запись.
  Future<Quiz> setAudio(
    String quizId, {
    String? path,
    Uint8List? bytes,
    String? name,
  });
}
