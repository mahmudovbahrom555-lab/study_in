import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../../core/localization/l10n.dart';
import '../../../../core/network/error_message.dart';
import '../../domain/word.dart';
import '../dictionary_providers.dart';

/// Проверка парами: слева слова, справа переводы и два лишних. Пару можно
/// начинать с любой стороны. Слово засчитано, если его пару соединили с
/// первого раза.
class PairsPage extends ConsumerStatefulWidget {
  const PairsPage({super.key});

  @override
  ConsumerState<PairsPage> createState() => _PairsPageState();
}

class _PairsPageState extends ConsumerState<PairsPage> {
  PairsRound? _round;
  String? _error;

  /// Выбранное слово (id) или перевод (индекс в choices).
  String? _word;
  int? _choice;

  /// id слова → соединено (верно); ошибались ли на нём.
  final _matched = <String>{};
  final _missed = <String>{};

  /// Ошибочный перевод подсвечивается красным на мгновение.
  int? _wrongChoice;
  List<DictWord>? _result;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _round = null;
      _error = null;
      _result = null;
      _word = null;
      _choice = null;
      _matched.clear();
      _missed.clear();
    });
    try {
      final r = await ref.read(dictionaryApiProvider).round();
      if (mounted) setState(() => _round = r);
    } catch (e) {
      if (mounted) setState(() => _error = userErrorMessage(e));
    }
  }

  bool _choiceUsed(int i) {
    final r = _round!;
    return r.words.any(
      (w) => _matched.contains(w.id) && w.translation == r.choices[i],
    );
  }

  void _tapWord(String id) {
    if (_matched.contains(id)) return;
    setState(() => _word = id);
    _tryPair();
  }

  void _tapChoice(int i) {
    if (_choiceUsed(i)) return;
    setState(() => _choice = i);
    _tryPair();
  }

  Future<void> _tryPair() async {
    final id = _word;
    final i = _choice;
    if (id == null || i == null) return;
    final r = _round!;
    final w = r.words.firstWhere((w) => w.id == id);
    if (w.translation == r.choices[i]) {
      setState(() {
        _matched.add(id);
        _word = null;
        _choice = null;
      });
      if (_matched.length == r.words.length) await _finish();
      return;
    }
    setState(() {
      _missed.add(id);
      _wrongChoice = i;
      _word = null;
      _choice = null;
    });
    await Future<void>.delayed(const Duration(milliseconds: 450));
    if (mounted) setState(() => _wrongChoice = null);
  }

  Future<void> _finish() async {
    final r = _round!;
    try {
      final res = await ref.read(dictionaryApiProvider).answers({
        for (final w in r.words) w.id: !_missed.contains(w.id),
      });
      if (mounted) setState(() => _result = res);
    } catch (e) {
      if (mounted) setState(() => _error = userErrorMessage(e));
    }
  }

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    return Scaffold(
      appBar: AppBar(title: Text(l10n.pairsTitle)),
      body: SafeArea(child: _body(context)),
    );
  }

  Widget _body(BuildContext context) {
    final l10n = context.l10n;
    final r = _round;
    if (_error != null) {
      return Center(child: Text(_error!, textAlign: TextAlign.center));
    }
    if (r == null) return const Center(child: CircularProgressIndicator());
    if (r.words.isEmpty) {
      return Center(
        child: Padding(
          padding: const EdgeInsets.all(32),
          child: Text(l10n.pairsAllDoneToday, textAlign: TextAlign.center),
        ),
      );
    }
    final result = _result;
    if (result != null) {
      return _Result(round: r, missed: _missed, words: result, onAgain: _load);
    }

    final scheme = Theme.of(context).colorScheme;
    Widget cell({
      required String text,
      required bool selected,
      required bool done,
      required bool wrong,
      required VoidCallback onTap,
      required String id,
    }) {
      final bg = wrong
          ? scheme.errorContainer
          : done
          ? Colors.green.withValues(alpha: 0.18)
          : selected
          ? scheme.primaryContainer
          : scheme.surfaceContainerHighest;
      return Padding(
        padding: const EdgeInsets.symmetric(vertical: 4),
        child: Semantics(
          container: true,
          identifier: id,
          button: true,
          selected: selected,
          child: Material(
            color: bg,
            borderRadius: BorderRadius.circular(12),
            child: InkWell(
              borderRadius: BorderRadius.circular(12),
              onTap: done ? null : onTap,
              child: Container(
                constraints: const BoxConstraints(minHeight: 52),
                alignment: Alignment.center,
                padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 6),
                child: Text(
                  text,
                  textAlign: TextAlign.center,
                  style: TextStyle(
                    color: done ? scheme.onSurfaceVariant : null,
                    decoration: done ? TextDecoration.lineThrough : null,
                  ),
                ),
              ),
            ),
          ),
        ),
      );
    }

    return SingleChildScrollView(
      padding: const EdgeInsets.all(16),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Expanded(
            child: Column(
              children: [
                for (final w in r.words)
                  cell(
                    id: 'pairs.word',
                    text: w.word,
                    selected: _word == w.id,
                    done: _matched.contains(w.id),
                    wrong: false,
                    onTap: () => _tapWord(w.id),
                  ),
              ],
            ),
          ),
          const SizedBox(width: 12),
          Expanded(
            child: Column(
              children: [
                for (final (i, c) in r.choices.indexed)
                  cell(
                    id: 'pairs.choice',
                    text: c,
                    selected: _choice == i,
                    done: _choiceUsed(i),
                    wrong: _wrongChoice == i,
                    onTap: () => _tapChoice(i),
                  ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

/// Итог: сколько с первого раза и новый процент каждого слова.
class _Result extends StatelessWidget {
  const _Result({
    required this.round,
    required this.missed,
    required this.words,
    required this.onAgain,
  });

  final PairsRound round;
  final Set<String> missed;
  final List<DictWord> words;
  final VoidCallback onAgain;

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final total = round.words.length;
    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        Text(
          l10n.pairsResult(total - missed.length, total),
          style: Theme.of(context).textTheme.headlineSmall,
          textAlign: TextAlign.center,
        ),
        const SizedBox(height: 16),
        for (final w in words)
          ListTile(
            leading: Icon(
              missed.contains(w.id) ? Icons.close : Icons.check,
              color: missed.contains(w.id) ? Colors.red : Colors.green,
            ),
            title: Text(w.word),
            subtitle: Text(w.translation),
            trailing: Text(
              w.learned ? l10n.dictionaryLearned : '${w.percent}%',
            ),
          ),
        const SizedBox(height: 16),
        Semantics(
          container: true,
          identifier: 'pairs.again',
          child: FilledButton(onPressed: onAgain, child: Text(l10n.pairsAgain)),
        ),
        TextButton(
          onPressed: () => Navigator.of(context).pop(),
          child: Text(l10n.close),
        ),
      ],
    );
  }
}
