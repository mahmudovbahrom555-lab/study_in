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
  });

  factory CourseLesson.fromJson(Map<String, dynamic> j) => CourseLesson(
    id: j['id'] as String,
    title: j['title'] as String? ?? '',
    youtubeId: j['youtube_id'] as String? ?? '',
    durationSec: j['duration_sec'] as int? ?? 0,
    watchedSec: j['watched_sec'] as int? ?? 0,
    completed: j['completed'] as bool? ?? false,
    locked: j['locked'] as bool? ?? false,
  );

  final String id;
  final String title;
  final String youtubeId;
  final int durationSec; // 0 — сервер ещё не знает
  final int watchedSec; // досмотрено без перемотки вперёд
  final bool completed;
  final bool locked; // предыдущие уроки не пройдены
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
  );

  final String id;
  final String title;
  final String description;
  final bool published;
  final int done;
  final int total;
  final List<CourseModule> modules;

  /// Урок после [lessonId] в порядке прохождения; null — это последний.
  CourseLesson? nextAfter(String lessonId) {
    final all = [for (final m in modules) ...m.lessons];
    final i = all.indexWhere((l) => l.id == lessonId);
    return i >= 0 && i + 1 < all.length ? all[i + 1] : null;
  }
}
