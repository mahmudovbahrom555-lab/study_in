import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../core/localization/l10n.dart';
import '../../../core/network/error_message.dart';
import '../../../core/realtime/realtime_client.dart';
import '../../quizzes/presentation/widgets/quiz_countdown.dart';
import '../data/live_api.dart';

/// Ученик в живом тесте: ждёт начала, отвечает наперегонки, видит свои очки
/// и место. Ход игры приходит событиями по сокету; ответ — через REST.
class LivePlayPage extends ConsumerStatefulWidget {
  const LivePlayPage({super.key, required this.sessionId});

  final String sessionId;

  @override
  ConsumerState<LivePlayPage> createState() => _LivePlayPageState();
}

class _LivePlayPageState extends ConsumerState<LivePlayPage> {
  LiveSnapshot? _start;
  Object? _error;
  String _phase = 'lobby';
  LiveQuestion? _question;
  final _picked = <String>{};
  bool _answered = false;
  bool _timeUp = false;
  LiveResult? _result;
  int _score = 0;

  @override
  void initState() {
    super.initState();
    unawaited(_join());
  }

  Future<void> _join() async {
    try {
      final s = await ref.read(liveApiProvider).join(widget.sessionId);
      if (!mounted) return;
      setState(() {
        _start = s;
        _phase = s.phase;
        _question = s.question;
        _answered = s.answered;
        _score = s.score;
      });
    } catch (e) {
      if (mounted) setState(() => _error = e);
    }
  }

  void _onEvent(RealtimeEvent e) {
    final data = e.data;
    switch (e.type) {
      case RealtimeClient.connectedEvent:
        unawaited(_join()); // переподключились — свежий снимок игры
      case 'live.question':
        setState(() {
          _phase = 'question';
          _question = LiveQuestion.fromJson(data! as Map<String, dynamic>);
          _picked.clear();
          _answered = false;
          _timeUp = false;
          _result = null;
        });
      case 'live.reveal':
        setState(() => _phase = 'reveal');
      case 'live.you':
        final r = LiveResult.fromJson(data! as Map<String, dynamic>);
        setState(() {
          _result = r;
          _score = r.score;
        });
      case 'live.ended':
        setState(() => _phase = 'ended');
    }
  }

  Future<void> _send() async {
    final q = _question;
    if (q == null || _picked.isEmpty || _answered) return;
    setState(() => _answered = true);
    try {
      await ref
          .read(liveApiProvider)
          .answer(widget.sessionId, _picked.join(','));
    } catch (e) {
      if (!mounted) return;
      setState(() => _answered = false);
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text(userErrorMessage(e))));
    }
  }

  void _tap(LiveOption o) {
    if (_answered || _timeUp) return;
    setState(() {
      if (_question!.multiple) {
        if (!_picked.remove(o.id)) _picked.add(o.id);
      } else {
        _picked
          ..clear()
          ..add(o.id);
      }
    });
    // Один верный — ответ сразу по нажатию: в игре на скорость каждая секунда.
    if (!_question!.multiple) unawaited(_send());
  }

  @override
  Widget build(BuildContext context) {
    ref.listen(realtimeEventsProvider, (_, next) {
      final e = next.valueOrNull;
      if (e != null) _onEvent(e);
    });
    final l10n = context.l10n;
    final q = _question;
    return Scaffold(
      appBar: AppBar(
        title: Text(_start?.title ?? l10n.liveTitle),
        actions: [
          if (_phase == 'question' && q != null && !_answered)
            QuizCountdown(
              key: ValueKey(q.id),
              seconds: q.secondsLeft,
              onTimeUp: () => setState(() => _timeUp = true),
            ),
        ],
      ),
      body: SafeArea(
        child: Padding(
          padding: const EdgeInsets.all(16),
          child: _error != null
              ? Center(child: Text(userErrorMessage(_error!)))
              : _start == null
              ? const Center(child: CircularProgressIndicator())
              : _body(context, q),
        ),
      ),
    );
  }

  Widget _body(BuildContext context, LiveQuestion? q) {
    final l10n = context.l10n;
    final theme = Theme.of(context);
    switch (_phase) {
      case 'lobby':
        return _Centered(icon: LucideIcons.users, text: l10n.liveWaiting);
      case 'ended':
        return _Centered(
          icon: LucideIcons.trophy,
          text: '${l10n.liveEnded}\n${l10n.liveScore(_score)}',
        );
      case 'reveal':
        final r = _result;
        if (r == null) {
          return _Centered(icon: LucideIcons.hourglass, text: l10n.liveTimeUp);
        }
        return _Centered(
          icon: r.correct ? LucideIcons.circleCheck : LucideIcons.circleX,
          color: r.correct ? Colors.green : theme.colorScheme.error,
          text: [
            if (r.correct) l10n.liveCorrect(r.points) else l10n.liveWrong,
            l10n.livePlace(r.place, r.players),
            l10n.liveScore(r.score),
          ].join('\n'),
        );
    }
    if (q == null) return const SizedBox.shrink();
    if (_answered) {
      return _Centered(icon: LucideIcons.check, text: l10n.liveAnswered);
    }
    if (_timeUp) {
      return _Centered(icon: LucideIcons.hourglass, text: l10n.liveTimeUp);
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          l10n.liveQuestionOf(q.index + 1, q.total),
          style: theme.textTheme.labelLarge,
        ),
        const SizedBox(height: 8),
        Text(q.body, style: theme.textTheme.titleLarge),
        const SizedBox(height: 16),
        for (final o in q.options)
          Padding(
            padding: const EdgeInsets.only(bottom: 10),
            child: Semantics(
              container: true,
              identifier: 'live.option',
              child: OutlinedButton(
                style: OutlinedButton.styleFrom(
                  minimumSize: const Size.fromHeight(56),
                  backgroundColor: _picked.contains(o.id)
                      ? theme.colorScheme.primaryContainer
                      : null,
                ),
                onPressed: () => _tap(o),
                child: Text(o.body, style: theme.textTheme.titleMedium),
              ),
            ),
          ),
        if (q.multiple)
          Semantics(
            container: true,
            identifier: 'live.send',
            child: FilledButton(
              onPressed: _picked.isEmpty ? null : _send,
              child: Text(l10n.liveSend),
            ),
          ),
      ],
    );
  }
}

class _Centered extends StatelessWidget {
  const _Centered({required this.icon, required this.text, this.color});

  final IconData icon;
  final String text;
  final Color? color;

  @override
  Widget build(BuildContext context) {
    return Center(
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          Icon(icon, size: 56, color: color),
          const SizedBox(height: 16),
          Text(
            text,
            textAlign: TextAlign.center,
            style: Theme.of(context).textTheme.titleMedium,
          ),
        ],
      ),
    );
  }
}
