import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/intl.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../../core/localization/l10n.dart';
import '../../../../core/network/error_message.dart';
import '../../../../core/theme/colors.dart';
import '../../../../core/widgets/error_view.dart';
import '../../../auth/presentation/providers/auth_provider.dart';
import '../../../groups/domain/entities/group.dart';
import '../../../groups/presentation/providers/groups_provider.dart';
import '../../domain/entities/grade.dart';
import '../providers/grades_provider.dart';
import '../widgets/add_grade_sheet.dart';
import '../../../../core/router/routes.dart';

class GradesPage extends ConsumerStatefulWidget {
  const GradesPage({super.key, required this.groupId, this.isTeacher = false});

  final String groupId;
  final bool isTeacher;

  @override
  ConsumerState<GradesPage> createState() => _GradesPageState();
}

class _GradesPageState extends ConsumerState<GradesPage> {
  @override
  void initState() {
    super.initState();
    Future.microtask(_load);
  }

  void _load() {
    if (widget.isTeacher) {
      ref.read(groupGradesProvider(widget.groupId).notifier).load();
      return;
    }
    // Ученик: свежие оценки при каждом открытии. Список живёт всю сессию, и
    // без этого новая оценка была не видна до перезагрузки приложения.
    final params = (
      groupId: widget.groupId,
      studentId: ref.read(authProvider).user?.id ?? '',
    );
    if (!ref.read(studentGradesProvider(params)).isLoading) {
      ref.read(studentGradesProvider(params).notifier).load();
    }
  }

  @override
  Widget build(BuildContext context) {
    if (widget.isTeacher) {
      return _TeacherView(groupId: widget.groupId);
    }
    final params = (
      groupId: widget.groupId,
      studentId: ref.watch(authProvider).user?.id ?? '',
    );
    return GradeHistoryView(
      title: context.l10n.myGrades,
      grades: ref.watch(studentGradesProvider(params)),
      onRetry: () => ref.invalidate(studentGradesProvider(params)),
    );
  }
}

// ─── Teacher view ─────────────────────────────────────────────────────────────

class _TeacherView extends ConsumerWidget {
  const _TeacherView({required this.groupId});

  final String groupId;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final state = ref.watch(groupGradesProvider(groupId));
    final notifier = ref.read(groupGradesProvider(groupId).notifier);

    return Scaffold(
      appBar: AppBar(title: Text(context.l10n.gradebook)),
      floatingActionButton: FloatingActionButton(
        tooltip: context.l10n.addGrade,
        onPressed: () => _showAdd(context, ref),
        child: const Icon(LucideIcons.plus),
      ),
      body: Builder(
        builder: (_) {
          if (state.isLoading && state.grades.isEmpty) {
            return const Center(child: CircularProgressIndicator());
          }
          if (state.error != null && state.grades.isEmpty) {
            return ErrorView(message: state.error, onRetry: notifier.load);
          }
          if (state.grades.isEmpty) {
            return Center(child: Text(context.l10n.noGrades));
          }
          final students = _byStudent(state.grades);
          return RefreshIndicator(
            onRefresh: notifier.load,
            child: ListView.builder(
              padding: const EdgeInsets.only(bottom: 88), // не под кнопкой «+»
              itemCount: students.length,
              itemBuilder: (_, i) => _StudentGrades(
                grades: students[i],
                onDelete: (g) =>
                    () => _confirmDelete(context, ref, g),
                // Оценку за ДЗ меняют в проверке работы — открываем задание.
                onOpen: (g) => g.isHomework && g.assignmentId != null
                    ? () => context.push(
                        Routes.assignment(groupId, g.assignmentId!),
                      )
                    : null,
              ),
            ),
          );
        },
      ),
    );
  }

  Future<void> _showAdd(BuildContext context, WidgetRef ref) async {
    // Ученики для выбора — из списка группы (обычно уже загружен на её странице).
    if (ref.read(membersProvider(groupId)).valueOrNull == null) {
      await ref.read(membersProvider(groupId).notifier).load();
    }
    if (!context.mounted) return;
    final membersState = ref.read(membersProvider(groupId));
    final members = membersState.valueOrNull ?? const <GroupMember>[];
    if (members.isEmpty) {
      final text = membersState.hasError
          ? userErrorMessage(membersState.error!)
          : context.l10n.noStudentsToGrade;
      ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(text)));
      return;
    }
    await showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      useSafeArea: true,
      builder: (_) => AddGradeSheet(
        students: members,
        onSubmit: ref.read(groupGradesProvider(groupId).notifier).createGrade,
      ),
    );
  }

  Future<void> _confirmDelete(
    BuildContext context,
    WidgetRef ref,
    Grade g,
  ) async {
    final l10n = context.l10n;
    final ok = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(l10n.deleteGradeQ),
        content: Text(
          [
            l10n.deleteGradeBody(
              g.studentName.isEmpty ? '—' : g.studentName,
              '${formatScore(g.value, l10n.localeName)} / ${formatScore(g.maxValue, l10n.localeName)}',
              g.subject,
            ),
            if (g.isHomework) l10n.deleteHomeworkGradeNote,
          ].join('\n\n'),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx, false),
            child: Text(l10n.cancel),
          ),
          TextButton(
            onPressed: () => Navigator.pop(ctx, true),
            child: Text(
              l10n.delete,
              style: TextStyle(color: Theme.of(ctx).colorScheme.error),
            ),
          ),
        ],
      ),
    );
    if (ok != true) return;
    final error = await ref
        .read(groupGradesProvider(groupId).notifier)
        .deleteGrade(g.id);
    if (error != null && context.mounted) {
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text(error)));
    }
  }
}

/// Балл без лишних нулей и с десятичным разделителем языка: «4,5», «85».
String formatScore(double v, String locale) => NumberFormat.decimalPattern(
  locale,
).format(double.parse(v.toStringAsFixed(2)));

// ─── Grade history (student, parent) ─────────────────────────────────────────

/// Оценки одного ученика. Данные приходят снаружи: ученик берёт свои,
/// родитель — ребёнка через свой модуль (у них разные эндпоинты и права).
class GradeHistoryView extends StatelessWidget {
  const GradeHistoryView({
    super.key,
    required this.title,
    required this.grades,
    required this.onRetry,
  });

  final String title;
  final AsyncValue<List<Grade>> grades;
  final VoidCallback onRetry;

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: Text(title)),
      body: grades.when(
        loading: () => const Center(child: CircularProgressIndicator()),
        error: (e, _) => ErrorView(error: e, onRetry: onRetry),
        data: (grades) {
          if (grades.isEmpty) {
            return Center(child: Text(context.l10n.noGrades));
          }
          return Column(
            children: [
              _SummaryBar(grades: grades),
              Expanded(
                child: ListView.builder(
                  itemCount: grades.length,
                  itemBuilder: (_, i) => _GradeTile(grade: grades[i]),
                ),
              ),
            ],
          );
        },
      ),
    );
  }
}

// ─── Summary bar ─────────────────────────────────────────────────────────────

class _SummaryBar extends StatelessWidget {
  const _SummaryBar({required this.grades});

  final List<Grade> grades;

  @override
  Widget build(BuildContext context) {
    if (grades.isEmpty) return const SizedBox.shrink();
    final avg =
        grades.map((g) => g.percentage).reduce((a, b) => a + b) / grades.length;
    return Container(
      color: Theme.of(context).colorScheme.primaryContainer,
      padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 10),
      child: Row(
        children: [
          const Icon(LucideIcons.chartColumn),
          const SizedBox(width: 8),
          Text(
            context.l10n.gradesSummary(
              formatScore(
                double.parse(avg.toStringAsFixed(1)),
                context.l10n.localeName,
              ),
              grades.length,
            ),
            style: Theme.of(context).textTheme.bodyMedium,
          ),
        ],
      ),
    );
  }
}

// ─── Grade tile ───────────────────────────────────────────────────────────────

/// Оценки по ученикам (журнал репетитора, владельцы 2026-12-02): раньше все
/// оценки шли вперемешку по датам. Сверху — у кого средний ниже 60%, им нужна
/// помощь; дальше по имени. Внутри ученика — от новых к старым.
List<List<Grade>> _byStudent(List<Grade> grades) {
  final map = <String, List<Grade>>{};
  for (final g in grades) {
    map.putIfAbsent(g.studentId, () => []).add(g);
  }
  final out = map.values.toList();
  for (final list in out) {
    list.sort((a, b) => b.gradedAt.compareTo(a.gradedAt));
  }
  out.sort((a, b) {
    final weakA = _average(a) < 60;
    final weakB = _average(b) < 60;
    if (weakA != weakB) return weakA ? -1 : 1;
    return a.first.studentName.toLowerCase().compareTo(
      b.first.studentName.toLowerCase(),
    );
  });
  return out;
}

/// Средний в процентах: у оценок разные максимумы (7/10 и 98/100).
double _average(List<Grade> grades) =>
    grades.fold<double>(0, (sum, g) => sum + g.percentage) / grades.length;

Color _percentColor(double pct) => pct >= 80
    ? AppColors.success
    : pct >= 60
    ? AppColors.warning
    : AppColors.error;

class _StudentGrades extends StatelessWidget {
  const _StudentGrades({
    required this.grades,
    required this.onDelete,
    required this.onOpen,
  });

  final List<Grade> grades;
  final VoidCallback? Function(Grade) onDelete;
  final VoidCallback? Function(Grade) onOpen;

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final locale = l10n.localeName;
    final avg = _average(grades);
    final color = _percentColor(avg);
    final last = grades.first;
    final name = last.studentName.isEmpty ? '—' : last.studentName;
    final lastScore =
        '${formatScore(last.value, locale)}/${formatScore(last.maxValue, locale)}';
    final lastDate = DateFormat('dd.MM').format(last.gradedAt.toLocal());
    return ExpansionTile(
      leading: CircleAvatar(
        backgroundColor: color.withValues(alpha: 0.15),
        child: Text(
          '${avg.round()}%',
          style: TextStyle(
            color: color,
            fontWeight: FontWeight.bold,
            fontSize: 12,
          ),
        ),
      ),
      title: Text(name, overflow: TextOverflow.ellipsis),
      subtitle: Text(
        l10n.studentGradesSummary(grades.length, lastScore, lastDate),
      ),
      childrenPadding: const EdgeInsets.only(left: 16),
      children: [
        for (final g in grades)
          _GradeTile(grade: g, onDelete: onDelete(g), onTap: onOpen(g)),
      ],
    );
  }
}

class _GradeTile extends StatelessWidget {
  const _GradeTile({required this.grade, this.onDelete, this.onTap});

  final Grade grade;
  final VoidCallback? onDelete;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final theme = Theme.of(context);
    final locale = l10n.localeName;
    final color = _percentColor(grade.percentage);
    final score =
        '${formatScore(grade.value, locale)} / ${formatScore(grade.maxValue, locale)}';
    final date = DateFormat('dd.MM.yyyy').format(grade.gradedAt.toLocal());

    // Имя ученика — в заголовке (журнал по ученикам), здесь — за что оценка.
    final title = grade.subject;
    final details = '$score · $date';

    return ListTile(
      onTap: onTap,
      leading: CircleAvatar(
        backgroundColor: color.withValues(alpha: 0.15),
        child: Text(
          // «2» из 3 читается как двойка — не по 100-балльной шкале
          // показываем процент.
          grade.maxValue == 100
              ? formatScore(grade.value, locale)
              : '${grade.percentage.round()}%',
          style: TextStyle(
            color: color,
            fontWeight: FontWeight.bold,
            fontSize: grade.maxValue == 100 ? null : 12,
          ),
        ),
      ),
      title: Row(
        children: [
          Flexible(child: Text(title, overflow: TextOverflow.ellipsis)),
          if (grade.isHomework) ...[
            const SizedBox(width: 8),
            _KindChip(label: l10n.homeworkShort),
          ],
          if (grade.isQuiz) ...[
            const SizedBox(width: 8),
            _KindChip(label: l10n.quizShort),
          ],
        ],
      ),
      subtitle: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(details),
          if (grade.comment != null)
            Text(grade.comment!, style: theme.textTheme.bodySmall),
        ],
      ),
      isThreeLine: grade.comment != null,
      trailing: onDelete != null
          ? IconButton(
              tooltip: l10n.deleteGrade,
              icon: Icon(LucideIcons.trash2, color: theme.colorScheme.error),
              onPressed: onDelete,
            )
          : null,
    );
  }
}

class _KindChip extends StatelessWidget {
  const _KindChip({required this.label});

  final String label;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 1),
      decoration: BoxDecoration(
        color: scheme.secondaryContainer,
        borderRadius: BorderRadius.circular(6),
      ),
      child: Text(
        label,
        style: Theme.of(
          context,
        ).textTheme.labelSmall?.copyWith(color: scheme.onSecondaryContainer),
      ),
    );
  }
}
