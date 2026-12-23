import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:intl/intl.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../../core/localization/l10n.dart';
import '../../../../core/widgets/error_view.dart';
import '../../domain/course.dart';
import '../courses_providers.dart';

/// Прогресс учеников для центра: сколько уроков пройдено, на каком сейчас,
/// итоговый тест, сертификат, когда занимался последний раз.
class CourseProgressPage extends ConsumerWidget {
  const CourseProgressPage({
    super.key,
    required this.groupId,
    required this.courseId,
    required this.title,
  });

  final String groupId;
  final String courseId;
  final String title;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = context.l10n;
    final key = (groupId: groupId, courseId: courseId);
    final async = ref.watch(courseProgressProvider(key));
    return Scaffold(
      appBar: AppBar(title: Text(l10n.progressTitle)),
      body: async.when(
        loading: () => const Center(child: CircularProgressIndicator()),
        error: (e, _) => ErrorView(
          error: e,
          onRetry: () => ref.invalidate(courseProgressProvider(key)),
        ),
        data: (list) => RefreshIndicator(
          onRefresh: () => ref.refresh(courseProgressProvider(key).future),
          child: ListView(
            padding: const EdgeInsets.all(16),
            children: [
              Text(title, style: Theme.of(context).textTheme.titleMedium),
              const SizedBox(height: 8),
              if (list.isEmpty) Text(l10n.progressNoStudents),
              for (final p in list) _StudentCard(p),
            ],
          ),
        ),
      ),
    );
  }
}

class _StudentCard extends StatelessWidget {
  const _StudentCard(this.p);

  final StudentProgress p;

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final theme = Theme.of(context);
    final locale = Localizations.localeOf(context).toLanguageTag();
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(12),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(p.name, style: theme.textTheme.titleSmall),
                ),
                if (p.completed)
                  const Icon(LucideIcons.circleCheck, color: Colors.green),
              ],
            ),
            const SizedBox(height: 6),
            LinearProgressIndicator(value: p.total == 0 ? 0 : p.done / p.total),
            const SizedBox(height: 6),
            Text(l10n.courseProgress(p.done, p.total)),
            if (!p.completed && p.current != null)
              Text(l10n.progressNow(p.current!)),
            if (p.finalPercent != null)
              Text(
                l10n.progressFinal(p.finalPercent!),
                style: TextStyle(
                  color: p.finalPassed
                      ? Colors.green.shade700
                      : theme.colorScheme.error,
                ),
              ),
            if (p.certificate != null)
              Text(l10n.certificateNumber(p.certificate!)),
            Text(
              p.lastActivity == null
                  ? l10n.progressNotStarted
                  : l10n.progressLast(
                      DateFormat.yMMMd(locale).add_Hm().format(p.lastActivity!),
                    ),
              style: theme.textTheme.bodySmall,
            ),
          ],
        ),
      ),
    );
  }
}
