import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../../core/localization/l10n.dart';

import '../../../auth/presentation/providers/auth_provider.dart';
import '../providers/assignments_provider.dart';
import 'review_submissions_page.dart';
import 'submit_work_page.dart';

/// Задание по ссылке: репетитору — проверка работ, ученику — сдача.
/// Задание берём из уже загруженного списка группы.
class AssignmentPage extends ConsumerStatefulWidget {
  const AssignmentPage({
    super.key,
    required this.groupId,
    required this.assignmentId,
  });

  final String groupId;
  final String assignmentId;

  @override
  ConsumerState<AssignmentPage> createState() => _AssignmentPageState();
}

class _AssignmentPageState extends ConsumerState<AssignmentPage> {
  /// Список проверен после открытия: задания в нём нет — удалено или нет
  /// доступа, а не «ещё грузится».
  bool _checked = false;

  @override
  void initState() {
    super.initState();
    // Список мог загрузиться раньше (главный экран) — без задания, которое
    // дали после: по уведомлению о нём был вечный индикатор загрузки.
    final known = ref
        .read(assignmentsProvider(widget.groupId))
        .assignments
        .any((a) => a.id == widget.assignmentId);
    if (known) {
      _checked = true;
    } else {
      Future.microtask(() async {
        await ref.read(assignmentsProvider(widget.groupId).notifier).load();
        if (mounted) setState(() => _checked = true);
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final state = ref.watch(assignmentsProvider(widget.groupId));
    final a = state.assignments
        .where((a) => a.id == widget.assignmentId)
        .firstOrNull;
    if (a == null) {
      return Scaffold(
        appBar: AppBar(),
        body: Center(
          child: _checked && !state.isLoading
              ? Padding(
                  padding: const EdgeInsets.all(24),
                  child: Text(
                    state.error ?? context.l10n.errNotFound,
                    textAlign: TextAlign.center,
                  ),
                )
              : const CircularProgressIndicator(),
        ),
      );
    }
    // Проверяет работы автор задания; остальные — сдают.
    final isAuthor = ref.watch(authProvider).user?.id == a.teacherId;
    return isAuthor
        ? ReviewSubmissionsPage(assignment: a)
        : SubmitWorkPage(assignment: a);
  }
}
