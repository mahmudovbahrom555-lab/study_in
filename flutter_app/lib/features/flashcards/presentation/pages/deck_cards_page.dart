import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../../core/localization/l10n.dart';
import '../../../../core/network/error_message.dart';
import '../../domain/deck.dart';
import '../flashcards_providers.dart';

/// Колода у репетитора: все карточки и удаление.
class DeckCardsPage extends ConsumerWidget {
  const DeckCardsPage({super.key, required this.groupId, required this.deck});

  final String groupId;
  final Deck deck;

  Future<void> _delete(BuildContext context, WidgetRef ref) async {
    final l10n = context.l10n;
    final ok = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(l10n.deckDeleteQ),
        content: Text(l10n.deckDeleteBody),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx, false),
            child: Text(l10n.cancel),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(ctx, true),
            child: Text(l10n.delete),
          ),
        ],
      ),
    );
    if (ok != true || !context.mounted) return;
    final navigator = Navigator.of(context);
    final messenger = ScaffoldMessenger.of(context);
    try {
      await ref.read(flashcardsApiProvider).delete(groupId, deck.id);
      navigator.pop();
    } catch (e) {
      messenger.showSnackBar(SnackBar(content: Text(userErrorMessage(e))));
    }
  }

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = context.l10n;
    return Scaffold(
      appBar: AppBar(
        title: Text(deck.title),
        actions: [
          IconButton(
            tooltip: l10n.delete,
            icon: const Icon(LucideIcons.trash2),
            onPressed: () => _delete(context, ref),
          ),
        ],
      ),
      body: FutureBuilder<List<FlashCard>>(
        future: ref.read(flashcardsApiProvider).cards(groupId, deck.id),
        builder: (context, snap) {
          if (snap.hasError) {
            return Center(child: Text(userErrorMessage(snap.error!)));
          }
          final cards = snap.data;
          if (cards == null) {
            return const Center(child: CircularProgressIndicator());
          }
          return ListView.separated(
            itemCount: cards.length,
            separatorBuilder: (_, __) => const Divider(height: 1),
            itemBuilder: (_, i) => ListTile(
              title: Text(cards[i].front),
              trailing: Text(cards[i].back),
            ),
          );
        },
      ),
    );
  }
}
