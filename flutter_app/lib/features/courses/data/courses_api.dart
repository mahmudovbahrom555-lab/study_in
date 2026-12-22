import 'package:dio/dio.dart';

import '../domain/course.dart';

/// Курсы с видео (сервер: features/courses, флаг `courses`).
class CoursesApi {
  CoursesApi(this._dio);

  final Dio _dio;

  String _courses(String groupId) => '/groups/$groupId/courses';

  Future<List<CourseSummary>> list(String groupId) async {
    final resp = await _dio.get<Map<String, dynamic>>(_courses(groupId));
    return [
      for (final j in resp.data!['data'] as List<dynamic>)
        CourseSummary.fromJson(j as Map<String, dynamic>),
    ];
  }

  Future<CourseDetail> get(String groupId, String courseId) async {
    final resp = await _dio.get<Map<String, dynamic>>(
      '${_courses(groupId)}/$courseId',
    );
    return CourseDetail.fromJson(resp.data!['data'] as Map<String, dynamic>);
  }

  /// Новый курс-черновик; его id.
  Future<String> create(String groupId, String title) async {
    final resp = await _dio.post<Map<String, dynamic>>(
      _courses(groupId),
      data: {'title': title},
    );
    return (resp.data!['data'] as Map<String, dynamic>)['id'] as String;
  }

  Future<void> setPublished(String groupId, String courseId, bool published) =>
      _dio.patch<void>(
        '${_courses(groupId)}/$courseId',
        data: {'published': published},
      );

  Future<void> delete(String groupId, String courseId) =>
      _dio.delete<void>('${_courses(groupId)}/$courseId');

  Future<void> addModule(String groupId, String courseId, String title) =>
      _dio.post<void>(
        '${_courses(groupId)}/$courseId/modules',
        data: {'title': title},
      );

  Future<void> deleteModule(String groupId, String courseId, String moduleId) =>
      _dio.delete<void>('${_courses(groupId)}/$courseId/modules/$moduleId');

  Future<void> addLesson(
    String groupId,
    String courseId,
    String moduleId, {
    required String title,
    required String youtubeUrl,
  }) => _dio.post<void>(
    '${_courses(groupId)}/$courseId/modules/$moduleId/lessons',
    data: {'title': title, 'youtube_url': youtubeUrl},
  );

  Future<void> deleteLesson(String groupId, String courseId, String lessonId) =>
      _dio.delete<void>('${_courses(groupId)}/$courseId/lessons/$lessonId');

  /// Отчёт плеера; сервер возвращает засчитанное (досмотрено, пройден ли).
  Future<CourseLesson> progress(
    String groupId,
    String courseId,
    String lessonId, {
    required int positionSec,
    required int durationSec,
  }) async {
    final resp = await _dio.post<Map<String, dynamic>>(
      '${_courses(groupId)}/$courseId/lessons/$lessonId/progress',
      data: {'position_sec': positionSec, 'duration_sec': durationSec},
    );
    return CourseLesson.fromJson(resp.data!['data'] as Map<String, dynamic>);
  }
}
