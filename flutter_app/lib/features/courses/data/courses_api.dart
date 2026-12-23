import 'dart:typed_data';

import 'package:dio/dio.dart';

import '../../../core/config/app_config.dart';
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

  String _checkpoints(String groupId, String courseId, String lessonId) =>
      '${_courses(groupId)}/$courseId/lessons/$lessonId/checkpoints';

  /// Вопросы урока тем же текстом, что вставлял репетитор.
  Future<String> checkpointsText(
    String groupId,
    String courseId,
    String lessonId,
  ) async {
    final resp = await _dio.get<Map<String, dynamic>>(
      _checkpoints(groupId, courseId, lessonId),
    );
    return (resp.data!['data'] as Map<String, dynamic>)['text'] as String? ??
        '';
  }

  /// Разбор текста ([dryRun]) или замена всех вопросов урока.
  Future<List<ParsedCheckpoint>> setCheckpoints(
    String groupId,
    String courseId,
    String lessonId,
    String text, {
    required bool dryRun,
  }) async {
    final resp = await _dio.put<Map<String, dynamic>>(
      _checkpoints(groupId, courseId, lessonId),
      data: {'text': text, 'dry_run': dryRun},
    );
    return [
      for (final c
          in (resp.data!['data'] as Map<String, dynamic>)['checkpoints']
                  as List<dynamic>? ??
              const [])
        ParsedCheckpoint.fromJson(c as Map<String, dynamic>),
    ];
  }

  /// Ответ ученика на вопрос в видео; урок с прогрессом, если верно.
  Future<({bool correct, CourseLesson? lesson})> answer(
    String groupId,
    String courseId,
    String lessonId,
    String checkpointId,
    String optionId,
  ) async {
    final resp = await _dio.post<Map<String, dynamic>>(
      '${_checkpoints(groupId, courseId, lessonId)}/$checkpointId/answer',
      data: {'option_id': optionId},
    );
    final d = resp.data!['data'] as Map<String, dynamic>;
    final l = d['lesson'] as Map<String, dynamic>?;
    return (
      correct: d['correct'] as bool? ?? false,
      lesson: l == null ? null : CourseLesson.fromJson(l),
    );
  }

  /// Загрузить материал к уроку (фото, PDF, Word, PowerPoint до 20 МБ);
  /// вернёт id файла. Путь — на телефоне, содержимое — в браузере.
  Future<String> uploadMaterial({
    String? path,
    Uint8List? bytes,
    required String name,
  }) async {
    final file = bytes != null
        ? MultipartFile.fromBytes(bytes, filename: name)
        : await MultipartFile.fromFile(path!, filename: name);
    final resp = await _dio.post<Map<String, dynamic>>(
      '/files',
      data: FormData.fromMap({'purpose': 'lesson_material', 'file': file}),
    );
    return (resp.data!['data'] as Map<String, dynamic>)['id'] as String;
  }

  Future<void> attachFile(
    String groupId,
    String courseId,
    String lessonId,
    String fileId,
  ) => _dio.post<void>(
    '${_courses(groupId)}/$courseId/lessons/$lessonId/files',
    data: {'file_id': fileId},
  );

  Future<void> detachFile(
    String groupId,
    String courseId,
    String lessonId,
    String fileId,
  ) => _dio.delete<void>(
    '${_courses(groupId)}/$courseId/lessons/$lessonId/files/$fileId',
  );

  /// Итоговый тест курса ([quizId] пустой — убрать) и проходной балл.
  Future<void> setFinal(
    String groupId,
    String courseId, {
    required String quizId,
    required int passPercent,
  }) => _dio.patch<void>(
    '${_courses(groupId)}/$courseId',
    data: {'final_quiz_id': quizId, 'pass_percent': passPercent},
  );

  /// Ученики группы по курсу (только репетитору).
  Future<List<StudentProgress>> studentsProgress(
    String groupId,
    String courseId,
  ) async {
    final resp = await _dio.get<Map<String, dynamic>>(
      '${_courses(groupId)}/$courseId/progress',
    );
    return [
      for (final j in resp.data!['data'] as List<dynamic>)
        StudentProgress.fromJson(j as Map<String, dynamic>),
    ];
  }

  /// Сертификат прошедшему курс (повторно — тот же); номер.
  Future<String> issueCertificate(String groupId, String courseId) async {
    final resp = await _dio.post<Map<String, dynamic>>(
      '${_courses(groupId)}/$courseId/certificate',
    );
    return (resp.data!['data'] as Map<String, dynamic>)['number'] as String;
  }
}

/// PDF сертификата по номеру — открывается без входа (как по QR).
String certificatePdfUrl(String number) =>
    '${AppConfig.apiUrl}/certificates/$number/pdf';
