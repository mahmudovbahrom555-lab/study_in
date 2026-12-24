import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/network/api_client.dart';
import '../data/dictionary_api.dart';
import '../domain/word.dart';

final dictionaryApiProvider = Provider<DictionaryApi>(
  (ref) => DictionaryApi(ref.watch(dioProvider)),
);

/// Словарь ученика, новые слова сверху.
final myWordsProvider = FutureProvider.autoDispose<List<DictWord>>(
  (ref) => ref.watch(dictionaryApiProvider).list(),
);

final dictionaryReportProvider = FutureProvider.autoDispose
    .family<DictionaryReport, String>(
      (ref, groupId) => ref.watch(dictionaryApiProvider).report(groupId),
    );

final studentWordsProvider = FutureProvider.autoDispose
    .family<List<DictWord>, ({String groupId, String studentId})>(
      (ref, k) =>
          ref.watch(dictionaryApiProvider).studentWords(k.groupId, k.studentId),
    );
