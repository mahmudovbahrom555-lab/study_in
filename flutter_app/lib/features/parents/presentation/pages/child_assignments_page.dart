import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../../core/localization/l10n.dart';
import '../../../../core/theme/colors.dart';
import '../../../../core/utils/due_format.dart';
import '../../../../core/widgets/error_view.dart';
import '../../domain/entities/child_assignment_status.dart';
import '../../domain/entities/child_summary.dart';
import '../providers/parents_provider.dart';

/// Задания группы глазами родителя: что задано и что с этим у ребёнка.
class ChildAssignmentsPage extends ConsumerWidget {
  const ChildAssignmentsPage({
    super.key,
    required this.studentId,
    required this.groupId,
    required this.title,
  });

  final String studentId;
  final String groupId;
  final String title;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final key = (studentId: studentId, groupId: groupId);
    final assignments = ref.watch(childAssignmentsProvider(key));
    return Scaffold(
      appBar: AppBar(title: Text(title)),
      body: assignments.when(
        loading: () => const Center(child: CircularProgressIndicator()),
        error: (e, _) => ErrorView(
          error: e,
          onRetry: () => ref.invalidate(childAssignmentsProvider(key)),
        ),
        data: (list) {
          if (list.isEmpty) {
            return Center(child: Text(context.l10n.noAssignments));
          }
          return ListView.separated(
            padding: const EdgeInsets.all(12),
            itemCount: list.length,
            separatorBuilder: (_, __) => const SizedBox(height: 8),
            itemBuilder: (_, i) => _Tile(a: list[i]),
          );
        },
      ),
    );
  }
}

class _Tile extends StatelessWidget {
  const _Tile({required this.a});

  final ChildAssignment a;

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final theme = Theme.of(context);
    final (icon, color, status) = switch (childAssignmentStatus(a)) {
      ChildAssignmentState.graded => (
        LucideIcons.circleCheck,
        AppColors.success,
        l10n.gradeValue('${a.grade}'),
      ),
      ChildAssignmentState.submitted => (
        LucideIcons.clock,
        theme.colorScheme.primary,
        l10n.hwSubmitted,
      ),
      ChildAssignmentState.overdue => (
        LucideIcons.circleAlert,
        theme.colorScheme.error,
        l10n.hwOverdue,
      ),
      ChildAssignmentState.pending => (
        LucideIcons.fileText,
        theme.colorScheme.onSurfaceVariant,
        l10n.hwNotSubmitted,
      ),
    };
    final due = a.dueDate;
    return Card(
      margin: EdgeInsets.zero,
      child: ListTile(
        leading: Icon(icon, color: color),
        title: Text(a.title),
        subtitle: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            if (a.description != null)
              Text(
                a.description!,
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
              ),
            if (due != null)
              Text(l10n.dueDate(formatDue(l10n, l10n.localeName, due))),
            Text(
              status,
              style: TextStyle(color: color, fontWeight: FontWeight.w600),
            ),
          ],
        ),
      ),
    );
  }
}
