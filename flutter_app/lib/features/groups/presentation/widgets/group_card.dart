import 'package:flutter/material.dart';
import 'package:intl/intl.dart';

import '../../domain/entities/group.dart';
import '../../domain/next_lesson.dart';
import '../../../../core/localization/l10n.dart';

class GroupCard extends StatelessWidget {
  const GroupCard({super.key, required this.group, required this.onTap});

  final Group group;
  final VoidCallback onTap;

  /// «сегодня, 17:00» / «завтра, 17:00» / «пн, 17:00».
  static String _when(AppLocalizations l10n, DateTime at) {
    final now = DateTime.now();
    final time = DateFormat('HH:mm').format(at);
    final today = DateTime(now.year, now.month, now.day);
    final days = DateTime(at.year, at.month, at.day).difference(today).inDays;
    if (days == 0) return l10n.lessonToday(time);
    if (days == 1) return l10n.lessonTomorrow(time);
    return '${DateFormat.E(l10n.localeName).format(at)}, $time';
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final l10n = context.l10n;
    final next = group.isArchived
        ? null
        : nextLesson(group.schedule, DateTime.now());
    // Что ждёт репетитора — сразу на карточке, без захода в группу.
    final todo = [
      if (group.toReview > 0) l10n.hwToReview(group.toReview),
      if (group.pendingRequests > 0)
        l10n.groupRequestsCount(group.pendingRequests),
    ];
    final lines = [
      if (group.subject != null) group.subject!,
      if (next != null) l10n.nextLessonAt(_when(l10n, next)),
    ];
    // id для сквозных тестов: название группы есть и в «Нужно сделать».
    return Semantics(
      container: true,
      identifier: 'group.card',
      child: Card(
        child: ListTile(
          onTap: onTap,
          title: Text(group.name, style: theme.textTheme.titleMedium),
          subtitle: lines.isEmpty && todo.isEmpty
              ? null
              : Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    for (final l in lines) Text(l),
                    if (todo.isNotEmpty)
                      Text(
                        todo.join(' · '),
                        style: TextStyle(
                          color: theme.colorScheme.primary,
                          fontWeight: FontWeight.w600,
                        ),
                      ),
                  ],
                ),
          trailing: group.isArchived
              ? Chip(
                  label: Text(l10n.archivedChip),
                  visualDensity: VisualDensity.compact,
                  backgroundColor: theme.colorScheme.surfaceContainerHighest,
                )
              : null,
          leading: CircleAvatar(
            backgroundColor: theme.colorScheme.primaryContainer,
            child: Text(
              group.name.substring(0, 1).toUpperCase(),
              style: TextStyle(color: theme.colorScheme.onPrimaryContainer),
            ),
          ),
        ),
      ),
    );
  }
}
