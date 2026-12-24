import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../../core/localization/l10n.dart';
import '../../../../core/realtime/realtime_client.dart';
import '../../../../core/remote_config/remote_config.dart';
import '../../../../core/remote_config/remote_config_provider.dart';
import '../../../../core/router/routes.dart';
import '../../../../core/utils/due_format.dart';
import '../../../assignments/domain/entities/assignment.dart';
import '../../../assignments/presentation/providers/assignments_provider.dart';
import '../../../groups/domain/entities/group.dart';
import '../../../groups/presentation/providers/groups_provider.dart';
import '../../../quizzes/domain/entities/quiz.dart';
import '../../../quizzes/presentation/providers/quizzes_provider.dart';

/// Что ученику сделать: несданное задание или непройденный тест.
typedef TodoItem = ({
  String groupId,
  String groupName,
  String id,
  String title,
  bool isQuiz,
  DateTime? due,
});

/// Несданные задания (сначала с ближайшим сроком) и непройденные тесты
/// (новые сверху) по всем группам.
List<TodoItem> studentTodo(
  List<Group> groups,
  Map<String, List<Assignment>> assignments,
  Map<String, List<Quiz>> quizzes,
  DateTime now,
) {
  final homework = <TodoItem>[];
  final tests = <(DateTime, TodoItem)>[];
  for (final g in groups) {
    if (g.isArchived) continue;
    for (final a in assignments[g.id] ?? const <Assignment>[]) {
      if (a.mySubmission != null) continue;
      homework.add((
        groupId: g.id,
        groupName: g.name,
        id: a.id,
        title: a.title,
        isQuiz: false,
        due: a.dueDate,
      ));
    }
    for (final q in quizzes[g.id] ?? const <Quiz>[]) {
      final done = q.myAttempts.any((t) => t.finishedAt != null);
      final closed = q.closeAt != null && q.closeAt!.isBefore(now);
      if (!q.isPublished || done || closed) continue;
      tests.add((
        q.createdAt,
        (
          groupId: g.id,
          groupName: g.name,
          id: q.id,
          title: q.title,
          isQuiz: true,
          due: q.closeAt,
        ),
      ));
    }
  }
  final far = DateTime(9999);
  homework.sort((a, b) => (a.due ?? far).compareTo(b.due ?? far));
  tests.sort((a, b) => b.$1.compareTo(a.$1));
  return [...homework, for (final t in tests) t.$2];
}

/// «Нужно сделать» на главной ученика: задание или тест — одно нажатие, без
/// поиска через группу → «Задания». Пусто — карточки нет.
class StudentTodoCard extends ConsumerStatefulWidget {
  const StudentTodoCard({super.key});

  static const shown = 5;

  @override
  ConsumerState<StudentTodoCard> createState() => _StudentTodoCardState();
}

class _StudentTodoCardState extends ConsumerState<StudentTodoCard> {
  final _loaded = <String>{};

  void _load(List<Group> groups, bool quizzesOn) {
    for (final g in groups) {
      if (!_loaded.add(g.id)) continue;
      Future.microtask(() {
        ref.read(assignmentsProvider(g.id).notifier).load();
        if (quizzesOn) ref.read(quizzesProvider(g.id).notifier).load();
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final groups = ref.watch(groupsProvider).groups;
    final quizzesOn = ref
        .watch(remoteConfigProvider)
        .isEnabled(Feature.quizzes);
    _load(groups, quizzesOn);
    // Репетитор опубликовал тест или задание — список обновляется сам.
    ref.listen(realtimeEventsProvider, (_, next) {
      final e = next.valueOrNull;
      if (e == null) return;
      for (final g in groups) {
        if (e.type == RealtimeClient.connectedEvent ||
            (e.type == 'assignments.changed' && e.groupId == g.id)) {
          ref.read(assignmentsProvider(g.id).notifier).load();
          if (quizzesOn) ref.read(quizzesProvider(g.id).notifier).load();
        }
      }
    });
    final items = studentTodo(
      groups,
      {
        for (final g in groups)
          g.id: ref.watch(assignmentsProvider(g.id)).assignments,
      },
      {
        if (quizzesOn)
          for (final g in groups)
            g.id: ref.watch(quizzesProvider(g.id)).quizzes,
      },
      DateTime.now(),
    );
    if (items.isEmpty) return const SizedBox.shrink();
    final rest = items.length - StudentTodoCard.shown;
    return Card(
      margin: const EdgeInsets.fromLTRB(16, 8, 16, 4),
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 8),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Padding(
              padding: const EdgeInsets.fromLTRB(16, 4, 16, 4),
              child: Text(
                l10n.todoTitle,
                style: Theme.of(context).textTheme.titleMedium,
              ),
            ),
            for (final t in items.take(StudentTodoCard.shown))
              ListTile(
                dense: true,
                leading: Icon(
                  t.isQuiz ? LucideIcons.clipboardCheck : LucideIcons.fileText,
                ),
                title: Text(t.title),
                subtitle: Text(
                  t.due == null
                      ? t.groupName
                      : '${t.groupName} · ${l10n.dueDate(formatDue(l10n, l10n.localeName, t.due!))}',
                ),
                onTap: () => context.push(
                  t.isQuiz
                      ? Routes.quiz(t.groupId, t.id)
                      : Routes.assignment(t.groupId, t.id),
                ),
              ),
            if (rest > 0)
              Padding(
                padding: const EdgeInsets.fromLTRB(16, 4, 16, 4),
                child: Text(
                  l10n.todoMore(rest),
                  style: Theme.of(context).textTheme.bodySmall,
                ),
              ),
          ],
        ),
      ),
    );
  }
}
