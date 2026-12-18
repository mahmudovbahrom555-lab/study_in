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
  });

  final String groupId;
  final String quizId;

  @override
  ConsumerState<QuizImportSheet> createState() => _QuizImportSheetState();
}

class _QuizImportSheetState extends ConsumerState<QuizImportSheet> {
  final _text = TextEditingController();
  QuizImport? _preview;
  bool _busy = false;

  @override
  void dispose() {
    _text.dispose();
    super.dispose();
  }

  Future<void> _run({required bool dryRun}) async {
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
        ref.invalidate(
          quizDetailProvider((groupId: widget.groupId, quizId: widget.quizId)),
        );
        Navigator.of(context).pop();
        messenger.showSnackBar(
          SnackBar(content: Text(l10n.quizImportSaved(res.added))),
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
  Future<void> _draftWithAi() async {
    final draft = await showDialog<AiQuizDraft>(
      context: context,
      barrierDismissible: false,
      builder: (_) =>
          AiQuizDraftDialog(groupId: widget.groupId, quizId: widget.quizId),
    );
    if (draft == null || !mounted) return;
    _text.text = draft.text;
    setState(() => _preview = null);
    await _run(dryRun: true);
  }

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
          Text(l10n.quizImportHint, style: theme.textTheme.bodySmall),
          if (ref.watch(remoteConfigProvider).isEnabled(Feature.quizKinds))
            Text(l10n.quizImportHintKinds, style: theme.textTheme.bodySmall),
          if (ref.watch(remoteConfigProvider).isEnabled(Feature.quizKindsV2))
            Text(l10n.quizImportHintKindsV2, style: theme.textTheme.bodySmall),
          const SizedBox(height: 12),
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
                if (_preview != null) setState(() => _preview = null);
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
                      for (final o in q.options)
                        Row(
                          children: [
                            Icon(
                              o.isCorrect
                                  ? LucideIcons.circleCheck
                                  : LucideIcons.circle,
                              size: 16,
                              color: o.isCorrect ? Colors.green : Colors.grey,
                            ),
                            const SizedBox(width: 6),
                            Expanded(
                              child: Text(
                                o.match != null
                                    ? '${o.body} = ${o.match}'
                                    : o.blank != null
                                    ? '${o.body} (${o.blank})'
                                    : o.body,
                              ),
                            ),
                          ],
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
            Semantics(
              container: true,
              identifier: 'import.save',
              child: FilledButton(
                onPressed:
                    _busy || preview.hasProblems || preview.questions.isEmpty
                    ? null
                    : () => _run(dryRun: false),
                child: Text(l10n.save),
              ),
            ),
          ],
        ],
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
