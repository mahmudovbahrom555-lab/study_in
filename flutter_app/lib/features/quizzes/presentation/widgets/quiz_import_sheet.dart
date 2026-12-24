import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../../core/localization/l10n.dart';
import '../../../../core/network/error_message.dart';
import '../../../../core/remote_config/remote_config.dart';
import '../../../../core/remote_config/remote_config_provider.dart';
import '../../domain/entities/quiz.dart';
import '../providers/quizzes_provider.dart';
import 'ai_quiz_draft_dialog.dart';

/// Вставка теста текстом: «Проверить» показывает разбор (правильный ответ
/// подсвечен, ошибки отмечены), «Сохранить» дописывает вопросы в тест.
/// Сервер не сохранит тест, пока в разборе есть проблемы.
class QuizImportSheet extends ConsumerStatefulWidget {
  const QuizImportSheet({
    super.key,
    required this.groupId,
    required this.quizId,
    this.aiTopic,
  });

  final String groupId;
  final String quizId;

  /// Задана — окно ИИ открывается сразу, с этой темой (название теста).
  final String? aiTopic;

  @override
  ConsumerState<QuizImportSheet> createState() => _QuizImportSheetState();
}

class _QuizImportSheetState extends ConsumerState<QuizImportSheet> {
  final _text = TextEditingController();
  QuizImport? _preview;
  bool _busy = false;

  /// Отмеченные касанием ответы: номер вопроса → индекс варианта. Они
  /// дописываются в текст строкой ключа [_tapLine] — текст остаётся
  /// единственным черновиком, сервер разбирает его при сохранении.
  final _taps = <int, int>{};
  String? _tapLine;

  static const _letters = 'abcdef'; // ключ понимает буквы a–f

  void _mark(ParsedQuestion q, int option) {
    final number = q.number;
    var text = _text.text;
    if (_tapLine != null && text.endsWith(_tapLine!)) {
      text = text.substring(0, text.length - _tapLine!.length);
    }
    _taps[number] = option;
    final pairs = [
      for (final n in _taps.keys.toList()..sort()) '$n-${_letters[_taps[n]!]}',
    ];
    _tapLine = '\n${context.l10n.quizImportKeyWord}: ${pairs.join(', ')}';
    _text.text = text.trimRight() + _tapLine!;
    unawaited(_run(dryRun: true));
  }

  @override
  void initState() {
    super.initState();
    if (widget.aiTopic case final topic?) {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (mounted) unawaited(_draftWithAi(topic: topic));
      });
    }
  }

  @override
  void dispose() {
    _text.dispose();
    super.dispose();
  }

  /// [publish] — сразу и опубликовать: вопросы проверены в разборе, шаг
  /// «Опубликовать» на странице теста не нужен.
  Future<void> _run({required bool dryRun, bool publish = false}) async {
    final messenger = ScaffoldMessenger.of(context);
    final l10n = context.l10n;
    setState(() => _busy = true);
    try {
      final repo = ref.read(quizzesRepositoryProvider(widget.groupId));
      final res = await repo.importText(
        widget.quizId,
        _text.text,
        dryRun: dryRun,
      );
      if (!mounted) return;
      if (dryRun) {
        setState(() => _preview = res);
      } else {
        if (publish) await repo.publishQuiz(widget.quizId);
        ref.invalidate(
          quizDetailProvider((groupId: widget.groupId, quizId: widget.quizId)),
        );
        // Общий список заданий тоже показывает «Опубликован / Черновик».
        if (publish) {
          unawaited(ref.read(quizzesProvider(widget.groupId).notifier).load());
        }
        if (!mounted) return;
        Navigator.of(context).pop();
        final saved = l10n.quizImportSaved(res.added);
        messenger.showSnackBar(
          SnackBar(
            content: Text(publish ? '$saved. ${l10n.quizPublishedNow}' : saved),
          ),
        );
      }
    } catch (e) {
      messenger.showSnackBar(SnackBar(content: Text(userErrorMessage(e))));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// Черновик от ИИ заменяет текст в поле и сразу проверяется — дальше
  /// репетитор правит и сохраняет его так же, как вставленный вручную.
  Future<void> _draftWithAi({String? topic}) async {
    final draft = await showDialog<AiQuizDraft>(
      context: context,
      barrierDismissible: false,
      builder: (_) => AiQuizDraftDialog(
        groupId: widget.groupId,
        quizId: widget.quizId,
        initialSource: topic,
      ),
    );
    if (draft == null || !mounted) return;
    _text.text = draft.text;
    setState(() => _preview = null);
    await _run(dryRun: true);
  }

  bool _ready(QuizImport p) => !p.hasProblems && p.questions.isNotEmpty;

  String _problem(String code) {
    final l10n = context.l10n;
    return switch (code) {
      'no_correct' => l10n.quizProblemNoCorrect,
      'many_correct' => l10n.quizProblemManyCorrect,
      'few_options' => l10n.quizProblemFewOptions,
      'kind_off' => l10n.quizProblemKindOff,
      _ => l10n.quizProblemTooLong,
    };
  }

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final theme = Theme.of(context);
    final preview = _preview;
    return Padding(
      padding: EdgeInsets.only(
        left: 16,
        right: 16,
        top: 16,
        bottom: MediaQuery.of(context).viewInsets.bottom + 16,
      ),
      child: ListView(
        shrinkWrap: true,
        children: [
          Text(l10n.quizImportTitle, style: theme.textTheme.titleLarge),
          const SizedBox(height: 4),
          // Одна строка: ответы отмечаются нажатием после «Проверить». Правила
          // формата — для тех, кто вставляет с готовыми отметками, — свёрнуты.
          Text(l10n.quizImportLead, style: theme.textTheme.bodyMedium),
          ExpansionTile(
            tilePadding: EdgeInsets.zero,
            childrenPadding: const EdgeInsets.only(bottom: 8),
            expandedCrossAxisAlignment: CrossAxisAlignment.start,
            title: Text(l10n.quizImportMore, style: theme.textTheme.bodySmall),
            children: [
              Text(l10n.quizImportHint, style: theme.textTheme.bodySmall),
              if (ref.watch(remoteConfigProvider).isEnabled(Feature.quizKinds))
                Text(
                  l10n.quizImportHintKinds,
                  style: theme.textTheme.bodySmall,
                ),
              if (ref
                  .watch(remoteConfigProvider)
                  .isEnabled(Feature.quizKindsV2))
                Text(
                  l10n.quizImportHintKindsV2,
                  style: theme.textTheme.bodySmall,
                ),
            ],
          ),
          const SizedBox(height: 4),
          if (ref.watch(remoteConfigProvider).isEnabled(Feature.aiQuizzes)) ...[
            OutlinedButton.icon(
              onPressed: _busy ? null : _draftWithAi,
              icon: const Icon(LucideIcons.sparkles, size: 18),
              label: Text(l10n.aiQuizOpen),
            ),
            const SizedBox(height: 12),
          ],
          Semantics(
            container: true,
            identifier: 'import.text',
            child: TextField(
              controller: _text,
              minLines: 6,
              maxLines: 14,
              decoration: const InputDecoration(
                hintText: '1. She ___ to school.\na) go\nb) *goes\nc) going',
                border: OutlineInputBorder(),
              ),
              onChanged: (_) {
                // Текст правят руками — строкой ключа больше не управляем.
                // setState и без предпросмотра: от текста зависит, включена
                // ли «Проверить».
                setState(() {
                  _taps.clear();
                  _tapLine = null;
                  _preview = null;
                });
              },
            ),
          ),
          const SizedBox(height: 12),
          if (preview == null)
            Semantics(
              container: true,
              identifier: 'import.check',
              child: FilledButton(
                onPressed: _busy || _text.text.trim().isEmpty
                    ? null
                    : () => _run(dryRun: true),
                child: Text(l10n.quizImportCheck),
              ),
            )
          else ...[
            Text(
              l10n.quizImportFound(preview.questions.length),
              style: theme.textTheme.titleMedium,
            ),
            if (preview.questions.any(_tappable))
              Text(l10n.quizImportTapHint, style: theme.textTheme.bodySmall),
            for (final (i, q) in preview.questions.indexed)
              Card(
                margin: const EdgeInsets.symmetric(vertical: 6),
                child: Padding(
                  padding: const EdgeInsets.all(12),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        '${i + 1}. ${q.body}',
                        style: theme.textTheme.titleSmall,
                      ),
                      if (kindLabel(l10n, q.kind) case final label?)
                        Text(label, style: theme.textTheme.labelSmall),
                      for (final (k, o) in q.options.indexed)
                        _OptionRow(
                          text: o.match != null
                              ? '${o.body} = ${o.match}'
                              : o.blank != null
                              ? '${o.body} (${o.blank})'
                              : o.body,
                          correct: o.isCorrect,
                          onTap: _busy || !_tappable(q) || k >= _letters.length
                              ? null
                              : () => _mark(q, k),
                        ),
                      for (final p in q.problems)
                        Text(
                          '⚠ ${_problem(p)}',
                          style: TextStyle(color: theme.colorScheme.error),
                        ),
                    ],
                  ),
                ),
              ),
            const SizedBox(height: 8),
            if (preview.hasProblems)
              Text(
                l10n.quizImportFixFirst,
                style: TextStyle(color: theme.colorScheme.error),
              ),
            Row(
              children: [
                Semantics(
                  container: true,
                  identifier: 'import.save',
                  child: OutlinedButton(
                    onPressed: _busy || !_ready(preview)
                        ? null
                        : () => _run(dryRun: false),
                    child: Text(l10n.save),
                  ),
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: Semantics(
                    container: true,
                    identifier: 'import.savePublish',
                    child: FilledButton(
                      onPressed: _busy || !_ready(preview)
                          ? null
                          : () => _run(dryRun: false, publish: true),
                      child: Text(l10n.quizSavePublish),
                    ),
                  ),
                ),
              ],
            ),
          ],
        ],
      ),
    );
  }
}

/// Правильный вариант отмечается касанием у вопросов «один верный».
bool _tappable(ParsedQuestion q) =>
    q.kind == QuestionKind.single && q.options.length > 1 && q.number > 0;

/// Вариант в предпросмотре; [onTap] — отметить его правильным.
class _OptionRow extends StatelessWidget {
  const _OptionRow({required this.text, required this.correct, this.onTap});

  final String text;
  final bool correct;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final row = Row(
      children: [
        Icon(
          correct ? LucideIcons.circleCheck : LucideIcons.circle,
          size: onTap == null ? 16 : 22,
          color: correct ? Colors.green : Colors.grey,
        ),
        const SizedBox(width: 8),
        Expanded(child: Text(text)),
      ],
    );
    if (onTap == null) return row;
    return Semantics(
      container: true,
      identifier: 'import.option',
      child: InkWell(
        onTap: onTap,
        child: ConstrainedBox(
          constraints: const BoxConstraints(minHeight: 44),
          child: row,
        ),
      ),
    );
  }
}

/// Подпись вида вопроса; у обычного «один верный» — без подписи.
String? kindLabel(AppLocalizations l10n, String kind) => switch (kind) {
  QuestionKind.multiple => l10n.quizKindMultiple,
  QuestionKind.text => l10n.quizKindText,
  QuestionKind.cloze => l10n.quizKindCloze,
  QuestionKind.order => l10n.quizKindOrder,
  QuestionKind.match => l10n.quizKindMatch,
  _ => null,
};
