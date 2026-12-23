import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../core/localization/l10n.dart';
import '../../../core/network/error_message.dart';
import '../../../core/realtime/realtime_client.dart';
import '../../quizzes/presentation/widgets/quiz_countdown.dart';
import '../data/live_api.dart';

/// Репетитор ведёт живой тест: лобби → вопрос → итог вопроса → … → итоги.
/// Рассчитан на проектор (крупно на широком экране) и на телефон. Ход игры —
/// событиями по сокету; команды — через REST.
class LiveHostPage extends ConsumerStatefulWidget {
  const LiveHostPage({super.key, required this.sessionId});

  final String sessionId;

  @override
  ConsumerState<LiveHostPage> createState() => _LiveHostPageState();
}

class _LiveHostPageState extends ConsumerState<LiveHostPage> {
  LiveHostState? _state;
  Object? _error;
  bool _busy = false;
  bool _saved = false;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    try {
      final s = await ref.read(liveApiProvider).hostState(widget.sessionId);
      if (!mounted) return;
      setState(() {
        _state = s;
        _saved = s.saved;
      });
    } catch (e) {
      if (mounted) setState(() => _error = e);
    }
  }

  void _onEvent(RealtimeEvent e) {
    final s = _state;
    if (s == null) return;
    final data = e.data;
    switch (e.type) {
      case RealtimeClient.connectedEvent:
        unawaited(_load()); // переподключились — свежий снимок
      case 'live.lobby':
        final players = ((data! as Map<String, dynamic>)['players'] as List)
            .cast<String>();
        setState(() => _state = _copy(s, players: players));
      case 'live.answered':
        final n = (data! as Map<String, dynamic>)['answered'] as int;
        setState(() => _state = _copy(s, answeredCount: n));
      case 'live.question':
        final q = LiveQuestion.fromJson(data! as Map<String, dynamic>);
        setState(() => _state = _copy(s, phase: 'question', question: q));
      case 'live.reveal':
        final r = LiveReveal.fromJson(data! as Map<String, dynamic>);
        setState(() => _state = _copy(s, phase: 'reveal', reveal: r));
      case 'live.ended':
        final r = LiveReveal.fromJson({'leaders': data ?? const <dynamic>[]});
        setState(() => _state = _copy(s, phase: 'ended', reveal: r));
    }
  }

  LiveHostState _copy(
    LiveHostState s, {
    String? phase,
    List<String>? players,
    LiveQuestion? question,
    LiveReveal? reveal,
    int? answeredCount,
  }) => LiveHostState(
    title: s.title,
    phase: phase ?? s.phase,
    players: players ?? s.players,
    question: question ?? s.question,
    reveal: phase == 'question' ? null : (reveal ?? s.reveal),
    answeredCount: phase == 'question' ? 0 : (answeredCount ?? s.answeredCount),
  );

  Future<void> _command(String name) async {
    setState(() => _busy = true);
    try {
      await ref.read(liveApiProvider).command(widget.sessionId, name);
      if (name == 'save' && mounted) setState(() => _saved = true);
    } catch (e) {
      if (!mounted) return;
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text(userErrorMessage(e))));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    ref.listen(realtimeEventsProvider, (_, next) {
      final e = next.valueOrNull;
      if (e != null) _onEvent(e);
    });
    final s = _state;
    return Scaffold(
      appBar: AppBar(
        title: Text(s?.title ?? context.l10n.liveTitle),
        actions: [
          if (s?.phase == 'question' && s!.question != null)
            QuizCountdown(
              key: ValueKey(s.question!.id),
              seconds: s.question!.secondsLeft,
              onTimeUp: () {}, // вопрос закроет сервер по своим часам
            ),
        ],
      ),
      body: SafeArea(
        child: _error != null
            ? Center(child: Text(userErrorMessage(_error!)))
            : s == null
            ? const Center(child: CircularProgressIndicator())
            : LayoutBuilder(
                builder: (context, c) => Padding(
                  padding: const EdgeInsets.all(20),
                  child: _body(context, s, big: c.maxWidth >= 900),
                ),
              ),
      ),
    );
  }

  Widget _body(BuildContext context, LiveHostState s, {required bool big}) {
    final l10n = context.l10n;
    final t = Theme.of(context).textTheme;
    final heading = big ? t.displaySmall : t.headlineSmall;
    switch (s.phase) {
      case 'lobby':
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(l10n.liveJoined(s.players.length), style: heading),
            const SizedBox(height: 16),
            Expanded(
              child: SingleChildScrollView(
                child: Wrap(
                  spacing: 8,
                  runSpacing: 8,
                  children: [for (final p in s.players) Chip(label: Text(p))],
                ),
              ),
            ),
            _Action(
              id: 'live.start',
              label: l10n.start,
              onPressed: _busy ? null : () => _command('next'),
            ),
          ],
        );
      case 'question':
      case 'reveal':
        final q = s.question!;
        final reveal = s.phase == 'reveal' ? s.reveal : null;
        final last = q.index == q.total - 1;
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(
              l10n.liveQuestionOf(q.index + 1, q.total),
              style: t.labelLarge,
            ),
            const SizedBox(height: 8),
            Text(q.body, style: heading),
            const SizedBox(height: 16),
            Expanded(
              child: ListView(
                children: [
                  for (final o in q.options)
                    _OptionRow(
                      text: o.body,
                      big: big,
                      correct: reveal?.correct.contains(o.id),
                      picks: reveal?.picks[o.id],
                      of: s.players.length,
                    ),
                  if (reveal != null && reveal.leaders.isNotEmpty) ...[
                    const SizedBox(height: 16),
                    _Leaders(reveal.leaders, big: big),
                  ],
                ],
              ),
            ),
            if (reveal == null) ...[
              Text(
                l10n.liveAnsweredOf(s.answeredCount, s.players.length),
                textAlign: TextAlign.center,
                style: t.titleMedium,
              ),
              const SizedBox(height: 8),
              _Action(
                id: 'live.reveal',
                label: l10n.liveShowAnswer,
                onPressed: _busy ? null : () => _command('reveal'),
              ),
            ] else
              _Action(
                id: 'live.next',
                label: last ? l10n.liveResults : l10n.quizNext,
                onPressed: _busy ? null : () => _command('next'),
              ),
          ],
        );
      default: // ended
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(l10n.liveEnded, style: heading),
            const SizedBox(height: 16),
            if (s.reveal?.leaders.isNotEmpty ?? false)
              _Leaders(s.reveal!.leaders, big: big),
            const Spacer(),
            _Action(
              id: 'live.save',
              label: _saved ? l10n.liveSaved : l10n.liveSave,
              onPressed: _busy || _saved ? null : () => _command('save'),
            ),
          ],
        );
    }
  }
}

class _Action extends StatelessWidget {
  // Свой ключ у каждой кнопки: «Начать», «Показать ответ», «Дальше»,
  // «Сохранить» стоят на одном месте, и без ключа Flutter переиспользует
  // кнопку, не обновляя её описание для TalkBack (и автотестов).
  _Action({required this.id, required this.label, this.onPressed})
    : super(key: ValueKey(id));

  final String id;
  final String label;
  final VoidCallback? onPressed;

  @override
  Widget build(BuildContext context) => Semantics(
    container: true,
    identifier: id,
    child: FilledButton(
      style: FilledButton.styleFrom(minimumSize: const Size.fromHeight(52)),
      onPressed: onPressed,
      child: Text(label),
    ),
  );
}

/// Вариант ответа; в итоге вопроса — верный выделен, полоска «сколько выбрали».
class _OptionRow extends StatelessWidget {
  const _OptionRow({
    required this.text,
    required this.big,
    required this.of,
    this.correct,
    this.picks,
  });

  final String text;
  final bool big;
  final bool? correct; // null — ответ ещё не показан
  final int? picks;
  final int of;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final style = big
        ? theme.textTheme.headlineSmall
        : theme.textTheme.titleMedium;
    final share = of == 0 ? 0.0 : (picks ?? 0) / of;
    return Card(
      color: correct ?? false ? Colors.green.withValues(alpha: 0.15) : null,
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              children: [
                if (correct ?? false)
                  const Padding(
                    padding: EdgeInsets.only(right: 8),
                    child: Icon(LucideIcons.circleCheck, color: Colors.green),
                  ),
                Expanded(child: Text(text, style: style)),
                if (correct != null) Text('${picks ?? 0}', style: style),
              ],
            ),
            if (correct != null) ...[
              const SizedBox(height: 6),
              LinearProgressIndicator(value: share),
            ],
          ],
        ),
      ),
    );
  }
}

/// Первые 3 по очкам — только имена (решение владельца 2026-12-20).
class _Leaders extends StatelessWidget {
  const _Leaders(this.leaders, {required this.big});

  final List<({String name, int score})> leaders;
  final bool big;

  @override
  Widget build(BuildContext context) {
    final style = big
        ? Theme.of(context).textTheme.headlineSmall
        : Theme.of(context).textTheme.titleMedium;
    const medals = ['🥇', '🥈', '🥉'];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final (i, l) in leaders.indexed)
          Padding(
            padding: const EdgeInsets.symmetric(vertical: 4),
            child: Text('${medals[i]}  ${l.name} — ${l.score}', style: style),
          ),
      ],
    );
  }
}
