import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../domain/entities/quiz.dart';
import '../../../ai/presentation/providers/ai_insights_provider.dart';
import '../providers/quizzes_provider.dart';
import '../widgets/quiz_countdown.dart';
import '../widgets/quiz_audio_player.dart';
import 'quiz_result_page.dart';
import '../../../../core/localization/l10n.dart';
import '../../../../core/network/error_message.dart';

class QuizAttemptPage extends ConsumerStatefulWidget {
  const QuizAttemptPage({
    super.key,
    required this.groupId,
    required this.quizId,
  });

  final String groupId;
  final String quizId;

  @override
  ConsumerState<QuizAttemptPage> createState() => _QuizAttemptPageState();
}

class _QuizAttemptPageState extends ConsumerState<QuizAttemptPage> {
  Quiz? _quiz;
  bool _loadingQuiz = true;
  bool _started = false;
  bool _starting = false;

  @override
  void initState() {
    super.initState();
    _loadQuiz();
  }

  Future<void> _loadQuiz() async {
    final repo = ref.read(quizzesRepositoryProvider(widget.groupId));
    try {
      final q = await repo.getQuiz(widget.quizId);
      if (mounted) {
        setState(() {
          _quiz = q;
          _loadingQuiz = false;
        });
      }
    } catch (_) {
      if (mounted) setState(() => _loadingQuiz = false);
    }
  }

  /// Двойное нажатие тратило бы две попытки, неудача (попытки кончились)
  /// раньше молча открывала вопросы без попытки.
  Future<void> _startAttempt() async {
    if (_starting) return; // второе нажатие в том же кадре, до перерисовки
    setState(() => _starting = true);
    final provider = attemptProviderFamily(widget.groupId);
    await ref.read(provider.notifier).start(widget.quizId);
    if (!mounted) return;
    final s = ref.read(provider);
    setState(() {
      _starting = false;
      _started = s.attempt != null;
    });
    if (s.attempt == null) {
      final text = s.error ?? context.l10n.errGeneric;
      ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(text)));
    }
  }

  Future<void> _submit() async {
    final provider = attemptProviderFamily(widget.groupId);
    // Время вышло в ту же секунду, когда нажали «Сдать», — второй раз не шлём.
    if (ref.read(provider).isSubmitting) return;
    final result = await ref.read(provider.notifier).submit(widget.quizId);
    if (result != null && mounted) {
      ref.invalidate(gamificationProvider); // очки за верные ответы
      await Navigator.of(context).push(
        MaterialPageRoute<void>(builder: (_) => QuizResultPage(result: result)),
      );
      if (mounted) Navigator.of(context).pop();
    }
  }

  /// Лимит времени вышел — сдаём то, что есть, и говорим почему.
  void _timeUp() {
    ScaffoldMessenger.of(
      context,
    ).showSnackBar(SnackBar(content: Text(context.l10n.quizTimeUp)));
    _submit();
  }

  @override
  Widget build(BuildContext context) {
    // Держим попытку живой с первого кадра: провайдер autoDispose, и без
    // слушателя он уничтожался, пока сервер создавал попытку, — «Начать»
    // не срабатывал, а попытка на сервере тратилась.
    ref.watch(attemptProviderFamily(widget.groupId));
    if (_loadingQuiz) {
      return const Scaffold(body: Center(child: CircularProgressIndicator()));
    }
    if (_quiz == null) {
      return Scaffold(
        appBar: AppBar(title: Text(context.l10n.quiz)),
        body: Center(child: Text(context.l10n.quizNotFound)),
      );
    }

    if (!_started) {
      return _StartScreen(
        quiz: _quiz!,
        onStart: _starting ? null : _startAttempt,
      );
    }

    if (_quiz!.instantFeedback) {
      return _InstantAttempt(
        quiz: _quiz!,
        groupId: widget.groupId,
        onSubmit: _submit,
        onTimeUp: _timeUp,
      );
    }
    return _AttemptScreen(
      quiz: _quiz!,
      groupId: widget.groupId,
      onSubmit: _submit,
      onTimeUp: _timeUp,
    );
  }
}

class _StartScreen extends StatelessWidget {
  const _StartScreen({required this.quiz, required this.onStart});

  final Quiz quiz;
  final VoidCallback? onStart;

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: Text(quiz.title)),
      body: Padding(
        padding: const EdgeInsets.all(24),
        child: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(
              quiz.title,
              style: Theme.of(context).textTheme.headlineMedium,
              textAlign: TextAlign.center,
            ),
            if (quiz.description != null) ...[
              const SizedBox(height: 12),
              Text(quiz.description!, textAlign: TextAlign.center),
            ],
            const SizedBox(height: 24),
            if (quiz.timeLimit != null)
              _InfoRow(
                icon: LucideIcons.timer,
                label: context.l10n.timeLimitMinutes(quiz.timeLimit!),
              ),
            _InfoRow(
              icon: LucideIcons.clipboardCheck,
              label: context.l10n.questionsCount(quiz.questions.length),
            ),
            _InfoRow(
              icon: LucideIcons.repeat,
              label: context.l10n.attemptsCount(quiz.maxAttempts),
            ),
            const SizedBox(height: 40),
            Semantics(
              container: true,
              identifier: 'attempt.start',
              child: FilledButton.icon(
                icon: const Icon(LucideIcons.play),
                label: Text(context.l10n.start),
                onPressed: onStart,
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _InfoRow extends StatelessWidget {
  const _InfoRow({required this.icon, required this.label});

  final IconData icon;
  final String label;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 6),
      child: Row(
        children: [
          Icon(icon, size: 20, color: Theme.of(context).colorScheme.primary),
          const SizedBox(width: 12),
          Text(label),
        ],
      ),
    );
  }
}

class _AttemptScreen extends ConsumerWidget {
  const _AttemptScreen({
    required this.quiz,
    required this.groupId,
    required this.onSubmit,
    required this.onTimeUp,
  });

  final Quiz quiz;
  final String groupId;
  final VoidCallback onSubmit;
  final VoidCallback onTimeUp;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final state = ref.watch(attemptProviderFamily(groupId));
    final audio = quiz.audioUrl;
    final answered = state.answers.length;
    final total = quiz.questions.length;

    return Scaffold(
      appBar: AppBar(
        title: Text(quiz.title),
        actions: [
          if (state.attempt?.secondsLeft case final left?)
            QuizCountdown(seconds: left, onTimeUp: onTimeUp),
        ],
        bottom: PreferredSize(
          preferredSize: const Size.fromHeight(4),
          child: LinearProgressIndicator(
            value: total == 0 ? 0 : answered / total,
          ),
        ),
      ),
      body: ListView.builder(
        padding: const EdgeInsets.all(16),
        // Запись к тесту (аудирование) — над вопросами.
        itemCount: quiz.questions.length + (audio == null ? 0 : 1),
        itemBuilder: (_, row) {
          if (audio != null && row == 0) {
            return QuizAudioPlayer(key: ValueKey(audio), url: audio);
          }
          final i = audio == null ? row : row - 1;
          final q = quiz.questions[i];
          return _QuestionCard(
            index: i + 1,
            question: q,
            answer: state.answers[q.id],
            onAnswer: (value) => ref
                .read(attemptProviderFamily(groupId).notifier)
                .setAnswer(q.id, value),
          );
        },
      ),
      bottomNavigationBar: SafeArea(
        child: Padding(
          padding: const EdgeInsets.all(16),
          child: FilledButton(
            onPressed: state.isSubmitting ? null : onSubmit,
            child: state.isSubmitting
                ? const SizedBox(
                    height: 20,
                    width: 20,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  )
                : Text(context.l10n.submitProgress(answered, total)),
          ),
        ),
      ),
    );
  }
}

class _QuestionCard extends StatelessWidget {
  const _QuestionCard({
    super.key,
    required this.index,
    required this.question,
    required this.answer,
    required this.onAnswer,
  });

  final int index;
  final Question question;

  /// id варианта, id через запятую или вписанный текст (как уйдёт на сервер).
  final String? answer;
  final void Function(String value) onAnswer;

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final theme = Theme.of(context);
    final hint = switch (question.kind) {
      QuestionKind.multiple => l10n.quizHintMultiple,
      QuestionKind.text => l10n.quizHintText,
      QuestionKind.cloze => l10n.quizHintCloze,
      QuestionKind.order => l10n.quizHintOrder,
      QuestionKind.match => l10n.quizHintMatch,
      _ => null,
    };
    final body = question.displayBody;
    return Card(
      margin: const EdgeInsets.only(bottom: 16),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('$index. $body', style: theme.textTheme.titleMedium),
            if (hint != null)
              Padding(
                padding: const EdgeInsets.only(top: 4),
                child: Text(hint, style: theme.textTheme.bodySmall),
              ),
            const SizedBox(height: 12),
            switch (question.kind) {
              QuestionKind.text => TextFormField(
                initialValue: answer,
                textInputAction: TextInputAction.done,
                decoration: InputDecoration(
                  hintText: l10n.quizTextAnswerHint,
                  border: const OutlineInputBorder(),
                ),
                onChanged: onAnswer,
              ),
              QuestionKind.cloze => _ClozeInputs(
                blanks: question.blanks,
                answer: answer,
                onChanged: onAnswer,
              ),
              QuestionKind.order => _OrderBuilder(
                options: question.options,
                answer: answer,
                onChanged: onAnswer,
              ),
              QuestionKind.match => _MatchPicker(
                options: question.options,
                matches: question.matches,
                answer: answer,
                onChanged: onAnswer,
              ),
              QuestionKind.multiple => _MultipleChoice(
                options: question.options,
                selected: {...?answer?.split(',')}..remove(''),
                onChanged: (ids) => onAnswer(ids.join(',')),
              ),
              _ => RadioGroup<String>(
                groupValue: answer,
                onChanged: (optionId) {
                  if (optionId != null) onAnswer(optionId);
                },
                child: Column(
                  children: [
                    for (final option in question.options)
                      RadioListTile<String>(
                        value: option.id,
                        title: Text(option.body),
                        contentPadding: EdgeInsets.zero,
                      ),
                  ],
                ),
              ),
            },
          ],
        ),
      ),
    );
  }
}

/// «Несколько верных»: галочки, ответ — набор id.
class _MultipleChoice extends StatelessWidget {
  const _MultipleChoice({
    required this.options,
    required this.selected,
    required this.onChanged,
  });

  final List<Option> options;
  final Set<String> selected;
  final void Function(Set<String> ids) onChanged;

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        for (final option in options)
          CheckboxListTile(
            value: selected.contains(option.id),
            title: Text(option.body),
            contentPadding: EdgeInsets.zero,
            controlAffinity: ListTileControlAffinity.leading,
            onChanged: (on) => onChanged(
              on == true
                  ? {...selected, option.id}
                  : ({...selected}..remove(option.id)),
            ),
          ),
      ],
    );
  }
}

/// Пропуски в тексте: поле на каждый номер; ответ — JSON-массив по порядку.
class _ClozeInputs extends StatelessWidget {
  const _ClozeInputs({
    required this.blanks,
    required this.answer,
    required this.onChanged,
  });

  final int blanks;
  final String? answer;
  final void Function(String value) onChanged;

  List<String> get _values {
    final out = List.filled(blanks, '');
    try {
      final saved = jsonDecode(answer ?? '[]') as List<dynamic>;
      for (var i = 0; i < blanks && i < saved.length; i++) {
        out[i] = saved[i] as String;
      }
    } catch (_) {}
    return out;
  }

  @override
  Widget build(BuildContext context) {
    final values = _values;
    return Column(
      children: [
        for (var i = 0; i < blanks; i++)
          Padding(
            padding: const EdgeInsets.only(bottom: 8),
            child: TextFormField(
              initialValue: values[i],
              textInputAction: i == blanks - 1
                  ? TextInputAction.done
                  : TextInputAction.next,
              decoration: InputDecoration(
                prefixText: '(${i + 1})  ',
                border: const OutlineInputBorder(),
                isDense: true,
              ),
              onChanged: (v) {
                final next = _values..[i] = v;
                // Все поля пустые — вопрос снова без ответа.
                onChanged(
                  next.every((x) => x.trim().isEmpty) ? '' : jsonEncode(next),
                );
              },
            ),
          ),
      ],
    );
  }
}

/// Соберите предложение: нажимаете слова по порядку, нажатие на слово в
/// предложении возвращает его назад. Ответ — id через запятую.
class _OrderBuilder extends StatelessWidget {
  const _OrderBuilder({
    required this.options,
    required this.answer,
    required this.onChanged,
  });

  final List<Option> options;
  final String? answer;
  final void Function(String value) onChanged;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final chosen = [
      for (final id in (answer ?? '').split(','))
        if (options.any((o) => o.id == id)) id,
    ];
    final byId = {for (final o in options) o.id: o};
    final left = options.where((o) => !chosen.contains(o.id)).toList();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Container(
          constraints: const BoxConstraints(minHeight: 52),
          padding: const EdgeInsets.all(8),
          decoration: BoxDecoration(
            border: Border.all(color: theme.colorScheme.outline),
            borderRadius: BorderRadius.circular(8),
          ),
          child: Wrap(
            spacing: 6,
            runSpacing: 6,
            children: [
              for (final id in chosen)
                InputChip(
                  label: Text(byId[id]!.body),
                  onPressed: () =>
                      onChanged((List.of(chosen)..remove(id)).join(',')),
                ),
            ],
          ),
        ),
        const SizedBox(height: 10),
        Wrap(
          spacing: 6,
          runSpacing: 6,
          children: [
            for (final o in left)
              ActionChip(
                label: Text(o.body),
                onPressed: () => onChanged([...chosen, o.id].join(',')),
              ),
          ],
        ),
      ],
    );
  }
}

/// Соедините пары: к каждому слову слева выбираете пару из списка.
/// Ответ — JSON {id слова: выбранная пара}.
class _MatchPicker extends StatelessWidget {
  const _MatchPicker({
    required this.options,
    required this.matches,
    required this.answer,
    required this.onChanged,
  });

  final List<Option> options;
  final List<String> matches;
  final String? answer;
  final void Function(String value) onChanged;

  Map<String, String> get _picks {
    try {
      return Map<String, String>.from(
        jsonDecode(answer ?? '{}') as Map<String, dynamic>,
      );
    } catch (_) {
      return {};
    }
  }

  @override
  Widget build(BuildContext context) {
    final picks = _picks;
    return Column(
      children: [
        for (final o in options)
          Padding(
            padding: const EdgeInsets.only(bottom: 6),
            child: Row(
              children: [
                Expanded(child: Text(o.body)),
                const SizedBox(width: 8),
                Expanded(
                  child: DropdownButton<String>(
                    isExpanded: true,
                    value: picks[o.id],
                    hint: const Text('—'),
                    items: [
                      for (final m in matches)
                        DropdownMenuItem(value: m, child: Text(m)),
                    ],
                    onChanged: (v) {
                      if (v == null) return;
                      onChanged(jsonEncode({...picks, o.id: v}));
                    },
                  ),
                ),
              ],
            ),
          ),
      ],
    );
  }
}

/// «Ответ сразу» (как в Duolingo): один вопрос на экране → «Проверить» →
/// верно ли, правильный ответ и пояснение → «Дальше». Проверенный ответ
/// фиксируется на сервере, поэтому после проверки поле ответа закрыто.
class _InstantAttempt extends ConsumerStatefulWidget {
  const _InstantAttempt({
    required this.quiz,
    required this.groupId,
    required this.onSubmit,
    required this.onTimeUp,
  });

  final Quiz quiz;
  final String groupId;
  final VoidCallback onSubmit;
  final VoidCallback onTimeUp;

  @override
  ConsumerState<_InstantAttempt> createState() => _InstantAttemptState();
}

class _InstantAttemptState extends ConsumerState<_InstantAttempt> {
  int _index = 0;
  QuestionResult? _feedback;
  bool _checking = false;

  Future<void> _check(String attemptId, Question q, String answer) async {
    setState(() => _checking = true);
    try {
      final r = await ref
          .read(quizzesRepositoryProvider(widget.groupId))
          .checkAnswer(
            quizId: widget.quiz.id,
            attemptId: attemptId,
            questionId: q.id,
            answer: answer,
          );
      if (mounted) setState(() => _feedback = r);
    } catch (e) {
      if (!mounted) return;
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text(userErrorMessage(e))));
    } finally {
      if (mounted) setState(() => _checking = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final state = ref.watch(attemptProviderFamily(widget.groupId));
    final questions = widget.quiz.questions;
    final q = questions[_index];
    final answer = state.answers[q.id];
    final feedback = _feedback;
    final last = _index == questions.length - 1;
    final done = _index + (feedback == null ? 0 : 1);

    final Widget button;
    if (feedback == null) {
      button = Semantics(
        // Свой ключ: на этом месте по очереди три кнопки, без ключа Flutter
        // переиспользует элемент, и метка для тестов остаётся прежней.
        key: const ValueKey('attempt.check'),
        container: true,
        identifier: 'attempt.check',
        child: FilledButton(
          onPressed: _checking || answer == null || state.attempt == null
              ? null
              : () => _check(state.attempt!.id, q, answer),
          child: Text(l10n.quizCheck),
        ),
      );
    } else if (last) {
      button = Semantics(
        key: const ValueKey('attempt.finish'),
        container: true,
        identifier: 'attempt.finish',
        child: FilledButton(
          onPressed: state.isSubmitting ? null : widget.onSubmit,
          child: Text(l10n.quizFinish),
        ),
      );
    } else {
      button = Semantics(
        key: const ValueKey('attempt.next'),
        container: true,
        identifier: 'attempt.next',
        child: FilledButton(
          onPressed: () => setState(() {
            _index++;
            _feedback = null;
          }),
          child: Text(l10n.quizNext),
        ),
      );
    }

    return Scaffold(
      appBar: AppBar(
        title: Text(widget.quiz.title),
        actions: [
          if (state.attempt?.secondsLeft case final left?)
            QuizCountdown(seconds: left, onTimeUp: widget.onTimeUp),
        ],
        bottom: PreferredSize(
          preferredSize: const Size.fromHeight(4),
          child: LinearProgressIndicator(value: done / questions.length),
        ),
      ),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          if (widget.quiz.audioUrl case final audio?)
            QuizAudioPlayer(key: ValueKey(audio), url: audio),
          // После проверки ответ не поменять — сервер его уже зафиксировал.
          AbsorbPointer(
            absorbing: feedback != null,
            child: _QuestionCard(
              key: ValueKey(q.id),
              index: _index + 1,
              question: q,
              answer: answer,
              onAnswer: (v) => ref
                  .read(attemptProviderFamily(widget.groupId).notifier)
                  .setAnswer(q.id, v),
            ),
          ),
          if (feedback != null) _FeedbackBanner(result: feedback),
        ],
      ),
      bottomNavigationBar: SafeArea(
        child: Padding(padding: const EdgeInsets.all(16), child: button),
      ),
    );
  }
}

class _FeedbackBanner extends StatelessWidget {
  const _FeedbackBanner({required this.result});

  final QuestionResult result;

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final theme = Theme.of(context);
    final ok = result.isCorrect;
    final partial = !ok && result.earned > 0;
    final color = ok
        ? Colors.green
        : partial
        ? Colors.orange
        : theme.colorScheme.error;
    final explanation = result.explanation;
    return Container(
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.12),
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: color),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Icon(
                ok ? LucideIcons.circleCheck : LucideIcons.circleX,
                color: color,
              ),
              const SizedBox(width: 8),
              Text(
                ok
                    ? l10n.quizRight
                    : partial
                    ? l10n.quizPartly(result.earned, result.points)
                    : result.almost
                    ? l10n.quizAlmost
                    : l10n.quizWrong,
                style: theme.textTheme.titleMedium?.copyWith(color: color),
              ),
            ],
          ),
          if (!ok) ...[
            const SizedBox(height: 6),
            Text(l10n.quizCorrectAnswer(result.correctBody)),
          ],
          if (explanation != null && explanation.isNotEmpty) ...[
            const SizedBox(height: 6),
            Text(explanation, style: theme.textTheme.bodySmall),
          ],
        ],
      ),
    );
  }
}
