import 'package:dio/dio.dart';

import '../domain/deck.dart';

class FlashcardsApi {
  FlashcardsApi(this._dio);

  final Dio _dio;

  String _decks(String groupId) => '/groups/$groupId/decks';

  Future<List<Deck>> list(String groupId) async {
    final resp = await _dio.get<Map<String, dynamic>>(_decks(groupId));
    return [
      for (final j in resp.data!['data'] as List<dynamic>)
        Deck.fromJson(j as Map<String, dynamic>),
    ];
  }

  /// Колода из текста: строки «слово = перевод».
  /// Новая колода и число строк текста, которые сервер не понял.
  Future<({Deck deck, int skipped})> create(
    String groupId,
    String title,
    String text,
  ) async {
    final resp = await _dio.post<Map<String, dynamic>>(
      _decks(groupId),
      data: {'title': title, 'text': text},
    );
    final j = resp.data!['data'] as Map<String, dynamic>;
    return (deck: Deck.fromJson(j), skipped: j['skipped'] as int? ?? 0);
  }

  Future<List<FlashCard>> _cards(String path) async {
    final resp = await _dio.get<Map<String, dynamic>>(path);
    return [
      for (final j in resp.data!['data'] as List<dynamic>)
        FlashCard.fromJson(j as Map<String, dynamic>),
    ];
  }

  Future<List<FlashCard>> cards(String groupId, String deckId) =>
      _cards('${_decks(groupId)}/$deckId/cards');

  /// Что учить сейчас: слова, которым пора, и новые.
  Future<List<FlashCard>> study(String groupId, String deckId) =>
      _cards('${_decks(groupId)}/$deckId/study');

  Future<void> review(
    String groupId,
    String deckId,
    String cardId,
    CardGrade grade,
  ) => _dio.post<void>(
    '${_decks(groupId)}/$deckId/review',
    data: {'card_id': cardId, 'grade': grade.name},
  );

  Future<void> delete(String groupId, String deckId) =>
      _dio.delete<void>('${_decks(groupId)}/$deckId');
}
