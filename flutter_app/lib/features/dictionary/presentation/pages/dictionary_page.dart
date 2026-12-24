import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../../core/localization/l10n.dart';
import '../../../../core/network/error_message.dart';
import '../../../../core/widgets/error_view.dart';
import '../../domain/word.dart';
import '../dictionary_providers.dart';
import 'pairs_page.dart';

/// «Мой словарь» — вкладка ученика: свои слова, проверка парами
/// (docs/design/DICTIONARY.md).
class DictionaryPage extends ConsumerStatefulWidget {
  const DictionaryPage({super.key});

  @override
  ConsumerState<DictionaryPage> createState() => _DictionaryPageState();
}

class _DictionaryPageState extends ConsumerState<DictionaryPage> {
  final _word = TextEditingController();
  bool _busy = false;

  @override
  void dispose() {
    _word.dispose();
    super.dispose();
  }

  void _show(String text) =>
      ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(text)));

  /// Слово → переводы от ИИ → одно нажатие сохраняет. ИИ недоступен —
  /// ученик пишет перевод сам.
  Future<void> _add() async {
    final word = _word.text.trim();
    if (word.isEmpty || _busy) return;
    final lang = Localizations.localeOf(context).languageCode;
    setState(() => _busy = true);
    WordLookup? hint;
    try {
      hint = await ref.read(dictionaryApiProvider).lookup(word, lang);
    } catch (_) {
      hint = null;
    }
    if (!mounted) return;
    setState(() => _busy = false);
    final saved = await showModalBottomSheet<bool>(
      context: context,
      isScrollControlled: true,
      builder: (_) => _TranslationSheet(word: word, hint: hint),
    );
    if (saved ?? false) {
      _word.clear();
      ref.invalidate(myWordsProvider);
    }
  }

  Future<void> _delete(DictWord w) async {
    final l10n = context.l10n;
    final ok = await showDialog<bool>(
      context: context,
      builder: (dialog) => AlertDialog(
        content: Text(l10n.dictionaryDeleteConfirm(w.word)),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(dialog, false),
            child: Text(l10n.cancel),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(dialog, true),
            child: Text(l10n.delete),
          ),
        ],
      ),
    );
    if (!(ok ?? false)) return;
    try {
      await ref.read(dictionaryApiProvider).delete(w.id);
      ref.invalidate(myWordsProvider);
    } catch (e) {
      if (mounted) _show(userErrorMessage(e));
    }
  }

  Future<void> _edit(DictWord w) async {
    final changed = await showDialog<bool>(
      context: context,
      builder: (_) => _EditDialog(word: w),
    );
    if (changed ?? false) ref.invalidate(myWordsProvider);
  }

  Future<void> _check() async {
    await Navigator.of(
      context,
    ).push(MaterialPageRoute<void>(builder: (_) => const PairsPage()));
    ref.invalidate(myWordsProvider);
  }

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final words = ref.watch(myWordsProvider);
    return Scaffold(
      appBar: AppBar(title: Text(l10n.dictionaryTitle)),
      body: Column(
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(16, 8, 16, 8),
            child: Row(
              children: [
                Expanded(
                  child: Semantics(
                    container: true,
                    identifier: 'dictionary.word',
                    child: TextField(
                      controller: _word,
                      enabled: !_busy,
                      textInputAction: TextInputAction.done,
                      onSubmitted: (_) => _add(),
                      decoration: InputDecoration(
                        hintText: l10n.dictionaryNewWord,
                        border: const OutlineInputBorder(),
                      ),
                    ),
                  ),
                ),
                const SizedBox(width: 8),
                Semantics(
                  container: true,
                  identifier: 'dictionary.add',
                  child: IconButton.filled(
                    tooltip: l10n.dictionaryAdd,
                    onPressed: _busy ? null : _add,
                    icon: _busy
                        ? const SizedBox.square(
                            dimension: 20,
                            child: CircularProgressIndicator(strokeWidth: 2),
                          )
                        : const Icon(LucideIcons.plus),
                  ),
                ),
              ],
            ),
          ),
          Expanded(
            child: words.when(
              loading: () => const Center(child: CircularProgressIndicator()),
              error: (e, _) => ErrorView(
                error: e,
                onRetry: () => ref.invalidate(myWordsProvider),
              ),
              data: (ws) => ws.isEmpty
                  ? Center(
                      child: Padding(
                        padding: const EdgeInsets.all(32),
                        child: Text(
                          l10n.dictionaryEmpty,
                          textAlign: TextAlign.center,
                        ),
                      ),
                    )
                  : _WordList(
                      words: ws,
                      onCheck: _check,
                      onEdit: _edit,
                      onDelete: _delete,
                    ),
            ),
          ),
        ],
      ),
    );
  }
}

class _WordList extends StatelessWidget {
  const _WordList({
    required this.words,
    required this.onCheck,
    required this.onEdit,
    required this.onDelete,
  });

  final List<DictWord> words;
  final VoidCallback onCheck;
  final ValueChanged<DictWord> onEdit;
  final ValueChanged<DictWord> onDelete;

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final learned = words.where((w) => w.learned).length;
    return ListView(
      padding: const EdgeInsets.only(bottom: 24),
      children: [
        Padding(
          padding: const EdgeInsets.symmetric(horizontal: 16),
          child: Text(
            l10n.dictionarySummary(words.length, learned),
            style: Theme.of(context).textTheme.bodySmall,
          ),
        ),
        Padding(
          padding: const EdgeInsets.all(16),
          child: Semantics(
            container: true,
            identifier: 'dictionary.check',
            child: FilledButton.icon(
              icon: const Icon(LucideIcons.puzzle, size: 18),
              label: Text(
                words.length < 2
                    ? l10n.dictionaryNeedTwo
                    : l10n.dictionaryCheck,
              ),
              onPressed: words.length < 2 ? null : onCheck,
            ),
          ),
        ),
        for (final w in words)
          ListTile(
            key: ValueKey(w.id),
            title: Text(w.word),
            subtitle: Text(w.translation),
            trailing: _Percent(word: w),
            onTap: () => showModalBottomSheet<void>(
              context: context,
              builder: (sheet) => _WordSheet(
                word: w,
                onEdit: () {
                  Navigator.pop(sheet);
                  onEdit(w);
                },
                onDelete: () {
                  Navigator.pop(sheet);
                  onDelete(w);
                },
              ),
            ),
          ),
      ],
    );
  }
}

/// Слово целиком: перевод, процент и удаление.
class _WordSheet extends StatelessWidget {
  const _WordSheet({
    required this.word,
    required this.onEdit,
    required this.onDelete,
  });

  final DictWord word;
  final VoidCallback onEdit;
  final VoidCallback onDelete;

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final theme = Theme.of(context);
    return SafeArea(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(word.word, style: theme.textTheme.headlineSmall),
            const SizedBox(height: 4),
            Text(word.translation, style: theme.textTheme.titleMedium),
            const SizedBox(height: 8),
            Text(word.learned ? l10n.dictionaryLearned : '${word.percent}%'),
            const SizedBox(height: 16),
            Row(
              children: [
                Semantics(
                  container: true,
                  identifier: 'dictionary.edit',
                  child: TextButton.icon(
                    icon: const Icon(LucideIcons.pencil, size: 18),
                    label: Text(l10n.edit),
                    onPressed: onEdit,
                  ),
                ),
                TextButton.icon(
                  style: TextButton.styleFrom(
                    foregroundColor: theme.colorScheme.error,
                  ),
                  icon: const Icon(LucideIcons.trash2, size: 18),
                  label: Text(l10n.delete),
                  onPressed: onDelete,
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

/// Кольцо процента слова; выученное — галочка.
class _Percent extends StatelessWidget {
  const _Percent({required this.word});

  final DictWord word;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    if (word.learned) {
      return Semantics(
        label: context.l10n.dictionaryLearned,
        child: const Icon(LucideIcons.circleCheck, color: Colors.green),
      );
    }
    return SizedBox.square(
      dimension: 40,
      child: Stack(
        alignment: Alignment.center,
        children: [
          CircularProgressIndicator(
            value: word.percent / 100,
            strokeWidth: 3,
            backgroundColor: scheme.surfaceContainerHighest,
          ),
          Text(
            '${word.percent}%',
            style: Theme.of(context).textTheme.labelSmall,
          ),
        ],
      ),
    );
  }
}

/// Выбор перевода: варианты ИИ — одно нажатие сохраняет; или свой.
class _TranslationSheet extends ConsumerStatefulWidget {
  const _TranslationSheet({required this.word, required this.hint});

  final String word;
  final WordLookup? hint;

  @override
  ConsumerState<_TranslationSheet> createState() => _TranslationSheetState();
}

class _TranslationSheetState extends ConsumerState<_TranslationSheet> {
  final _own = TextEditingController();
  bool _busy = false;

  @override
  void dispose() {
    _own.dispose();
    super.dispose();
  }

  Future<void> _save(String translation) async {
    final t = translation.trim();
    if (t.isEmpty || _busy) return;
    final navigator = Navigator.of(context);
    final messenger = ScaffoldMessenger.of(context);
    setState(() => _busy = true);
    try {
      await ref
          .read(dictionaryApiProvider)
          .add(widget.word, t, widget.hint?.decoys ?? const []);
      navigator.pop(true);
    } catch (e) {
      messenger.showSnackBar(SnackBar(content: Text(userErrorMessage(e))));
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final theme = Theme.of(context);
    final options = widget.hint?.translations ?? const <String>[];
    return Padding(
      padding: EdgeInsets.fromLTRB(
        16,
        16,
        16,
        16 + MediaQuery.viewInsetsOf(context).bottom,
      ),
      child: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(widget.word, style: theme.textTheme.headlineSmall),
            const SizedBox(height: 12),
            if (options.isNotEmpty) ...[
              Text(
                l10n.dictionaryPickTranslation,
                style: theme.textTheme.bodySmall,
              ),
              const SizedBox(height: 8),
              Wrap(
                spacing: 8,
                runSpacing: 8,
                children: [
                  for (final o in options)
                    ActionChip(
                      label: Text(o),
                      onPressed: _busy ? null : () => _save(o),
                    ),
                ],
              ),
              const SizedBox(height: 16),
            ],
            Semantics(
              container: true,
              identifier: 'dictionary.translation',
              child: TextField(
                controller: _own,
                autofocus: options.isEmpty,
                enabled: !_busy,
                textInputAction: TextInputAction.done,
                onSubmitted: _save,
                decoration: InputDecoration(
                  labelText: options.isEmpty
                      ? l10n.dictionaryTypeTranslation
                      : l10n.dictionaryOwnTranslation,
                  border: const OutlineInputBorder(),
                  suffixIcon: IconButton(
                    tooltip: l10n.save,
                    icon: const Icon(LucideIcons.check),
                    onPressed: _busy ? null : () => _save(_own.text),
                  ),
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// Исправить своё слово или перевод (общая база не меняется).
class _EditDialog extends ConsumerStatefulWidget {
  const _EditDialog({required this.word});

  final DictWord word;

  @override
  ConsumerState<_EditDialog> createState() => _EditDialogState();
}

class _EditDialogState extends ConsumerState<_EditDialog> {
  late final _word = TextEditingController(text: widget.word.word);
  late final _translation = TextEditingController(
    text: widget.word.translation,
  );
  bool _busy = false;

  @override
  void dispose() {
    _word.dispose();
    _translation.dispose();
    super.dispose();
  }

  bool get _ready =>
      _word.text.trim().isNotEmpty && _translation.text.trim().isNotEmpty;

  Future<void> _save() async {
    final navigator = Navigator.of(context);
    final messenger = ScaffoldMessenger.of(context);
    setState(() => _busy = true);
    try {
      await ref
          .read(dictionaryApiProvider)
          .edit(widget.word.id, _word.text.trim(), _translation.text.trim());
      navigator.pop(true);
    } catch (e) {
      messenger.showSnackBar(SnackBar(content: Text(userErrorMessage(e))));
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    return AlertDialog(
      title: Text(l10n.edit),
      content: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            TextField(
              controller: _word,
              decoration: InputDecoration(labelText: l10n.dictionaryWordLabel),
              onChanged: (_) => setState(() {}),
            ),
            const SizedBox(height: 8),
            Semantics(
              container: true,
              identifier: 'dictionary.editTranslation',
              child: TextField(
                controller: _translation,
                autofocus: true,
                decoration: InputDecoration(
                  labelText: l10n.dictionaryTranslationLabel,
                ),
                onChanged: (_) => setState(() {}),
              ),
            ),
            const SizedBox(height: 8),
            Text(
              l10n.dictionaryEditResets,
              style: Theme.of(context).textTheme.bodySmall,
            ),
          ],
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(context),
          child: Text(l10n.cancel),
        ),
        FilledButton(
          onPressed: _busy || !_ready ? null : _save,
          child: Text(l10n.save),
        ),
      ],
    );
  }
}
