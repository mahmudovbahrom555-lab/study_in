import '../../domain/entities/quiz.dart';

class OptionDto {
  factory OptionDto.fromJson(Map<String, dynamic> json) => OptionDto(
    id: json['id'] as String,
    questionId: json['question_id'] as String? ?? '',
    body: json['body'] as String,
    position: json['position'] as int? ?? 0,
    isCorrect: json['is_correct'] as bool?,
    blank: json['blank'] as int?,
    match: json['match'] as String?,
  );

  const OptionDto({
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
  final int? blank;
  final String? match;

  Option toDomain() => Option(
    id: id,
    questionId: questionId,
    body: body,
    position: position,
    isCorrect: isCorrect,
    blank: blank,
    match: match,
  );
}

class QuestionDto {
  factory QuestionDto.fromJson(Map<String, dynamic> json) => QuestionDto(
    id: json['id'] as String,
    quizId: json['quiz_id'] as String? ?? '',
    body: json['body'] as String,
    explanation: json['explanation'] as String?,
    position: json['position'] as int? ?? 0,
    points: json['points'] as int? ?? 1,
    options: (json['options'] as List<dynamic>? ?? [])
        .map((e) => OptionDto.fromJson(e as Map<String, dynamic>))
        .toList(),
    kind: json['kind'] as String? ?? QuestionKind.single,
    blanks: json['blanks'] as int? ?? 0,
    matches: [
      for (final m in (json['matches'] as List<dynamic>? ?? const []))
        m as String,
    ],
  );

  const QuestionDto({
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
  final List<OptionDto> options;
  final String kind;
  final int blanks;
  final List<String> matches;

  Question toDomain() => Question(
    id: id,
    quizId: quizId,
    body: body,
    explanation: explanation,
    position: position,
    points: points,
    options: options.map((o) => o.toDomain()).toList(),
    kind: kind,
    blanks: blanks,
    matches: matches,
  );
}

class QuizDto {
  factory QuizDto.fromJson(Map<String, dynamic> json) => QuizDto(
    id: json['id'] as String,
    groupId: json['group_id'] as String,
    teacherId: json['teacher_id'] as String,
    title: json['title'] as String,
    description: json['description'] as String?,
    timeLimit: json['time_limit'] as int?,
    maxAttempts: json['max_attempts'] as int? ?? 1,
    isPublished: json['is_published'] as bool? ?? false,
    createdAt: DateTime.parse(json['created_at'] as String),
    openAt: json['open_at'] != null
        ? DateTime.parse(json['open_at'] as String)
        : null,
    closeAt: json['close_at'] != null
        ? DateTime.parse(json['close_at'] as String)
        : null,
    questions: (json['questions'] as List<dynamic>? ?? [])
        .map((e) => QuestionDto.fromJson(e as Map<String, dynamic>))
        .toList(),
    myAttempts: (json['my_attempts'] as List<dynamic>? ?? [])
        .map((e) => QuizAttempt.fromJson(e as Map<String, dynamic>))
        .toList(),
    instantFeedback: json['instant_feedback'] as bool? ?? false,
    shuffle: json['shuffle'] as bool? ?? false,
    audioUrl: json['audio_url'] as String?,
  );

  const QuizDto({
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
  final List<QuestionDto> questions;
  final List<QuizAttempt> myAttempts;
  final bool instantFeedback;
  final bool shuffle;
  final String? audioUrl;

  Quiz toDomain() => Quiz(
    id: id,
    groupId: groupId,
    teacherId: teacherId,
    title: title,
    description: description,
    timeLimit: timeLimit,
    maxAttempts: maxAttempts,
    openAt: openAt,
    closeAt: closeAt,
    isPublished: isPublished,
    createdAt: createdAt,
    questions: questions.map((q) => q.toDomain()).toList(),
    myAttempts: myAttempts,
    instantFeedback: instantFeedback,
    shuffle: shuffle,
    audioUrl: audioUrl,
  );
}

class QuizAttemptDto {
  factory QuizAttemptDto.fromJson(Map<String, dynamic> json) => QuizAttemptDto(
    id: json['id'] as String,
    quizId: json['quiz_id'] as String,
    studentId: json['student_id'] as String,
    maxScore: json['max_score'] as int? ?? 0,
    startedAt: DateTime.parse(json['started_at'] as String),
    finishedAt: json['finished_at'] != null
        ? DateTime.parse(json['finished_at'] as String)
        : null,
    score: json['score'] as int?,
    secondsLeft: json['seconds_left'] as int?,
  );

  const QuizAttemptDto({
    required this.id,
    required this.quizId,
    required this.studentId,
    required this.maxScore,
    required this.startedAt,
    this.finishedAt,
    this.score,
    this.secondsLeft,
  });

  final String id;
  final String quizId;
  final String studentId;
  final int maxScore;
  final DateTime startedAt;
  final DateTime? finishedAt;
  final int? score;
  final int? secondsLeft;

  QuizAttempt toDomain() => QuizAttempt(
    id: id,
    quizId: quizId,
    studentId: studentId,
    maxScore: maxScore,
    startedAt: startedAt,
    finishedAt: finishedAt,
    score: score,
    secondsLeft: secondsLeft,
  );
}

class QuestionResultDto {
  factory QuestionResultDto.fromJson(Map<String, dynamic> json) =>
      QuestionResultDto(
        questionId: json['question_id'] as String,
        questionBody: json['question_body'] as String,
        points: json['points'] as int? ?? 1,
        explanation: json['explanation'] as String?,
        selectedOptionId: json['selected_option_id'] as String?,
        selectedBody: json['selected_body'] as String?,
        correctOptionId: json['correct_option_id'] as String?,
        correctBody: json['correct_body'] as String? ?? '',
        isCorrect: json['is_correct'] as bool? ?? false,
        // Старый сервер не присылал answered — ответ был только вариантом.
        answered:
            json['answered'] as bool? ?? json['selected_option_id'] != null,
        earned: json['earned'] as int? ?? 0,
        almost: json['almost'] as bool? ?? false,
      );

  const QuestionResultDto({
    required this.questionId,
    required this.questionBody,
    required this.points,
    required this.correctBody,
    required this.isCorrect,
    this.correctOptionId,
    this.explanation,
    this.selectedOptionId,
    this.selectedBody,
    this.answered = false,
    this.earned = 0,
    this.almost = false,
  });

  final String questionId;
  final String questionBody;
  final int points;
  final String? explanation;
  final String? selectedOptionId;
  final String? selectedBody;
  final String? correctOptionId;
  final String correctBody;
  final bool isCorrect;
  final bool answered;
  final int earned;
  final bool almost;

  QuestionResult toDomain() => QuestionResult(
    questionId: questionId,
    questionBody: questionBody,
    points: points,
    explanation: explanation,
    selectedOptionId: selectedOptionId,
    selectedBody: selectedBody,
    correctOptionId: correctOptionId,
    correctBody: correctBody,
    isCorrect: isCorrect,
    answered: answered,
    earned: earned,
    almost: almost,
  );
}

class QuizResultDto {
  factory QuizResultDto.fromJson(Map<String, dynamic> json) {
    return QuizResultDto(
      attempt: QuizAttemptDto.fromJson(json['attempt'] as Map<String, dynamic>),
      questionResults: (json['question_results'] as List<dynamic>? ?? [])
          .map((e) => QuestionResultDto.fromJson(e as Map<String, dynamic>))
          .toList(),
    );
  }

  const QuizResultDto({required this.attempt, required this.questionResults});

  final QuizAttemptDto attempt;
  final List<QuestionResultDto> questionResults;

  QuizResult toDomain() => QuizResult(
    attempt: attempt.toDomain(),
    questionResults: questionResults.map((r) => r.toDomain()).toList(),
  );
}
