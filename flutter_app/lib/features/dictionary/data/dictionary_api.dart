import 'package:dio/dio.dart';

import '../domain/word.dart';

class DictionaryApi {
  DictionaryApi(this._dio);

  final Dio _dio;

  static const _me = '/me/dictionary';

  List<DictWord> _words(Response<Map<String, dynamic>> resp) => [
    for (final j in resp.data!['data'] as List<dynamic>)
      DictWord.fromJson(j as Map<String, dynamic>),
  ];

  Future<List<DictWord>> list() async =>
      _words(await _dio.get<Map<String, dynamic>>(_me));

  /// Переводы и «похожие» от ИИ; [lang] — язык приложения (ru | uz).
  Future<WordLookup> lookup(String word, String lang) async {
    final resp = await _dio.post<Map<String, dynamic>>(
      '$_me/lookup',
      data: {'word': word, 'lang': lang},
    );
    return WordLookup.fromJson(resp.data!['data'] as Map<String, dynamic>);
  }

  Future<DictWord> add(
    String word,
    String translation,
    List<String> decoys,
  ) async {
    final resp = await _dio.post<Map<String, dynamic>>(
      _me,
      data: {'word': word, 'translation': translation, 'decoys': decoys},
    );
    return DictWord.fromJson(resp.data!['data'] as Map<String, dynamic>);
  }

  Future<void> delete(String id) => _dio.delete<void>('$_me/$id');

  /// Исправить слово или перевод; прогресс слова начнётся с нуля.
  Future<DictWord> edit(String id, String word, String translation) async {
    final resp = await _dio.patch<Map<String, dynamic>>(
      '$_me/$id',
      data: {'word': word, 'translation': translation},
    );
    return DictWord.fromJson(resp.data!['data'] as Map<String, dynamic>);
  }

  Future<PairsRound> round() async {
    final resp = await _dio.get<Map<String, dynamic>>('$_me/round');
    return PairsRound.fromJson(resp.data!['data'] as Map<String, dynamic>);
  }

  /// Итог проверки: слово → пара соединена с первого раза.
  Future<List<DictWord>> answers(Map<String, bool> correct) async => _words(
    await _dio.post<Map<String, dynamic>>(
      '$_me/answers',
      data: {
        'answers': [
          for (final e in correct.entries) {'id': e.key, 'correct': e.value},
        ],
      },
    ),
  );

  Future<DictionaryReport> report(String groupId) async {
    final resp = await _dio.get<Map<String, dynamic>>(
      '/groups/$groupId/dictionary',
    );
    return DictionaryReport.fromJson(
      resp.data!['data'] as Map<String, dynamic>,
    );
  }

  Future<List<DictWord>> studentWords(String groupId, String studentId) async =>
      _words(
        await _dio.get<Map<String, dynamic>>(
          '/groups/$groupId/dictionary/$studentId',
        ),
      );
}
