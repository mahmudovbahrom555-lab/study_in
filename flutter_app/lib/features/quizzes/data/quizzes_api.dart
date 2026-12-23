import 'dart:typed_data';

import 'package:dio/dio.dart';

import 'models/quiz_dto.dart';

class QuizzesApi {
  QuizzesApi(this._dio);

  final Dio _dio;

  Future<List<QuizDto>> listGroupQuizzes(String groupId) async {
    final resp = await _dio.get<Map<String, dynamic>>(
      '/groups/$groupId/quizzes',
    );
    final list = resp.data!['data'] as List<dynamic>;
    return list
        .map((e) => QuizDto.fromJson(e as Map<String, dynamic>))
        .toList();
  }

  Future<QuizDto> getQuiz(String groupId, String quizId) async {
    final resp = await _dio.get<Map<String, dynamic>>(
      '/groups/$groupId/quizzes/$quizId',
    );
    return QuizDto.fromJson(resp.data!['data'] as Map<String, dynamic>);
  }

  Future<QuizDto> createQuiz({
    required String groupId,
    required String title,
    String? description,
    int? timeLimit,
    int maxAttempts = 1,
    bool instantFeedback = false,
    bool shuffle = false,
  }) async {
    final resp = await _dio.post<Map<String, dynamic>>(
      '/groups/$groupId/quizzes',
      data: {
        'title': title,
        if (description != null) 'description': description,
        if (timeLimit != null) 'time_limit': timeLimit,
        'max_attempts': maxAttempts,
        'instant_feedback': instantFeedback,
        'shuffle': shuffle,
      },
    );
    return QuizDto.fromJson(resp.data!['data'] as Map<String, dynamic>);
  }

  Future<Map<String, dynamic>> importText(
    String groupId,
    String quizId,
    String text, {
    bool dryRun = false,
  }) async {
    final resp = await _dio.post<Map<String, dynamic>>(
      '/groups/$groupId/quizzes/$quizId/import',
      data: {'text': text, 'dry_run': dryRun},
    );
    return resp.data!['data'] as Map<String, dynamic>;
  }

  /// ИИ отвечает дольше обычного запроса: 20 вопросов — до минуты.
  Future<Map<String, dynamic>> draftWithAi(
    String quizId, {
    required String source,
    required int count,
    required String lang,
    required String uiLang,
  }) async {
    final resp = await _dio.post<Map<String, dynamic>>(
      '/ai/quizzes/$quizId/draft',
      data: {'source': source, 'count': count, 'lang': lang, 'ui_lang': uiLang},
      options: Options(receiveTimeout: const Duration(seconds: 90)),
    );
    return resp.data!['data'] as Map<String, dynamic>;
  }

  Future<Map<String, dynamic>> aiQuota() async {
    final resp = await _dio.get<Map<String, dynamic>>('/ai/me/quota');
    return resp.data!['data'] as Map<String, dynamic>;
  }

  Future<Map<String, dynamic>> stats(String groupId, String quizId) async {
    final resp = await _dio.get<Map<String, dynamic>>(
      '/groups/$groupId/quizzes/$quizId/stats',
    );
    return resp.data!['data'] as Map<String, dynamic>;
  }

  Future<QuizDto> publishQuiz(String groupId, String quizId) async {
    final resp = await _dio.post<Map<String, dynamic>>(
      '/groups/$groupId/quizzes/$quizId/publish',
    );
    return QuizDto.fromJson(resp.data!['data'] as Map<String, dynamic>);
  }

  Future<QuizDto> unpublishQuiz(String groupId, String quizId) async {
    final resp = await _dio.post<Map<String, dynamic>>(
      '/groups/$groupId/quizzes/$quizId/unpublish',
    );
    return QuizDto.fromJson(resp.data!['data'] as Map<String, dynamic>);
  }

  Future<QuestionDto> addQuestion({
    required String groupId,
    required String quizId,
    required String body,
    int points = 1,
    String? explanation,
    int position = 0,
  }) async {
    final resp = await _dio.post<Map<String, dynamic>>(
      '/groups/$groupId/quizzes/$quizId/questions',
      data: {
        'body': body,
        'points': points,
        if (explanation != null) 'explanation': explanation,
        'position': position,
      },
    );
    return QuestionDto.fromJson(resp.data!['data'] as Map<String, dynamic>);
  }

  Future<OptionDto> addOption({
    required String groupId,
    required String quizId,
    required String questionId,
    required String body,
    required bool isCorrect,
    int position = 0,
  }) async {
    final resp = await _dio.post<Map<String, dynamic>>(
      '/groups/$groupId/quizzes/$quizId/questions/$questionId/options',
      data: {'body': body, 'is_correct': isCorrect, 'position': position},
    );
    return OptionDto.fromJson(resp.data!['data'] as Map<String, dynamic>);
  }

  Future<QuizAttemptDto> startAttempt(String groupId, String quizId) async {
    final resp = await _dio.post<Map<String, dynamic>>(
      '/groups/$groupId/quizzes/$quizId/attempt',
    );
    return QuizAttemptDto.fromJson(resp.data!['data'] as Map<String, dynamic>);
  }

  Future<QuizResultDto> submitAttempt({
    required String groupId,
    required String quizId,
    required String attemptId,
    required Map<String, String> answers,
  }) async {
    final resp = await _dio.post<Map<String, dynamic>>(
      '/groups/$groupId/quizzes/$quizId/attempt/$attemptId/submit',
      data: {'answers': answers},
    );
    return QuizResultDto.fromJson(resp.data!['data'] as Map<String, dynamic>);
  }

  /// «Проверить» один вопрос: ответ фиксируется на сервере.
  Future<QuestionResultDto> checkAnswer({
    required String groupId,
    required String quizId,
    required String attemptId,
    required String questionId,
    required String answer,
  }) async {
    final resp = await _dio.post<Map<String, dynamic>>(
      '/groups/$groupId/quizzes/$quizId/attempt/$attemptId/check',
      data: {'question_id': questionId, 'answer': answer},
    );
    return QuestionResultDto.fromJson(
      resp.data!['data'] as Map<String, dynamic>,
    );
  }

  /// Загрузить запись к тесту (mp3, m4a, ogg, wav до 10 МБ); вернёт id файла.
  /// Файл передаётся путём (телефон) или содержимым (веб).
  Future<String> uploadAudio({
    String? path,
    Uint8List? bytes,
    required String name,
  }) async {
    final file = bytes != null
        ? MultipartFile.fromBytes(bytes, filename: name)
        : await MultipartFile.fromFile(path!, filename: name);
    final resp = await _dio.post<Map<String, dynamic>>(
      '/files',
      data: FormData.fromMap({'purpose': 'quiz_audio', 'file': file}),
    );
    return (resp.data!['data'] as Map<String, dynamic>)['id'] as String;
  }

  /// Прикрепить запись к черновику теста (null — убрать).
  Future<QuizDto> setAudio(
    String groupId,
    String quizId,
    String? fileId,
  ) async {
    final resp = await _dio.put<Map<String, dynamic>>(
      '/groups/$groupId/quizzes/$quizId/audio',
      data: {'file_id': fileId},
    );
    return QuizDto.fromJson(resp.data!['data'] as Map<String, dynamic>);
  }
}
