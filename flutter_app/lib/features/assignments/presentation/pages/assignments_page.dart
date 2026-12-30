import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/intl.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../../core/realtime/realtime_client.dart';
import '../../../../core/utils/due_format.dart';
import '../../../../core/remote_config/remote_config.dart';
import '../../../../core/remote_config/remote_config_provider.dart';
import '../../../../core/router/routes.dart';
import '../../../../core/theme/colors.dart';
import '../../../quizzes/presentation/providers/quizzes_provider.dart';
import '../../../quizzes/domain/entities/quiz.dart';
import '../../../quizzes/presentation/widgets/create_quiz_sheet.dart';
import '../../../quizzes/presentation/widgets/quiz_list_item.dart';
import '../../../groups/presentation/providers/groups_provider.dart';
import '../../domain/entities/assignment.dart';
import '../providers/assignments_provider.dart';
import '../../../../core/localization/l10n.dart';

class AssignmentsPage extends ConsumerStatefulWidget {
  const AssignmentsPage({super.key, required this.groupId});

  final String groupId;

  @override
  ConsumerState<AssignmentsPage> createState() => _AssignmentsPageState();
}

class _AssignmentsPageState extends ConsumerState<AssignmentsPage> {
  @override
  void initState() {
    super.initState();
    Future.microtask(() {
      ref.read(assignmentsProvider(widget.groupId).notifier).load();
      if (ref.read(remoteConfigProvider).isEnabled(Feature.quizzes)) {
        ref.read(quizzesProvider(widget.groupId).notifier).load();
      }
    });
  }

  @override
  Widget build(BuildContext context) {
    final state = ref.watch(assignmentsProvider(widget.groupId));
    final isTeacher = ref.watch(isGroupOwnerProvider(widget.groupId));
    final quizzesOn = ref
        .watch(remoteConfigProvider)
        .isEnabled(Feature.quizzes);
    // Репетитор опубликовал тест или задание — список обновляется сам, без
    // «потянуть вниз»; после обрыва связи — тоже (события могли пройти мимо).
    ref.listen(realtimeEventsProvider, (_, next) {
      final e = next.valueOrNull;
      if (e == null) return;
      if (e.type == RealtimeClient.connectedEvent ||
          (e.type == 'assignments.changed' && e.groupId == widget.groupId)) {
        unawaited(_reload(quizzesOn));
      }
    });

    return Scaffold(
      appBar: AppBar(title: Text(context.l10n.tabAssignments)),
      floatingActionButton: isTeacher
          ? Semantics(
              container: true,
              identifier: 'assignments.add',
              child: FloatingActionButton(
                tooltip: context.l10n.createAssignment,
                onPressed: () => quizzesOn
                    ? _chooseWhatToCreate(context)
                    : _showCreateSheet(context),
                child: const Icon(LucideIcons.plus),
              ),
            )
          : null,
      body: Builder(
        builder: (_) {
          // Домашка и тесты — один список: ученику важно «что сдать»,
          // а не какого это вида (владелец 2026-12-10). Новые сверху.
          var quizzes = const <Quiz>[];
          if (quizzesOn) {
            quizzes = ref.watch(quizzesProvider(widget.groupId)).quizzes;
          }
          final items = <Object>[...state.assignments, ...quizzes];
          items.sort((x, y) => _createdAt(y).compareTo(_createdAt(x)));
          if (state.isLoading && items.isEmpty) {
            return const Center(child: CircularProgressIndicator());
          }
          if (items.isEmpty) {
            return Center(child: Text(context.l10n.noAssignments));
          }
          return RefreshIndicator(
            onRefresh: () => _reload(quizzesOn),
            child: ListView.builder(
              padding: const EdgeInsets.all(12),
              itemCount: items.length,
              itemBuilder: (_, i) {
                final item = items[i];
                if (item is Quiz) {
                  return QuizListItem(
                    quiz: item,
                    isTeacher: isTeacher,
                    groupId: widget.groupId,
                  );
                }
                return _AssignmentCard(
                  assignment: item as Assignment,
                  isTeacher: isTeacher,
                  groupId: widget.groupId,
                );
              },
            ),
          );
        },
      ),
    );
  }

  static DateTime _createdAt(Object item) =>
      item is Quiz ? item.createdAt : (item as Assignment).createdAt;

  Future<void> _reload(bool quizzesOn) async {
    final assignments = ref.read(assignmentsProvider(widget.groupId).notifier);
    final quizzes = ref.read(quizzesProvider(widget.groupId).notifier);
    await Future.wait([assignments.load(), if (quizzesOn) quizzes.load()]);
  }

  /// «+» у репетитора: домашнее задание или тест.
  void _chooseWhatToCreate(BuildContext context) {
    final l10n = context.l10n;
    showModalBottomSheet<void>(
      context: context,
      showDragHandle: true,
      builder: (sheet) => SafeArea(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Semantics(
              container: true,
              identifier: 'create.homework',
              child: ListTile(
                leading: const Icon(LucideIcons.fileText),
                title: Text(l10n.createHomework),
                subtitle: Text(l10n.createHomeworkHint),
                onTap: () {
                  Navigator.pop(sheet);
                  _showCreateSheet(context);
                },
              ),
            ),
            Semantics(
              container: true,
              identifier: 'create.quiz',
              child: ListTile(
                leading: const Icon(LucideIcons.clipboardCheck),
                title: Text(l10n.createQuizItem),
                subtitle: Text(l10n.createQuizHint),
                onTap: () {
                  Navigator.pop(sheet);
                  _showCreateQuiz(context);
                },
              ),
            ),
          ],
        ),
      ),
    );
  }

  /// Тест: после создания сразу открываем его — там вставка вопросов и ИИ.
  void _showCreateQuiz(BuildContext context) {
    final router = GoRouter.of(context);
    final groupId = widget.groupId;
    showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      useSafeArea: true,
      builder: (_) => CreateQuizSheet(
        aiEnabled: ref.read(remoteConfigProvider).isEnabled(Feature.aiQuizzes),
        onSubmit:
            ({
              required String title,
              String? description,
              int maxAttempts = 1,
              int? timeLimit,
              bool instantFeedback = false,
              bool shuffle = false,
              bool withAi = false,
            }) async {
              final quiz = await ref
                  .read(quizzesProvider(groupId).notifier)
                  .createQuiz(
                    title: title,
                    description: description,
                    maxAttempts: maxAttempts,
                    timeLimit: timeLimit,
                    instantFeedback: instantFeedback,
                    shuffle: shuffle,
                  );
              if (quiz != null) {
                unawaited(
                  router.push(
                    Routes.quiz(groupId, quiz.id, ai: withAi, paste: !withAi),
                  ),
                );
              }
            },
      ),
    );
  }

  void _showCreateSheet(BuildContext context) {
    showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      useSafeArea: true,
      builder: (_) => _CreateAssignmentSheet(
        onSubmit: ({required title, description, dueDate}) {
          ref
              .read(assignmentsProvider(widget.groupId).notifier)
              .create(title: title, description: description, dueDate: dueDate);
        },
      ),
    );
  }
}

// ─── Assignment card ──────────────────────────────────────────────────────────

class _AssignmentCard extends ConsumerWidget {
  const _AssignmentCard({
    required this.assignment,
    required this.isTeacher,
    required this.groupId,
  });

  final Assignment assignment;
  final bool isTeacher;
  final String groupId;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final theme = Theme.of(context);
    final l10n = context.l10n;
    final a = assignment;
    final (statusIcon, statusColor, statusText) = _status(context);

    return Card(
      margin: const EdgeInsets.only(bottom: 8),
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        onTap: () => context.push(Routes.assignment(groupId, a.id)),
        child: Padding(
          padding: const EdgeInsets.fromLTRB(16, 12, 4, 12),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Padding(
                padding: const EdgeInsets.only(top: 2),
                child: Icon(statusIcon, color: statusColor),
              ),
              const SizedBox(width: 12),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(a.title, style: theme.textTheme.titleMedium),
                    if (a.description != null)
                      Text(
                        a.description!,
                        maxLines: 2,
                        overflow: TextOverflow.ellipsis,
                        style: theme.textTheme.bodyMedium,
                      ),
                    if (a.dueDate != null)
                      Text(
                        l10n.dueDate(
                          formatDue(l10n, l10n.localeName, a.dueDate!),
                        ),
                        style: theme.textTheme.bodySmall?.copyWith(
                          color: a.isOverdue ? theme.colorScheme.error : null,
                        ),
                      ),
                    const SizedBox(height: 4),
                    Text(
                      statusText,
                      style: theme.textTheme.labelLarge?.copyWith(
                        color: statusColor,
                      ),
                    ),
                  ],
                ),
              ),
              if (isTeacher)
                PopupMenuButton<void>(
                  icon: const Icon(LucideIcons.ellipsisVertical),
                  itemBuilder: (_) => [
                    PopupMenuItem(
                      onTap: () => ref
                          .read(assignmentsProvider(groupId).notifier)
                          .delete(a.id),
                      child: Text(
                        l10n.deleteAssignment,
                        style: TextStyle(color: theme.colorScheme.error),
                      ),
                    ),
                  ],
                ),
            ],
          ),
        ),
      ),
    );
  }

  /// Статус всегда текстом, цвет — только подсказка.
  (IconData, Color, String) _status(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final l10n = context.l10n;
    final a = assignment;
    if (isTeacher) {
      final st = a.stats;
      final toReview = st?.ungraded ?? 0;
      final text = [
        l10n.hwSubmittedCount(st?.submitted ?? 0),
        if (toReview > 0) l10n.hwToReview(toReview),
      ].join(' · ');
      return (
        LucideIcons.fileCheck,
        toReview > 0 ? scheme.primary : scheme.onSurfaceVariant,
        text,
      );
    }
    final mine = a.mySubmission;
    if (mine?.grade != null) {
      return (
        LucideIcons.circleCheck,
        AppColors.success,
        l10n.gradeValue('${mine!.grade}'),
      );
    }
    if (mine != null) {
      return (LucideIcons.clock, scheme.primary, l10n.hwSubmitted);
    }
    if (a.isOverdue) {
      return (LucideIcons.circleAlert, scheme.error, l10n.hwOverdue);
    }
    return (
      LucideIcons.fileCheck,
      scheme.onSurfaceVariant,
      l10n.hwNotSubmitted,
    );
  }
}

// ─── Create assignment sheet ──────────────────────────────────────────────────

class _CreateAssignmentSheet extends StatefulWidget {
  const _CreateAssignmentSheet({required this.onSubmit});

  final void Function({
    required String title,
    String? description,
    DateTime? dueDate,
  })
  onSubmit;

  @override
  State<_CreateAssignmentSheet> createState() => _CreateAssignmentSheetState();
}

class _CreateAssignmentSheetState extends State<_CreateAssignmentSheet> {
  final _titleCtrl = TextEditingController();
  final _descCtrl = TextEditingController();
  DateTime? _dueDate;

  @override
  void dispose() {
    _titleCtrl.dispose();
    _descCtrl.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final fmt = DateFormat('dd.MM.yyyy HH:mm');
    return SingleChildScrollView(
      padding: EdgeInsets.only(
        left: 16,
        right: 16,
        top: 16,
        bottom: MediaQuery.viewInsetsOf(context).bottom + 16,
      ),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            context.l10n.newAssignment,
            style: Theme.of(context).textTheme.titleLarge,
          ),
          const SizedBox(height: 16),
          Semantics(
            container: true,
            identifier: 'hw.title',
            child: TextField(
              controller: _titleCtrl,
              decoration: InputDecoration(
                labelText: context.l10n.titleRequired,
                border: const OutlineInputBorder(),
              ),
            ),
          ),
          const SizedBox(height: 12),
          TextField(
            controller: _descCtrl,
            decoration: InputDecoration(
              labelText: context.l10n.description,
              border: const OutlineInputBorder(),
            ),
            maxLines: 3,
          ),
          const SizedBox(height: 12),
          OutlinedButton.icon(
            icon: const Icon(LucideIcons.calendar),
            label: Text(
              _dueDate == null
                  ? context.l10n.dueDateOptional
                  : fmt.format(_dueDate!),
            ),
            onPressed: () async {
              final date = await showDatePicker(
                context: context,
                initialDate: DateTime.now().add(const Duration(days: 7)),
                firstDate: DateTime.now(),
                lastDate: DateTime.now().add(const Duration(days: 365)),
              );
              // Срок — конец выбранного дня, а не полночь в его начале.
              if (date != null) {
                setState(
                  () => _dueDate = DateTime(
                    date.year,
                    date.month,
                    date.day,
                    23,
                    59,
                  ),
                );
              }
            },
          ),
          const SizedBox(height: 16),
          Semantics(
            container: true,
            identifier: 'hw.save',
            child: FilledButton(
              onPressed: () {
                final title = _titleCtrl.text.trim();
                if (title.isEmpty) return;
                widget.onSubmit(
                  title: title,
                  description: _descCtrl.text.trim().isEmpty
                      ? null
                      : _descCtrl.text.trim(),
                  dueDate: _dueDate,
                );
                Navigator.pop(context);
              },
              child: Text(context.l10n.create),
            ),
          ),
        ],
      ),
    );
  }
}
