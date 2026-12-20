import 'package:dio/dio.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/network/api_client.dart';

/// Вариант ответа (правильность приходит только в итоге вопроса).
@immutable
class LiveOption {
  const LiveOption(this.id, this.body);
  final String id;
  final String body;
}

@immutable
class LiveQuestion {
  const LiveQuestion({
    required this.id,
    required this.index,
    required this.total,
    required this.body,
    required this.multiple,
    required this.options,
    required this.secondsLeft,
  });

  factory LiveQuestion.fromJson(Map<String, dynamic> j) => LiveQuestion(
    id: j['question_id'] as String,
    index: j['index'] as int? ?? 0,
    total: j['total'] as int? ?? 0,
    body: j['body'] as String? ?? '',
    multiple: j['kind'] == 'multiple',
    options: [
      for (final o in (j['options'] as List<dynamic>? ?? const []))
        LiveOption(
          (o as Map<String, dynamic>)['id'] as String,
          o['body'] as String? ?? '',
        ),
    ],
    secondsLeft: j['seconds_left'] as int? ?? 0,
  );

  final String id;
  final int index;
  final int total;
  final String body;
  final bool multiple;
  final List<LiveOption> options;
  final int secondsLeft;
}

/// Что сервер говорит ученику после вопроса — только ему.
@immutable
class LiveResult {
  const LiveResult({
    required this.correct,
    required this.points,
    required this.score,
    required this.place,
    required this.players,
  });

  factory LiveResult.fromJson(Map<String, dynamic> j) => LiveResult(
    correct: j['correct'] as bool? ?? false,
    points: j['points'] as int? ?? 0,
    score: j['score'] as int? ?? 0,
    place: j['place'] as int? ?? 0,
    players: j['players'] as int? ?? 0,
  );

  final bool correct;
  final int points;
  final int score;
  final int place;
  final int players;
}

/// Игра при входе и после переподключения.
@immutable
class LiveSnapshot {
  const LiveSnapshot({
    required this.title,
    required this.phase,
    this.question,
    this.answered = false,
    this.score = 0,
    this.place = 0,
  });

  factory LiveSnapshot.fromJson(Map<String, dynamic> j) => LiveSnapshot(
    title: j['title'] as String? ?? '',
    phase: j['phase'] as String? ?? 'lobby',
    question: j['question'] == null
        ? null
        : LiveQuestion.fromJson(j['question'] as Map<String, dynamic>),
    answered: j['answered'] as bool? ?? false,
    score: j['my_score'] as int? ?? 0,
    place: j['my_place'] as int? ?? 0,
  );

  final String title;
  final String phase; // lobby | question | reveal | ended
  final LiveQuestion? question;
  final bool answered;
  final int score;
  final int place;
}

/// Итог вопроса — для общего экрана.
@immutable
class LiveReveal {
  const LiveReveal({
    required this.correct,
    required this.picks,
    required this.leaders,
  });

  factory LiveReveal.fromJson(Map<String, dynamic> j) => LiveReveal(
    correct: {
      for (final id in (j['correct'] as List<dynamic>? ?? const []))
        id as String,
    },
    picks: {
      for (final e in (j['picks'] as Map<String, dynamic>? ?? const {}).entries)
        e.key: e.value as int,
    },
    leaders: [
      for (final l in (j['leaders'] as List<dynamic>? ?? const []))
        (
          name: (l as Map<String, dynamic>)['name'] as String? ?? '',
          score: l['score'] as int? ?? 0,
        ),
    ],
  );

  final Set<String> correct;
  final Map<String, int> picks; // сколько выбрали каждый вариант
  final List<({String name, int score})> leaders; // пусто — рейтинг выключен
}

/// Игра глазами репетитора (при открытии и после переподключения).
@immutable
class LiveHostState {
  const LiveHostState({
    required this.title,
    required this.phase,
    required this.players,
    this.question,
    this.reveal,
    this.answeredCount = 0,
    this.saved = false,
  });

  factory LiveHostState.fromJson(Map<String, dynamic> j) => LiveHostState(
    title: j['title'] as String? ?? '',
    phase: j['phase'] as String? ?? 'lobby',
    players: [
      for (final p in (j['players'] as List<dynamic>? ?? const [])) p as String,
    ],
    question: j['question'] == null
        ? null
        : LiveQuestion.fromJson(j['question'] as Map<String, dynamic>),
    reveal: j['reveal'] == null
        ? null
        : LiveReveal.fromJson(j['reveal'] as Map<String, dynamic>),
    answeredCount: j['answered_count'] as int? ?? 0,
    saved: (j['session'] as Map<String, dynamic>?)?['saved_at'] != null,
  );

  final String title;
  final String phase;
  final List<String> players;
  final LiveQuestion? question;
  final LiveReveal? reveal;
  final int answeredCount;
  final bool saved; // итоги уже в журнале
}

/// Идущая игра группы.
@immutable
class LiveSessionInfo {
  const LiveSessionInfo(this.id);
  final String id;
}

class LiveApi {
  LiveApi(this._dio);
  final Dio _dio;

  Future<LiveSessionInfo?> active(String groupId) async {
    final res = await _dio.get<Map<String, dynamic>>('/groups/$groupId/live');
    final data = res.data?['data'] as Map<String, dynamic>?;
    return data == null ? null : LiveSessionInfo(data['id'] as String);
  }

  Future<LiveSnapshot> join(String sessionId) async {
    final res = await _dio.post<Map<String, dynamic>>('/live/$sessionId/join');
    return LiveSnapshot.fromJson(res.data!['data'] as Map<String, dynamic>);
  }

  /// Репетитор запускает опубликованный тест вживую; id игры.
  Future<String> create(
    String groupId,
    String quizId, {
    required int seconds,
    required bool showRanking,
  }) async {
    final res = await _dio.post<Map<String, dynamic>>(
      '/groups/$groupId/quizzes/$quizId/live',
      data: {'seconds': seconds, 'show_ranking': showRanking},
    );
    return (res.data!['data'] as Map<String, dynamic>)['id'] as String;
  }

  Future<LiveHostState> hostState(String sessionId) async {
    final res = await _dio.get<Map<String, dynamic>>('/live/$sessionId');
    return LiveHostState.fromJson(res.data!['data'] as Map<String, dynamic>);
  }

  /// Команда репетитора: next | reveal | end | save.
  Future<void> command(String sessionId, String name) =>
      _dio.post<void>('/live/$sessionId/$name');

  /// [answer] — id варианта; несколько — через запятую.
  Future<void> answer(String sessionId, String answer) =>
      _dio.post<void>('/live/$sessionId/answer', data: {'answer': answer});
}

final liveApiProvider = Provider<LiveApi>(
  (ref) => LiveApi(ref.watch(dioProvider)),
);

/// Идущая игра группы — для плашки «Идёт живой тест».
final liveActiveProvider = FutureProvider.autoDispose
    .family<LiveSessionInfo?, String>(
      (ref, groupId) => ref.watch(liveApiProvider).active(groupId),
    );
