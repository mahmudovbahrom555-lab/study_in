import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/core/localization/l10n.dart';
import 'package:mamu_learn/core/realtime/realtime_client.dart';
import 'package:mamu_learn/features/live/data/live_api.dart';
import 'package:mamu_learn/features/live/presentation/live_host_page.dart';

class _FakeApi implements LiveApi {
  final commands = <String>[];
  @override
  Future<LiveHostState> hostState(String sessionId) async =>
      const LiveHostState(
        title: 'Present Simple',
        phase: 'lobby',
        players: ['Ali'],
      );
  @override
  Future<void> command(String sessionId, String name) async =>
      commands.add(name);
  @override
  dynamic noSuchMethod(Invocation i) => super.noSuchMethod(i);
}

const _question = {
  'question_id': 'q1',
  'index': 0,
  'total': 1,
  'body': '2 + 2 = ?',
  'kind': 'single',
  'options': [
    {'id': 'a', 'body': '3'},
    {'id': 'b', 'body': '4'},
  ],
  'seconds_left': 20,
};

void main() {
  testWidgets('lobby → question → reveal → results → gradebook', (
    tester,
  ) async {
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
          home: LiveHostPage(sessionId: 's1'),
        ),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('Подключились: 1'), findsOneWidget);

    events.add(
      const RealtimeEvent('live.lobby', {
        'players': ['Ali', 'Bek'],
      }),
    );
    await tester.pump();
    await tester.pump();
    expect(find.text('Подключились: 2'), findsOneWidget);
    await tester.tap(find.text('Начать'));
    await tester.pump();
    expect(api.commands, ['next']);

    events.add(const RealtimeEvent('live.question', _question));
    await tester.pump();
    await tester.pump();
    expect(find.text('2 + 2 = ?'), findsOneWidget);
    expect(find.text('Ответили 0 из 2'), findsOneWidget);
    events.add(
      const RealtimeEvent('live.answered', {'answered': 1, 'players': 2}),
    );
    await tester.pump();
    await tester.pump();
    expect(find.text('Ответили 1 из 2'), findsOneWidget);
    await tester.tap(find.text('Показать ответ'));
    await tester.pump();
    expect(api.commands.last, 'reveal');

    events.add(
      const RealtimeEvent('live.reveal', {
        'correct': ['b'],
        'picks': {'b': 1},
        'leaders': [
          {'name': 'Ali', 'score': 950},
        ],
      }),
    );
    await tester.pump();
    await tester.pump();
    expect(find.textContaining('Ali — 950'), findsOneWidget);
    expect(
      find.text('Итоги'),
      findsOneWidget,
      reason: 'последний вопрос — дальше итоги',
    );

    events.add(
      const RealtimeEvent('live.ended', [
        {'name': 'Ali', 'score': 950},
      ]),
    );
    await tester.pump();
    await tester.pump();
    expect(find.text('Игра окончена'), findsOneWidget);
    await tester.tap(find.text('Сохранить в журнал'));
    await tester.pump();
    await tester.pump();
    expect(api.commands.last, 'save');
    expect(find.text('Сохранено в журнале'), findsOneWidget);
    await events.close();
  });
}
