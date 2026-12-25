import 'package:flutter/foundation.dart';

@immutable
class Quiz {
  const Quiz({
    required this.id,
    required this.groupId,
    required this.teacherId,
    required this.title,
    required this.isPublished,
    required this.maxAttempts,
    required this.createdAt,
    this.description,
    this.timeLimit,
    this.openAt,
    this.closeAt,
    this.questions = const [],
    this.myAttempts = const [],
    this.instantFeedback = false,
    this.shuffle = false,
    this.audioUrl,
  });

  final String id;
  final String groupId;
  final String teacherId;
  final String title;
  final String? description;
  final int? timeLimit;
  final int maxAttempts;
  final DateTime? openAt;
  final DateTime? closeAt;
  final bool isPublished;
  final DateTime createdAt;
  final List<Question> questions;

  /// Попытки ученика, который открыл тест (репетитору приходит пусто).
  final List<QuizAttempt> myAttempts;

  /// Ответ и пояснение сразу после каждого вопроса (как в Duolingo).
  final bool instantFeedback;

  /// У каждого ученика свой порядок вопросов и вариантов (сервер перемешивает).
  final bool shuffle;

  /// Запись к тесту (аудирование): временная ссылка.
  final String? audioUrl;

  int get attemptsLeft =>
      (maxAttempts - myAttempts.length).clamp(0, maxAttempts);

  /// Начатая и не сданная попытка: сервер продолжит её, а не начнёт новую.
  bool get hasOpenAttempt => myAttempts.any((a) => !a.isFinished);

  bool get isClosed => closeAt != null && closeAt!.isBefore(DateTime.now());

  bool get isNotYetOpen => openAt != null && openAt!.isAfter(DateTime.now());
}

@immutable
class Question {
  const Question({
    required this.id,
    required this.quizId,
    required this.body,
    required this.position,
    required this.points,
    this.explanation,
    this.options = const [],
    this.kind = QuestionKind.single,
    this.blanks = 0,
    this.matches = const [],
  });

  final String id;
  final String quizId;
  final String body;
  final String? explanation;
  final int position;
  final int points;

  /// У «впишите ответ» ученику варианты не приходят (это ответы),
  /// репетитору — приходят как допустимые ответы.
  final List<Option> options;
  final String kind;

  /// Ученику: сколько пропусков в тексте (cloze) и правые части пар
  /// вперемешку (match).
  final int blanks;
  final List<String> matches;

  /// Текст для показа: у пропусков на месте {1} — «(1) ______».
  String get displayBody => kind == QuestionKind.cloze
      ? body.replaceAllMapped(RegExp(r'\{(\d+)\}'), (m) => '(${m[1]}) ______')
      : body;
}

/// Виды вопросов (как на сервере).
abstract final class QuestionKind {
  static const single = 'single';
  static const multiple = 'multiple';
  static const text = 'text';
  static const cloze = 'cloze';
  static const order = 'order';
  static const match = 'match';
}

@immutable
class Option {
  const Option({
    required this.id,
    required this.questionId,
    required this.body,
    required this.position,
    this.isCorrect,
    this.blank,
    this.match,
  });

  final String id;
  final String questionId;
  final String body;
  final int position;
  final bool? isCorrect;

  /// Только репетитору: номер пропуска (cloze) и правая часть пары (match).
  final int? blank;
  final String? match;

  /// Как показать вариант репетитору: «apple = olma», «went (пропуск 1)».
  String get tutorText => match != null
      ? '$body = $match'
      : blank != null
      ? '$body ($blank)'
      : body;
}

@immutable
class QuizAttempt {
  const QuizAttempt({
    required this.id,
    required this.quizId,
    required this.studentId,
    required this.maxScore,
    required this.startedAt,
    this.finishedAt,
    this.score,
    this.secondsLeft,
  });

  factory QuizAttempt.fromJson(Map<String, dynamic> j) => QuizAttempt(
    id: j['id'] as String,
    quizId: j['quiz_id'] as String,
    studentId: j['student_id'] as String,
    maxScore: j['max_score'] as int? ?? 0,
    startedAt: DateTime.parse(j['started_at'] as String),
    finishedAt: j['finished_at'] != null
        ? DateTime.parse(j['finished_at'] as String)
        : null,
    score: j['score'] as int?,
  );

  final String id;
  final String quizId;
  final String studentId;
  final int maxScore;
  final DateTime startedAt;
  final DateTime? finishedAt;
  final int? score;

  /// Сколько секунд осталось при старте — по часам сервера; null — без лимита.
  final int? secondsLeft;

  bool get isFinished => finishedAt != null;

  /// Процент за попытку, 0–100; null — попытка не завершена.
  int? get percent {
    final s = score;
    if (s == null || !isFinished) return null;
    return maxScore == 0 ? 0 : (s * 100 / maxScore).round();
  }
}

@immutable
class QuestionResult {
  const QuestionResult({
    required this.questionId,
    required this.questionBody,
    required this.points,
    required this.correctBody,
    required this.isCorrect,
    this.correctOptionId,
    this.selectedOptionId,
    this.selectedBody,
    this.explanation,
    this.answered = false,
    this.earned = 0,
    this.almost = false,
  });

  final String questionId;
  final String questionBody;
  final int points;

  /// Ученик ответил (у «впишите ответ» и «несколько верных» нет
  /// selectedOptionId — ответ в selectedBody).
  final bool answered;

  /// Баллов за ответ: у пропусков и пар бывает часть от [points].
  final int earned;

  /// Неверно из-за опечатки в одну букву (баллы те же) — подсказать ученику.
  final bool almost;
  final String? explanation;
  final String? selectedOptionId;
  final String? selectedBody;
  final String? correctOptionId; // null when question has no correct option
  final String correctBody;
  final bool isCorrect;
}

@immutable
class QuizResult {
  const QuizResult({required this.attempt, required this.questionResults});

  final QuizAttempt attempt;
  final List<QuestionResult> questionResults;

  double get percentage =>
      attempt.maxScore == 0 ? 0 : (attempt.score ?? 0) / attempt.maxScore;

  int get xpEarned => (attempt.score ?? 0) * 10;
}

/// Вопрос из вставленного текста (черновик, ещё не сохранён).
class ParsedQuestion {
  const ParsedQuestion({
    required this.body,
    required this.options,
    required this.problems,
    this.kind = QuestionKind.single,
    this.number = 0,
  });

  factory ParsedQuestion.fromJson(Map<String, dynamic> j) => ParsedQuestion(
    body: j['body'] as String? ?? '',
    options: [
      for (final o in (j['options'] as List<dynamic>? ?? const []))
        (
          body: (o as Map<String, dynamic>)['body'] as String? ?? '',
          isCorrect: o['is_correct'] as bool? ?? false,
          blank: o['blank'] as int?,
          match: o['match'] as String?,
        ),
    ],
    problems: [
      for (final p in (j['problems'] as List<dynamic>? ?? const []))
        p as String,
    ],
    kind: j['kind'] as String? ?? QuestionKind.single,
    number: j['number'] as int? ?? 0,
  );

  final String body;

  /// Номер, по которому к вопросу применяется ключ «Ответы: 3-b».
  final int number;

  /// У «впишите ответ» options — допустимые ответы.
  final String kind;
  final List<({String body, bool isCorrect, int? blank, String? match})>
  options;

  /// no_correct, many_correct, few_options, too_long.
  final List<String> problems;
}

/// Черновик теста от ИИ — текст в формате вставки — и лимит на месяц.
class AiQuizDraft {
  const AiQuizDraft({
    required this.text,
    required this.used,
    required this.limit,
  });

  factory AiQuizDraft.fromJson(Map<String, dynamic> j) => AiQuizDraft(
    text: j['text'] as String? ?? '',
    used: j['used'] as int? ?? 0,
    limit: j['limit'] as int? ?? 0,
  );

  final String text;
  final int used;

  /// 0 — без лимита.
  final int limit;
}

/// Сколько тестов от ИИ использовано в этом месяце. [limit] 0 — без лимита.
class AiQuota {
  const AiQuota({
    required this.enabled,
    required this.used,
    required this.limit,
  });

  factory AiQuota.fromJson(Map<String, dynamic> j) {
    final q = j['quiz_draft'] as Map<String, dynamic>? ?? const {};
    return AiQuota(
      enabled: q['enabled'] as bool? ?? false,
      used: q['used'] as int? ?? 0,
      limit: q['limit'] as int? ?? 0,
    );
  }

  final bool enabled;
  final int used;
  final int limit;
}

class QuizImport {
  const QuizImport({required this.questions, required this.added});

  factory QuizImport.fromJson(Map<String, dynamic> j) => QuizImport(
    questions: [
      for (final q in (j['questions'] as List<dynamic>? ?? const []))
        ParsedQuestion.fromJson(q as Map<String, dynamic>),
    ],
    added: j['added'] as int? ?? 0,
  );

  final List<ParsedQuestion> questions;
  final int added;

  bool get hasProblems => questions.any((q) => q.problems.isNotEmpty);
}

/// Сводка по тесту для репетитора.
class QuizStats {
  const QuizStats({
    required this.groupStudents,
    required this.students,
    required this.averagePercent,
    required this.questions,
  });

  factory QuizStats.fromJson(Map<String, dynamic> j) => QuizStats(
    groupStudents: j['group_students'] as int? ?? 0,
    students: [
      for (final s in (j['students'] as List<dynamic>? ?? const []))
        (
          name: (s as Map<String, dynamic>)['name'] as String? ?? '',
          best: s['best'] as int? ?? 0,
          maxScore: s['max_score'] as int? ?? 0,
          attempts: s['attempts'] as int? ?? 0,
          history: [
            for (final a in (s['history'] as List<dynamic>? ?? const []))
              QuizAttempt.fromJson(a as Map<String, dynamic>),
          ],
        ),
    ],
    averagePercent: (j['average_percent'] as num?)?.toDouble(),
    questions: [
      for (final q in (j['questions'] as List<dynamic>? ?? const []))
        (
          body: (q as Map<String, dynamic>)['body'] as String? ?? '',
          answered: q['answered'] as int? ?? 0,
          correct: q['correct'] as int? ?? 0,
        ),
    ],
  );

  final int groupStudents;
  final List<
    ({
      String name,
      int best,
      int maxScore,
      int attempts,
      List<QuizAttempt> history,
    })
  >
  students;
  final double? averagePercent;
  final List<({String body, int answered, int correct})> questions;
}
