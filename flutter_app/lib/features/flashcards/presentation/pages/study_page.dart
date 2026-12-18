import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../../core/localization/l10n.dart';
import '../../../../core/network/error_message.dart';
import '../../../../core/widgets/error_view.dart';
import '../../domain/deck.dart';
import '../../../ai/presentation/providers/ai_insights_provider.dart';
import '../flashcards_providers.dart';

/// Заучивание: слово → «Показать ответ» → самооценка. «Не помню» ставит
/// слово в конец этого подхода — его покажут ещё раз.
class StudyPage extends ConsumerStatefulWidget {
  const StudyPage({super.key, required this.groupId, required this.deck});

  final String groupId;
  final Deck deck;

  @override
  ConsumerState<StudyPage> createState() => _StudyPageState();
}

class _StudyPageState extends ConsumerState<StudyPage> {
  List<FlashCard>? _queue;
  Object? _error;
  bool _shown = false;
  bool _busy = false;
  int _done = 0;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() => _error = null);
    try {
      final cards = await ref
          .read(flashcardsApiProvider)
          .study(widget.groupId, widget.deck.id);
      // Своя копия: очередь меняется по ходу (забытые — в конец).
      if (mounted) setState(() => _queue = List.of(cards));
    } catch (e) {
      if (mounted) setState(() => _error = e);
    }
  }

  Future<void> _grade(CardGrade g) async {
    final queue = _queue!;
    final card = queue.first;
    setState(() => _busy = true);
    try {
      await ref
          .read(flashcardsApiProvider)
          .review(widget.groupId, widget.deck.id, card.id, g);
      setState(() {
        queue.removeAt(0);
        if (g == CardGrade.again) queue.add(card); // ещё раз в этом подходе
        _done++;
        _shown = false;
      });
      // Первая карточка засчитывает день в серию, последняя — итог очков.
      if (_done == 1 || queue.isEmpty) ref.invalidate(gamificationProvider);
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
    final l10n = context.l10n;
    final theme = Theme.of(context);
    final queue = _queue;
    Widget body;
    if (_error != null) {
      body = ErrorView(error: _error!, onRetry: _load);
    } else if (queue == null) {
      body = const Center(child: CircularProgressIndicator());
    } else if (queue.isEmpty) {
      body = Center(
        child: Padding(
          padding: const EdgeInsets.all(24),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              const Icon(LucideIcons.partyPopper, size: 48),
              const SizedBox(height: 12),
              Text(
                _done == 0 ? l10n.deckAllDone : l10n.studyDone(_done),
                style: theme.textTheme.titleMedium,
                textAlign: TextAlign.center,
              ),
            ],
          ),
        ),
      );
    } else {
      final card = queue.first;
      body = Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(
              l10n.studyLeft(queue.length),
              style: theme.textTheme.bodySmall,
            ),
            const SizedBox(height: 12),
            Expanded(
              child: Card(
                child: InkWell(
                  onTap: _shown ? null : () => setState(() => _shown = true),
                  child: Center(
                    child: Padding(
                      padding: const EdgeInsets.all(24),
                      child: Column(
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          Text(
                            card.front,
                            style: theme.textTheme.headlineMedium,
                            textAlign: TextAlign.center,
                          ),
                          if (_shown) ...[
                            const Divider(height: 40),
                            Text(
                              card.back,
                              style: theme.textTheme.headlineSmall?.copyWith(
                                color: theme.colorScheme.primary,
                              ),
                              textAlign: TextAlign.center,
                            ),
                          ],
                        ],
                      ),
                    ),
                  ),
                ),
              ),
            ),
            const SizedBox(height: 16),
            if (!_shown)
              Semantics(
                container: true,
                identifier: 'study.show',
                child: FilledButton(
                  onPressed: () => setState(() => _shown = true),
                  child: Text(l10n.studyShow),
                ),
              )
            else
              Row(
                children: [
                  for (final (g, label, color) in [
                    (CardGrade.again, l10n.gradeAgain, theme.colorScheme.error),
                    (CardGrade.hard, l10n.gradeHard, Colors.orange),
                    (CardGrade.good, l10n.gradeGood, Colors.green),
                    (CardGrade.easy, l10n.gradeEasy, theme.colorScheme.primary),
                  ])
                    Expanded(
                      child: Padding(
                        padding: const EdgeInsets.symmetric(horizontal: 3),
                        child: Semantics(
                          container: true,
                          identifier: 'study.${g.name}',
                          child: OutlinedButton(
                            style: OutlinedButton.styleFrom(
                              foregroundColor: color,
                              padding: const EdgeInsets.symmetric(vertical: 14),
                            ),
                            onPressed: _busy ? null : () => _grade(g),
                            child: Text(label, textAlign: TextAlign.center),
                          ),
                        ),
                      ),
                    ),
                ],
              ),
          ],
        ),
      );
    }
    return Scaffold(
      appBar: AppBar(title: Text(widget.deck.title)),
      body: SafeArea(child: body),
    );
  }
}
