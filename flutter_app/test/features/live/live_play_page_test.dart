import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/core/localization/l10n.dart';
import 'package:mamu_learn/core/realtime/realtime_client.dart';
import 'package:mamu_learn/features/live/data/live_api.dart';
import 'package:mamu_learn/features/live/presentation/live_play_page.dart';

class _FakeApi implements LiveApi {
  final answers = <String>[];
  @override
  Future<LiveSnapshot> join(String sessionId) async =>
      const LiveSnapshot(title: 'Present Simple', phase: 'lobby');
  @override
  Future<void> answer(String sessionId, String answer) async =>
      answers.add(answer);
  @override
  dynamic noSuchMethod(Invocation i) => super.noSuchMethod(i);
}

void main() {
  testWidgets('lobby → question → answer → own result → end', (tester) async {
    final api = _FakeApi();
    final events = StreamController<RealtimeEvent>();
    await tester.pumpWidget(
      ProviderScope(
        overrides: [
          liveApiProvider.overrideWithValue(api),
          realtimeEventsProvider.overrideWith((ref) => events.stream),
        ],
        child: const MaterialApp(
          locale: Locale('ru'),
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: LivePlayPage(sessionId: 's1'),
        ),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('Ждём, когда репетитор начнёт'), findsOneWidget);

    events.add(
      const RealtimeEvent('live.question', {
        'question_id': 'q1',
        'index': 0,
        'total': 2,
        'body': '2 + 2 = ?',
        'kind': 'single',
        'options': [
          {'id': 'a', 'body': '3'},
          {'id': 'b', 'body': '4'},
        ],
        'seconds_left': 20,
      }),
    );
    await tester.pump();
    await tester.pump();
    expect(find.text('Вопрос 1 из 2'), findsOneWidget);
    await tester.tap(find.text('4'));
    await tester.pump();
    expect(api.answers, ['b'], reason: 'один верный — ответ по нажатию');
    expect(find.text('Ответ принят — ждём остальных'), findsOneWidget);

    events
      ..add(const RealtimeEvent('live.reveal', {}))
      ..add(
        const RealtimeEvent('live.you', {
          'correct': true,
          'points': 900,
          'score': 900,
          'place': 1,
          'players': 3,
        }),
      );
    await tester.pump();
    await tester.pump();
    expect(find.textContaining('Верно! +900'), findsOneWidget);
    expect(find.textContaining('Вы на 1 месте из 3'), findsOneWidget);

    events.add(const RealtimeEvent('live.ended', null));
    await tester.pump();
    await tester.pump();
    expect(find.textContaining('Игра окончена'), findsOneWidget);
    await events.close();
  });

  test('socket address follows the API: https → wss, path /ws', () {
    final u = RealtimeClient.socketUri(
      'https://api.mamu.education/api/v1',
      'T',
    );
    expect(u.toString(), 'wss://api.mamu.education/api/v1/ws?ticket=T');
    expect(
      RealtimeClient.socketUri('http://10.0.2.2:8080/api/v1', 'T').scheme,
      'ws',
    );
  });
}
