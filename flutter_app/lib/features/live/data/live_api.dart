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
