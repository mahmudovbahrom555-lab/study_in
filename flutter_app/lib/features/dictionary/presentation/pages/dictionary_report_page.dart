import 'dart:math' as math;

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:intl/intl.dart';

import '../../../../core/localization/l10n.dart';
import '../../../../core/widgets/error_view.dart';
import '../../domain/word.dart';
import '../dictionary_providers.dart';

/// Словари учеников группы — для репетитора: недели группы и каждый ученик.
class DictionaryReportPage extends ConsumerWidget {
  const DictionaryReportPage({super.key, required this.groupId});

  final String groupId;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = context.l10n;
    final report = ref.watch(dictionaryReportProvider(groupId));
    return Scaffold(
      appBar: AppBar(title: Text(l10n.dictionaryReportTitle)),
      body: report.when(
        loading: () => const Center(child: CircularProgressIndicator()),
        error: (e, _) => ErrorView(
          error: e,
          onRetry: () => ref.invalidate(dictionaryReportProvider(groupId)),
        ),
        data: (r) => RefreshIndicator(
          onRefresh: () =>
              ref.refresh(dictionaryReportProvider(groupId).future),
          child: ListView(
            padding: const EdgeInsets.only(bottom: 24),
            children: [
              Padding(
                padding: const EdgeInsets.fromLTRB(16, 16, 16, 4),
                child: Text(
                  l10n.dictionaryByWeek,
                  style: Theme.of(context).textTheme.titleSmall,
                ),
              ),
              _WeeksChart(weeks: r.weeks),
              if (r.students.every((s) => s.words == 0))
                Padding(
                  padding: const EdgeInsets.all(24),
                  child: Text(
                    l10n.dictionaryReportEmpty,
                    textAlign: TextAlign.center,
                  ),
                ),
              for (final s in r.students)
                ListTile(
                  title: Text(s.name),
                  subtitle: Text(
                    l10n.dictionaryReportRow(s.words, s.added7d, s.answered7d),
                  ),
                  trailing: Text(
                    '${s.percent}%',
                    style: Theme.of(context).textTheme.titleMedium,
                  ),
                  onTap: s.words == 0
                      ? null
                      : () => Navigator.of(context).push(
                          MaterialPageRoute<void>(
                            builder: (_) =>
                                _StudentWordsPage(groupId: groupId, student: s),
                          ),
                        ),
                ),
            ],
          ),
        ),
      ),
    );
  }
}

/// 8 недель: светлый столбик — добавлено, тёмный — выучено.
class _WeeksChart extends StatelessWidget {
  const _WeeksChart({required this.weeks});

  final List<DictionaryWeek> weeks;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final l10n = context.l10n;
    final top = math.max(1, weeks.fold(0, (m, w) => math.max(m, w.added)));
    const height = 120.0;
    final fmt = DateFormat.Md(l10n.localeName);
    Widget bar(int v, Color c) => Container(
      width: 10,
      height: math.max(2, height * v / top),
      decoration: BoxDecoration(
        color: c,
        borderRadius: const BorderRadius.vertical(top: Radius.circular(3)),
      ),
    );
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 8),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.end,
        children: [
          for (final w in weeks)
            Expanded(
              child: Semantics(
                label:
                    '${fmt.format(w.week)}: +${w.added}, ${l10n.dictionaryLearned} ${w.learned}',
                excludeSemantics: true,
                child: Column(
                  children: [
                    Text(
                      '${w.added}',
                      style: Theme.of(context).textTheme.labelSmall,
                    ),
                    SizedBox(
                      height: height,
                      child: Row(
                        mainAxisAlignment: MainAxisAlignment.center,
                        crossAxisAlignment: CrossAxisAlignment.end,
                        children: [
                          bar(w.added, scheme.primaryContainer),
                          const SizedBox(width: 2),
                          bar(w.learned, scheme.primary),
                        ],
                      ),
                    ),
                    const SizedBox(height: 4),
                    Text(
                      fmt.format(w.week),
                      style: Theme.of(context).textTheme.labelSmall,
                    ),
                  ],
                ),
              ),
            ),
        ],
      ),
    );
  }
}

/// Слова одного ученика с процентами.
class _StudentWordsPage extends ConsumerWidget {
  const _StudentWordsPage({required this.groupId, required this.student});

  final String groupId;
  final StudentDictionary student;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final key = (groupId: groupId, studentId: student.studentId);
    final words = ref.watch(studentWordsProvider(key));
    final l10n = context.l10n;
    return Scaffold(
      appBar: AppBar(title: Text(student.name)),
      body: words.when(
        loading: () => const Center(child: CircularProgressIndicator()),
        error: (e, _) => ErrorView(
          error: e,
          onRetry: () => ref.invalidate(studentWordsProvider(key)),
        ),
        data: (ws) => ListView(
          children: [
            Padding(
              padding: const EdgeInsets.all(16),
              child: Text(
                l10n.dictionarySummary(
                  ws.length,
                  ws.where((w) => w.learned).length,
                ),
              ),
            ),
            for (final w in ws)
              ListTile(
                title: Text(w.word),
                subtitle: Text(w.translation),
                trailing: Text(
                  w.learned ? l10n.dictionaryLearned : '${w.percent}%',
                ),
              ),
          ],
        ),
      ),
    );
  }
}
