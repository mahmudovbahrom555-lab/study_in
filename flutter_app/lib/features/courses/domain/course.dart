import 'package:flutter/foundation.dart';

/// Курс в списке группы (`GET /groups/{g}/courses`).
@immutable
class CourseSummary {
  const CourseSummary({
    required this.id,
    required this.title,
    required this.description,
    required this.published,
    required this.done,
    required this.total,
  });

  factory CourseSummary.fromJson(Map<String, dynamic> j) => CourseSummary(
    id: j['id'] as String,
    title: j['title'] as String? ?? '',
    description: j['description'] as String? ?? '',
    published: j['published'] as bool? ?? false,
    done: j['done'] as int? ?? 0,
    total: j['total'] as int? ?? 0,
  );

  final String id;
  final String title;
  final String description;
  final bool published;
  final int done; // уроков пройдено учеником
  final int total;
}

/// Видео-урок; поля ученика пустые у репетитора.
@immutable
class CourseLesson {
  const CourseLesson({
    required this.id,
    required this.title,
    required this.youtubeId,
    this.durationSec = 0,
    this.watchedSec = 0,
    this.completed = false,
    this.locked = false,
    this.checkpoints = const [],
    this.files = const [],
  });

  factory CourseLesson.fromJson(Map<String, dynamic> j) => CourseLesson(
    id: j['id'] as String,
    title: j['title'] as String? ?? '',
    youtubeId: j['youtube_id'] as String? ?? '',
    durationSec: j['duration_sec'] as int? ?? 0,
    watchedSec: j['watched_sec'] as int? ?? 0,
    completed: j['completed'] as bool? ?? false,
    locked: j['locked'] as bool? ?? false,
    checkpoints: [
      for (final c in j['checkpoints'] as List<dynamic>? ?? const [])
        LessonCheckpoint.fromJson(c as Map<String, dynamic>),
    ],
    files: [
      for (final f in j['files'] as List<dynamic>? ?? const [])
        LessonMaterial.fromJson(f as Map<String, dynamic>),
    ],
  );

  final String id;
  final String title;
  final String youtubeId;
  final int durationSec; // 0 — сервер ещё не знает
  final int watchedSec; // досмотрено без перемотки вперёд
  final bool completed;
  final bool locked; // предыдущие уроки не пройдены

  /// Вопросы внутри видео по минутам (без отметки верного варианта).
  final List<LessonCheckpoint> checkpoints;

  /// Материалы к уроку (PDF, Word, презентации, фото).
  final List<LessonMaterial> files;

  /// Первый вопрос без верного ответа: дальше него видео не идёт.
  LessonCheckpoint? get gate => checkpoints.where((c) => !c.passed).firstOrNull;
}

/// Файл к уроку; [url] — временная ссылка, null у закрытого урока.
@immutable
class LessonMaterial {
  const LessonMaterial({
    required this.id,
    required this.name,
    required this.mimeType,
    required this.sizeBytes,
    this.url,
  });

  factory LessonMaterial.fromJson(Map<String, dynamic> j) => LessonMaterial(
    id: j['id'] as String,
    name: j['name'] as String? ?? '',
    mimeType: j['mime_type'] as String? ?? '',
    sizeBytes: j['size_bytes'] as int? ?? 0,
    url: j['url'] as String?,
  );

  final String id;
  final String name;
  final String mimeType;
  final int sizeBytes;
  final String? url;
}

/// Вопрос на минуте [atSec] видео-урока.
@immutable
class LessonCheckpoint {
  const LessonCheckpoint({
    required this.id,
    required this.atSec,
    required this.body,
    required this.options,
    this.passed = false,
  });

  factory LessonCheckpoint.fromJson(Map<String, dynamic> j) => LessonCheckpoint(
    id: j['id'] as String,
    atSec: j['at_sec'] as int? ?? 0,
    body: j['body'] as String? ?? '',
    options: [
      for (final o in j['options'] as List<dynamic>? ?? const [])
        (
          id: (o as Map<String, dynamic>)['id'] as String,
          body: o['body'] as String? ?? '',
        ),
    ],
    passed: j['passed'] as bool? ?? false,
  );

  final String id;
  final int atSec;
  final String body;
  final List<({String id, String body})> options;
  final bool passed;
}

/// Вопрос из текста репетитора (предпросмотр перед сохранением).
@immutable
class ParsedCheckpoint {
  const ParsedCheckpoint({
    required this.atSec,
    required this.body,
    required this.options,
    required this.problems,
  });

  factory ParsedCheckpoint.fromJson(Map<String, dynamic> j) => ParsedCheckpoint(
    atSec: j['at_sec'] as int? ?? 0,
    body: j['body'] as String? ?? '',
    options: [
      for (final o in j['options'] as List<dynamic>? ?? const [])
        (
          body: (o as Map<String, dynamic>)['body'] as String? ?? '',
          correct: o['is_correct'] as bool? ?? false,
        ),
    ],
    problems: [
      for (final p in j['problems'] as List<dynamic>? ?? const []) p as String,
    ],
  );

  final int atSec;
  final String body;
  final List<({String body, bool correct})> options;

  /// no_time, not_one, past_end.
  final List<String> problems;
}

@immutable
class CourseModule {
  const CourseModule({
    required this.id,
    required this.title,
    required this.completed,
    required this.lessons,
  });

  factory CourseModule.fromJson(Map<String, dynamic> j) => CourseModule(
    id: j['id'] as String,
    title: j['title'] as String? ?? '',
    completed: j['completed'] as bool? ?? false,
    lessons: [
      for (final l in j['lessons'] as List<dynamic>? ?? const [])
        CourseLesson.fromJson(l as Map<String, dynamic>),
    ],
  );

  final String id;
  final String title;
  final bool completed;
  final List<CourseLesson> lessons;
}

/// Курс целиком: оглавление и прогресс ученика.
@immutable
class CourseDetail {
  const CourseDetail({
    required this.id,
    required this.title,
    required this.description,
    required this.published,
    required this.done,
    required this.total,
    required this.modules,
    this.finalTest,
    this.completed = false,
    this.certificate,
  });

  factory CourseDetail.fromJson(Map<String, dynamic> j) => CourseDetail(
    id: j['id'] as String,
    title: j['title'] as String? ?? '',
    description: j['description'] as String? ?? '',
    published: j['published'] as bool? ?? false,
    done: j['done'] as int? ?? 0,
    total: j['total'] as int? ?? 0,
    modules: [
      for (final m in j['modules'] as List<dynamic>? ?? const [])
        CourseModule.fromJson(m as Map<String, dynamic>),
    ],
    finalTest: j['final'] == null
        ? null
        : FinalTest.fromJson(j['final'] as Map<String, dynamic>),
    completed: j['completed'] as bool? ?? false,
    certificate:
        (j['certificate'] as Map<String, dynamic>?)?['number'] as String?,
  );

  final String id;
  final String title;
  final String description;
  final bool published;
  final int done;
  final int total;
  final List<CourseModule> modules;

  /// Итоговый тест курса; null — его нет.
  final FinalTest? finalTest;

  /// Ученик прошёл курс целиком: уроки и итоговый тест.
  final bool completed;

  /// Номер выданного сертификата; null — ещё не получен.
  final String? certificate;

  /// Урок после [lessonId] в порядке прохождения; null — это последний.
  CourseLesson? nextAfter(String lessonId) {
    final all = [for (final m in modules) ...m.lessons];
    final i = all.indexWhere((l) => l.id == lessonId);
    return i >= 0 && i + 1 < all.length ? all[i + 1] : null;
  }
}

/// Итоговый тест — обычный тест группы с проходным баллом.
@immutable
class FinalTest {
  const FinalTest({
    required this.quizId,
    required this.title,
    required this.passPercent,
    this.published = true,
    this.bestPercent,
    this.passed = false,
    this.locked = false,
  });

  factory FinalTest.fromJson(Map<String, dynamic> j) => FinalTest(
    quizId: j['quiz_id'] as String,
    title: j['title'] as String? ?? '',
    passPercent: j['pass_percent'] as int? ?? 70,
    published: j['published'] as bool? ?? true,
    bestPercent: j['best_percent'] as int?,
    passed: j['passed'] as bool? ?? false,
    locked: j['locked'] as bool? ?? false,
  );

  final String quizId;
  final String title;
  final int passPercent;
  final bool published; // нет — ученики тест не увидят
  final int? bestPercent; // лучшая законченная попытка ученика
  final bool passed;
  final bool locked; // уроки ещё не пройдены
}

/// Ученик группы в курсе — для экрана прогресса центра.
@immutable
class StudentProgress {
  const StudentProgress({
    required this.name,
    required this.done,
    required this.total,
    this.current,
    this.finalPercent,
    this.finalPassed = false,
    this.completed = false,
    this.certificate,
    this.lastActivity,
  });

  factory StudentProgress.fromJson(Map<String, dynamic> j) => StudentProgress(
    name: j['name'] as String? ?? '',
    done: j['done'] as int? ?? 0,
    total: j['total'] as int? ?? 0,
    current: j['current'] as String?,
    finalPercent: j['final_percent'] as int?,
    finalPassed: j['final_passed'] as bool? ?? false,
    completed: j['completed'] as bool? ?? false,
    certificate: j['certificate'] as String?,
    lastActivity: DateTime.tryParse(
      j['last_activity'] as String? ?? '',
    )?.toLocal(),
  );

  final String name;
  final int done;
  final int total;
  final String? current; // первый непройденный урок
  final int? finalPercent;
  final bool finalPassed;
  final bool completed;
  final String? certificate;
  final DateTime? lastActivity; // null — ещё не начинал
}
