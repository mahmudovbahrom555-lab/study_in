import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:intl/intl.dart';

import '../../../../core/localization/l10n.dart';
import '../../../groups/domain/next_lesson.dart';
import '../providers/parents_provider.dart';

/// Строки под именем ребёнка: ближайший урок, абонемент, пропуски за месяц,
/// несданное. По всем группам ребёнка сразу. Пока грузится — пусто.
class ChildSummaryLines extends ConsumerWidget {
  const ChildSummaryLines({super.key, required this.studentId});

  final String studentId;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = context.l10n;
    final theme = Theme.of(context);
    final summary = ref.watch(childSummaryProvider(studentId));
    final sums = summary.valueOrNull;
    if (sums == null || sums.isEmpty) return const SizedBox.shrink();

    final now = DateTime.now();
    DateTime? next;
    for (final s in sums) {
      final n = nextLesson(s.schedule, now);
      if (n != null && (next == null || n.isBefore(next))) next = n;
    }
    final absences = sums.fold(0, (a, s) => a + s.absences30d);
    final overdue = sums.fold(0, (a, s) => a + s.homeworkOverdue);
    final pending = sums.fold(0, (a, s) => a + s.homeworkPending);
    final packages = [
      for (final s in sums)
        if (s.packageTotal != null && s.packageLeft != null)
          l10n.parentPackage(s.packageLeft!, s.packageTotal!),
    ];

    final lines = <String>[
      if (next != null) l10n.nextLessonAt(_when(l10n, next, now)),
      // Отдельными строками: через «·» на узком экране рвались посередине.
      ...packages,
      l10n.parentAbsences30d(absences),
      if (pending > 0) l10n.parentHomeworkPending(pending),
    ];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        for (final l in lines) Text(l, style: theme.textTheme.bodySmall),
        if (overdue > 0)
          Text(
            l10n.parentHomeworkOverdue(overdue),
            style: theme.textTheme.bodySmall?.copyWith(
              color: theme.colorScheme.error,
              fontWeight: FontWeight.w600,
            ),
          ),
      ],
    );
  }

  static String _when(AppLocalizations l10n, DateTime at, DateTime now) {
    final time = DateFormat('HH:mm').format(at);
    final today = DateTime(now.year, now.month, now.day);
    final days = DateTime(at.year, at.month, at.day).difference(today).inDays;
    if (days == 0) return l10n.lessonToday(time);
    if (days == 1) return l10n.lessonTomorrow(time);
    return '${DateFormat.E(l10n.localeName).format(at)}, $time';
  }
}
