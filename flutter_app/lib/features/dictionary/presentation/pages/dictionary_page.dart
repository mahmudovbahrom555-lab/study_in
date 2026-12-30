import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../../core/localization/l10n.dart';
import '../../../../core/network/error_message.dart';
import '../../../../core/widgets/error_view.dart';
import '../../domain/translation_check.dart';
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

  @override
  void dispose() {
    _word.dispose();
    super.dispose();
  }

  void _show(String text) =>
      ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(text)));

  /// Слово → ученик сам пишет перевод; сверка с общей базой (или ИИ) —
  /// при сохранении; «Не знаю — подсказать» показывает варианты сразу.
  Future<void> _add() async {
    final word = _word.text.trim();
    if (word.isEmpty) return;
    _dropFocus();
    final message = await showModalBottomSheet<String>(
      context: context,
      isScrollControlled: true,
      useSafeArea: true,
      builder: (_) => _TranslationSheet(word: word),
    );
    if (message == null) return;
    _word.clear();
    ref.invalidate(myWordsProvider);
    if (mounted) _show(message);
  }

  /// Окно закрылось — Flutter возвращает фокус полю, где он был при открытии:
  /// снимаем заранее, чтобы клавиатура не выскакивала сама.
  void _dropFocus() => FocusManager.instance.primaryFocus?.unfocus();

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
    _dropFocus();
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
                    onPressed: _add,
                    icon: const Icon(LucideIcons.plus),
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
            onTap: () {
              // Иначе после карточки фокус вернётся в поле слова.
              FocusManager.instance.primaryFocus?.unfocus();
              showModalBottomSheet<void>(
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
              );
            },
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

/// Перевод нового слова: ученик пишет сам (так лучше запоминается), при
/// сохранении перевод сверяется с общей базой — опечатку и другой смысл видно
/// сразу. «Не знаю — подсказать» — варианты без попытки.
class _TranslationSheet extends ConsumerStatefulWidget {
  const _TranslationSheet({required this.word});

  final String word;

  @override
  ConsumerState<_TranslationSheet> createState() => _TranslationSheetState();
}

class _TranslationSheetState extends ConsumerState<_TranslationSheet> {
  final _own = TextEditingController();
  bool _busy = false;

  /// Переводы из базы/ИИ; null — ещё не спрашивали или недоступны.
  WordLookup? _known;
  Object? _lookupError;
  bool _asked = false;

  /// Что показать под полем: подсказка, «возможно…» или «обычно…».
  ({String title, List<String> options, String? mine})? _offer;

  @override
  void dispose() {
    _own.dispose();
    super.dispose();
  }

  Future<WordLookup?> _lookup() async {
    if (_asked) return _known;
    final lang = Localizations.localeOf(context).languageCode;
    try {
      _known = await ref.read(dictionaryApiProvider).lookup(widget.word, lang);
    } catch (e) {
      _known = null; // ИИ выключен, лимит, нет сети — сохраняем как есть
      _lookupError = e;
    }
    _asked = true;
    return _known;
  }

  Future<void> _hint() async {
    setState(() => _busy = true);
    final known = await _lookup();
    if (!mounted) return;
    // Подсказать нечего — сказать почему, а не молчать.
    if (known == null || known.translations.isEmpty) {
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(
            _lookupError == null
                ? context.l10n.errNoTranslation
                : userErrorMessage(_lookupError!),
          ),
        ),
      );
    }
    setState(() {
      _busy = false;
      if (known != null && known.translations.isNotEmpty) {
        _offer = (
          title: context.l10n.dictionaryPickTranslation,
          options: known.translations,
          mine: null,
        );
      }
    });
  }

  /// «Сохранить»: верно — сразу; опечатка или другой перевод — предложить.
  Future<void> _check() async {
    final mine = _own.text.trim();
    if (mine.isEmpty || _busy) return;
    final l10n = context.l10n;
    setState(() => _busy = true);
    final known = await _lookup();
    if (!mounted) return;
    // Сверить не с чем (ИИ недоступен) — «Верно!» было бы неправдой.
    if (known == null || known.translations.isEmpty) {
      await _save(mine, l10n.dictionaryAdded);
      return;
    }
    final c = checkTranslation(mine, known.translations);
    if (c.match == TranslationMatch.exact) {
      final others = [
        for (final t in known.translations)
          if (t != c.closest) t,
      ];
      await _save(
        mine,
        others.isEmpty
            ? l10n.dictionaryRight
            : l10n.dictionaryRightAlso(others.join(', ')),
      );
      return;
    }
    setState(() {
      _busy = false;
      _offer = c.match == TranslationMatch.typo
          ? (
              title: l10n.dictionaryDidYouMean,
              options: [c.closest!],
              mine: mine,
            )
          : (
              title: l10n.dictionaryUsually,
              options: known.translations,
              mine: mine,
            );
    });
  }

  Future<void> _save(String translation, String message) async {
    final navigator = Navigator.of(context);
    final messenger = ScaffoldMessenger.of(context);
    setState(() => _busy = true);
    try {
      await ref
          .read(dictionaryApiProvider)
          .add(widget.word, translation, _known?.decoys ?? const []);
      navigator.pop(message);
    } catch (e) {
      messenger.showSnackBar(SnackBar(content: Text(userErrorMessage(e))));
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final theme = Theme.of(context);
    final offer = _offer;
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
            Semantics(
              container: true,
              identifier: 'dictionary.translation',
              child: TextField(
                controller: _own,
                autofocus: true,
                enabled: !_busy,
                textInputAction: TextInputAction.done,
                onSubmitted: (_) => _check(),
                onChanged: (_) => setState(() => _offer = null),
                decoration: InputDecoration(
                  labelText: l10n.dictionaryWriteYourself,
                  border: const OutlineInputBorder(),
                  suffixIcon: IconButton(
                    tooltip: l10n.save,
                    icon: _busy
                        ? const SizedBox.square(
                            dimension: 18,
                            child: CircularProgressIndicator(strokeWidth: 2),
                          )
                        : const Icon(LucideIcons.check),
                    onPressed: _busy ? null : _check,
                  ),
                ),
              ),
            ),
            if (offer == null)
              Align(
                alignment: Alignment.centerLeft,
                child: Semantics(
                  container: true,
                  identifier: 'dictionary.hint',
                  child: TextButton.icon(
                    icon: const Icon(LucideIcons.lightbulb, size: 18),
                    label: Text(l10n.dictionaryShowHint),
                    onPressed: _busy ? null : _hint,
                  ),
                ),
              )
            else ...[
              const SizedBox(height: 12),
              Text(offer.title, style: theme.textTheme.bodyMedium),
              const SizedBox(height: 8),
              Wrap(
                spacing: 8,
                runSpacing: 8,
                children: [
                  for (final o in offer.options)
                    ActionChip(
                      label: Text(o),
                      onPressed: _busy
                          ? null
                          : () => _save(o, l10n.dictionaryAdded),
                    ),
                ],
              ),
              if (offer.mine case final mine?)
                Align(
                  alignment: Alignment.centerLeft,
                  child: TextButton(
                    onPressed: _busy
                        ? null
                        : () => _save(mine, l10n.dictionaryAdded),
                    child: Text(l10n.dictionaryKeepMine(mine)),
                  ),
                ),
            ],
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
