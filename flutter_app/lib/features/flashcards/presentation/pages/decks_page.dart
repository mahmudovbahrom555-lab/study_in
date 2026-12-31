import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../../core/localization/l10n.dart';
import '../../../../core/network/error_message.dart';
import '../../../../core/widgets/error_view.dart';
import '../../../groups/presentation/providers/groups_provider.dart';
import '../../domain/deck.dart';
import '../flashcards_providers.dart';
import 'deck_cards_page.dart';
import 'study_page.dart';

/// Колоды карточек группы. Ученик учит, репетитор создаёт и видит прогресс.
class DecksPage extends ConsumerWidget {
  const DecksPage({super.key, required this.groupId});

  final String groupId;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = context.l10n;
    final isOwner = ref.watch(isGroupOwnerProvider(groupId));
    final decks = ref.watch(decksProvider(groupId));
    return Scaffold(
      appBar: AppBar(title: Text(l10n.decksTitle)),
      floatingActionButton: isOwner
          ? Semantics(
              container: true,
              identifier: 'decks.add',
              child: FloatingActionButton(
                tooltip: l10n.deckCreate,
                onPressed: () => showModalBottomSheet<void>(
                  context: context,
                  isScrollControlled: true,
                  useSafeArea: true,
                  builder: (_) => _CreateDeckSheet(groupId: groupId),
                ),
                child: const Icon(LucideIcons.plus),
              ),
            )
          : null,
      body: decks.when(
        loading: () => const Center(child: CircularProgressIndicator()),
        error: (e, _) => ErrorView(
          error: e,
          onRetry: () => ref.invalidate(decksProvider(groupId)),
        ),
        data: (list) {
          if (list.isEmpty) {
            return Center(
              child: Padding(
                padding: const EdgeInsets.all(24),
                child: Text(
                  isOwner ? l10n.decksEmptyTeacher : l10n.decksEmpty,
                  textAlign: TextAlign.center,
                ),
              ),
            );
          }
          return RefreshIndicator(
            onRefresh: () async => ref.invalidate(decksProvider(groupId)),
            child: ListView.builder(
              padding: const EdgeInsets.all(12),
              itemCount: list.length,
              itemBuilder: (_, i) => _DeckTile(
                deck: list[i],
                groupId: groupId,
                isTeacher: isOwner,
              ),
            ),
          );
        },
      ),
    );
  }
}

class _DeckTile extends ConsumerWidget {
  const _DeckTile({
    required this.deck,
    required this.groupId,
    required this.isTeacher,
  });

  final Deck deck;
  final String groupId;
  final bool isTeacher;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = context.l10n;
    final theme = Theme.of(context);
    final status = isTeacher
        ? l10n.deckTeacherStats(deck.students, deck.learnedPct.round())
        : deck.toStudy > 0
        ? l10n.deckToStudy(deck.due, deck.fresh)
        : l10n.deckAllDone;
    final ready = !isTeacher && deck.toStudy > 0;
    return Card(
      margin: const EdgeInsets.only(bottom: 8),
      child: ListTile(
        leading: Icon(
          LucideIcons.layers,
          color: ready ? theme.colorScheme.primary : null,
        ),
        title: Text(deck.title, style: theme.textTheme.titleMedium),
        subtitle: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(l10n.deckProgress(deck.learned, deck.cards)),
            Text(
              status,
              style: TextStyle(
                color: ready ? theme.colorScheme.primary : null,
                fontWeight: ready ? FontWeight.w600 : null,
              ),
            ),
          ],
        ),
        onTap: () async {
          await Navigator.of(context).push(
            MaterialPageRoute<void>(
              builder: (_) => isTeacher
                  ? DeckCardsPage(groupId: groupId, deck: deck)
                  : StudyPage(groupId: groupId, deck: deck),
            ),
          );
          ref.invalidate(decksProvider(groupId));
        },
      ),
    );
  }
}

/// Колода текстом: строки «слово = перевод» — так же, как пары в тестах.
class _CreateDeckSheet extends ConsumerStatefulWidget {
  const _CreateDeckSheet({required this.groupId});

  final String groupId;

  @override
  ConsumerState<_CreateDeckSheet> createState() => _CreateDeckSheetState();
}

class _CreateDeckSheetState extends ConsumerState<_CreateDeckSheet> {
  final _title = TextEditingController();
  final _text = TextEditingController();
  bool _busy = false;

  @override
  void dispose() {
    _title.dispose();
    _text.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    final messenger = ScaffoldMessenger.of(context);
    final navigator = Navigator.of(context);
    final l10n = context.l10n;
    setState(() => _busy = true);
    try {
      final r = await ref
          .read(flashcardsApiProvider)
          .create(widget.groupId, _title.text.trim(), _text.text);
      ref.invalidate(decksProvider(widget.groupId));
      navigator.pop();
      final created = l10n.deckCreated(r.deck.cards);
      messenger.showSnackBar(
        SnackBar(
          content: Text(
            r.skipped == 0
                ? created
                : '$created\n${l10n.deckSkipped(r.skipped)}',
          ),
        ),
      );
    } catch (e) {
      messenger.showSnackBar(SnackBar(content: Text(userErrorMessage(e))));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final ready = _title.text.trim().isNotEmpty && _text.text.trim().isNotEmpty;
    return Padding(
      padding: EdgeInsets.fromLTRB(
        16,
        16,
        16,
        MediaQuery.viewInsetsOf(context).bottom + 16,
      ),
      // Полоса прокрутки — только у поля слов: две рядом путали (отзыв 2026-12-15).
      child: ScrollConfiguration(
        behavior: ScrollConfiguration.of(context).copyWith(scrollbars: false),
        child: ListView(
          shrinkWrap: true,
          children: [
            Text(
              l10n.deckCreate,
              style: Theme.of(context).textTheme.titleLarge,
            ),
            const SizedBox(height: 12),
            Semantics(
              container: true,
              identifier: 'deck.title',
              child: TextField(
                controller: _title,
                decoration: InputDecoration(
                  labelText: l10n.deckTitle,
                  hintText: l10n.deckTitleHint,
                  border: const OutlineInputBorder(),
                ),
                onChanged: (_) => setState(() {}),
              ),
            ),
            const SizedBox(height: 12),
            Semantics(
              container: true,
              identifier: 'deck.words',
              child: TextField(
                controller: _text,
                minLines: 6,
                maxLines: 14,
                decoration: InputDecoration(
                  labelText: l10n.deckWords,
                  hintText: 'apple = olma\nbook = kitob\nwater = suv',
                  helperText: l10n.deckWordsHint,
                  helperMaxLines: 3,
                  border: const OutlineInputBorder(),
                ),
                onChanged: (_) => setState(() {}),
              ),
            ),
            const SizedBox(height: 16),
            Semantics(
              container: true,
              identifier: 'deck.save',
              child: FilledButton(
                onPressed: _busy || !ready ? null : _save,
                child: Text(l10n.save),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
