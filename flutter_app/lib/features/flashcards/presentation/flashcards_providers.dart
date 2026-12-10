import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/network/api_client.dart';
import '../data/flashcards_api.dart';
import '../domain/deck.dart';

final flashcardsApiProvider = Provider<FlashcardsApi>(
  (ref) => FlashcardsApi(ref.watch(dioProvider)),
);

final decksProvider = FutureProvider.autoDispose.family<List<Deck>, String>(
  (ref, groupId) => ref.watch(flashcardsApiProvider).list(groupId),
);
