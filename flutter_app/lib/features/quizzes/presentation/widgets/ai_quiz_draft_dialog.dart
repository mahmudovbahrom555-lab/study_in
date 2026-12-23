import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../../core/localization/l10n.dart';
import '../../../../core/network/error_message.dart';
import '../../domain/entities/quiz.dart';
import '../providers/quizzes_provider.dart';

/// Тест от ИИ по теме или тексту. Возвращает черновик (текст в формате
/// вставки) — окно вставки показывает его для проверки и правки.
class AiQuizDraftDialog extends ConsumerStatefulWidget {
  const AiQuizDraftDialog({
    super.key,
    required this.groupId,
    required this.quizId,
    this.initialSource,
  });

  final String groupId;
  final String quizId;

  /// Тема, подставленная в поле заранее (название нового теста).
  final String? initialSource;

  @override
  ConsumerState<AiQuizDraftDialog> createState() => _AiQuizDraftDialogState();
}

class _AiQuizDraftDialogState extends ConsumerState<AiQuizDraftDialog> {
  static const _counts = [5, 10, 15, 20];
  static const _langs = ['ru', 'uz', 'en'];

  late final _source = TextEditingController(text: widget.initialSource);
  int _count = 10;
  String? _lang;
  AiQuota? _quota;
  String? _error;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    ref
        .read(quizzesRepositoryProvider(widget.groupId))
        .aiQuota()
        .then((q) {
          if (mounted) setState(() => _quota = q);
        })
        .catchError((_) {});
  }

  @override
  void dispose() {
    _source.dispose();
    super.dispose();
  }

  bool get _limitReached {
    final q = _quota;
    return q != null && q.limit > 0 && q.used >= q.limit;
  }

  Future<void> _generate(String lang) async {
    final uiLang = Localizations.localeOf(context).languageCode;
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final draft = await ref
          .read(quizzesRepositoryProvider(widget.groupId))
          .draftWithAi(
            widget.quizId,
            source: _source.text.trim(),
            count: _count,
            lang: lang,
            uiLang: uiLang,
          );
      if (mounted) Navigator.of(context).pop(draft);
    } catch (e) {
      if (mounted) setState(() => _error = userErrorMessage(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final theme = Theme.of(context);
    final lang = _lang ?? _defaultLang(Localizations.localeOf(context));
    final quota = _quota;
    return AlertDialog(
      title: Text(l10n.aiQuizTitle),
      content: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            TextField(
              controller: _source,
              enabled: !_busy,
              minLines: 2,
              maxLines: 8,
              maxLength: 6000,
              decoration: InputDecoration(
                labelText: l10n.aiQuizSourceLabel,
                hintText: l10n.aiQuizSourceHint,
                border: const OutlineInputBorder(),
              ),
              onChanged: (_) => setState(() {}),
            ),
            const SizedBox(height: 8),
            Text(l10n.aiQuizCount, style: theme.textTheme.labelLarge),
            const SizedBox(height: 4),
            SegmentedButton<int>(
              segments: [
                for (final c in _counts)
                  ButtonSegment(value: c, label: Text('$c')),
              ],
              selected: {_count},
              showSelectedIcon: false,
              onSelectionChanged: _busy
                  ? null
                  : (s) => setState(() => _count = s.first),
            ),
            const SizedBox(height: 12),
            Text(l10n.aiQuizLanguage, style: theme.textTheme.labelLarge),
            const SizedBox(height: 4),
            SegmentedButton<String>(
              segments: [
                for (final l in _langs)
                  ButtonSegment(value: l, label: Text(l.toUpperCase())),
              ],
              selected: {lang},
              showSelectedIcon: false,
              onSelectionChanged: _busy
                  ? null
                  : (s) => setState(() => _lang = s.first),
            ),
            const SizedBox(height: 12),
            if (quota != null && quota.limit > 0)
              Text(
                l10n.aiQuizQuota(quota.used, quota.limit),
                style: theme.textTheme.bodySmall,
              ),
            if (_limitReached)
              Text(
                l10n.errAiLimit,
                style: TextStyle(color: theme.colorScheme.error),
              ),
            if (_busy) ...[
              const SizedBox(height: 12),
              const LinearProgressIndicator(),
              const SizedBox(height: 4),
              Text(l10n.aiQuizWorking, style: theme.textTheme.bodySmall),
            ],
            if (_error != null) ...[
              const SizedBox(height: 8),
              Text(_error!, style: TextStyle(color: theme.colorScheme.error)),
            ],
            const SizedBox(height: 8),
            Text(l10n.aiQuizCheckNote, style: theme.textTheme.bodySmall),
          ],
        ),
      ),
      actions: [
        TextButton(
          onPressed: _busy ? null : () => Navigator.of(context).pop(),
          child: Text(l10n.cancel),
        ),
        FilledButton.icon(
          onPressed: _busy || _limitReached || _source.text.trim().isEmpty
              ? null
              : () => _generate(lang),
          icon: const Icon(LucideIcons.sparkles, size: 18),
          label: Text(l10n.aiQuizCreate),
        ),
      ],
    );
  }

  static String _defaultLang(Locale locale) =>
      _langs.contains(locale.languageCode) ? locale.languageCode : 'ru';
}
