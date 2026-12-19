import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:intl/intl.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../../core/localization/l10n.dart';
import '../../../../core/theme/colors.dart';
import '../../../../core/widgets/error_view.dart';
import '../../../auth/presentation/providers/auth_provider.dart';
import '../../domain/entities/attendance.dart';
import '../attendance_status_l10n.dart';
import '../providers/attendance_provider.dart';

class AttendancePage extends ConsumerWidget {
  const AttendancePage({
    super.key,
    required this.groupId,
    this.isTeacher = false,
  });

  final String groupId;
  final bool isTeacher;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    if (isTeacher) return _TeacherAttendancePage(groupId: groupId);
    final params = (
      groupId: groupId,
      studentId: ref.watch(authProvider).user?.id ?? '',
    );
    return AttendanceHistoryView(
      title: context.l10n.myAttendance,
      records: ref.watch(studentAttendanceProvider(params)),
      onRetry: () => ref.invalidate(studentAttendanceProvider(params)),
    );
  }
}

Color _statusColor(AttendanceStatus s) => switch (s) {
  AttendanceStatus.present => AppColors.success,
  AttendanceStatus.absent => AppColors.error,
  AttendanceStatus.late => AppColors.warning,
  AttendanceStatus.excused => AppColors.info,
};

IconData _statusIcon(AttendanceStatus s) => switch (s) {
  AttendanceStatus.present => LucideIcons.circleCheck,
  AttendanceStatus.absent => LucideIcons.circleX,
  AttendanceStatus.late => LucideIcons.clock,
  AttendanceStatus.excused => LucideIcons.info,
};

String _fmtDate(DateTime d) => DateFormat('dd.MM.yyyy').format(d);

// ─── Репетитор: список занятия ────────────────────────────────────────────────

class _TeacherAttendancePage extends ConsumerWidget {
  const _TeacherAttendancePage({required this.groupId});

  final String groupId;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = context.l10n;
    final state = ref.watch(rosterProvider(groupId));
    final notifier = ref.read(rosterProvider(groupId).notifier);

    ref.listen(rosterProvider(groupId).select((s) => s.saveError), (_, err) {
      if (err != null) {
        ScaffoldMessenger.of(
          context,
        ).showSnackBar(SnackBar(content: Text(err)));
      }
    });

    final Widget body;
    if (state.loadError != null && state.entries.isEmpty) {
      body = ErrorView(
        error: state.loadError,
        onRetry: () => notifier.load(state.date),
      );
    } else if (state.isLoading && state.entries.isEmpty) {
      body = const Center(child: CircularProgressIndicator());
    } else if (state.entries.isEmpty) {
      body = Center(
        child: Padding(
          padding: const EdgeInsets.all(32),
          child: Text(l10n.attNoStudents, textAlign: TextAlign.center),
        ),
      );
    } else {
      body = RefreshIndicator(
        onRefresh: () => notifier.load(state.date),
        child: ListView.separated(
          padding: const EdgeInsets.only(bottom: 24),
          itemCount: state.entries.length,
          separatorBuilder: (_, __) => const Divider(height: 1, indent: 16),
          itemBuilder: (_, i) {
            final e = state.entries[i];
            return _RosterRow(
              entry: e,
              enabled: !state.isLoading && !state.saving.contains(e.studentId),
              onTap: (s) => notifier.toggle(e.studentId, s),
            );
          },
        ),
      );
    }

    return Scaffold(
      appBar: AppBar(title: Text(l10n.attendance)),
      body: Column(
        children: [
          _DayBar(groupId: groupId),
          if (state.entries.isNotEmpty)
            _Summary(state: state, onRestPresent: notifier.markRestPresent),
          if (state.entries.isNotEmpty) const _Legend(),
          SizedBox(
            height: 2,
            child: state.isLoading && state.entries.isNotEmpty
                ? const LinearProgressIndicator(minHeight: 2)
                : null,
          ),
          Expanded(child: body),
        ],
      ),
    );
  }
}

class _DayBar extends ConsumerWidget {
  const _DayBar({required this.groupId});

  final String groupId;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = context.l10n;
    final date = ref.watch(rosterProvider(groupId).select((s) => s.date));
    final isSaving = ref.watch(
      rosterProvider(groupId).select((s) => s.saving.isNotEmpty),
    );
    final notifier = ref.read(rosterProvider(groupId).notifier);
    final now = DateTime.now();
    final isToday = date == DateTime(now.year, now.month, now.day);

    return Material(
      color: Theme.of(context).colorScheme.surface,
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 4),
        child: Row(
          children: [
            IconButton(
              tooltip: l10n.attPrevDay,
              icon: const Icon(LucideIcons.chevronLeft),
              onPressed: isSaving ? null : () => notifier.shiftDay(-1),
            ),
            Expanded(
              child: TextButton.icon(
                icon: const Icon(LucideIcons.calendar, size: 18),
                label: Text(
                  isToday ? l10n.attToday(_fmtDate(date)) : _fmtDate(date),
                ),
                onPressed: isSaving
                    ? null
                    : () async {
                        final picked = await showDatePicker(
                          context: context,
                          initialDate: date,
                          firstDate: DateTime(2020),
                          lastDate: DateTime.now(),
                          helpText: l10n.pickDate,
                        );
                        if (context.mounted && picked != null) {
                          unawaited(notifier.load(picked));
                        }
                      },
              ),
            ),
            IconButton(
              tooltip: l10n.attNextDay,
              icon: const Icon(LucideIcons.chevronRight),
              // Будущие дни не отмечаем.
              onPressed: isToday || isSaving
                  ? null
                  : () => notifier.shiftDay(1),
            ),
          ],
        ),
      ),
    );
  }
}

class _Summary extends StatelessWidget {
  const _Summary({required this.state, required this.onRestPresent});

  final RosterState state;
  final VoidCallback onRestPresent;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final l10n = context.l10n;
    // Высота постоянная: когда кнопка «Остальные…» исчезает, список не должен
    // прыгать — иначе следующий тап попадёт по соседнему ученику.
    return Container(
      height: 56,
      padding: const EdgeInsets.symmetric(horizontal: 16),
      child: Row(
        children: [
          Expanded(
            child: Text(
              l10n.attMarkedOf(state.marked, state.entries.length),
              style: theme.textTheme.bodyMedium?.copyWith(
                color: theme.colorScheme.onSurfaceVariant,
              ),
            ),
          ),
          if (state.hasUnmarked)
            FilledButton.tonalIcon(
              icon: const Icon(LucideIcons.checkCheck, size: 18),
              label: Text(l10n.attRestPresent),
              onPressed: state.isLoading ? null : onRestPresent,
            ),
        ],
      ),
    );
  }
}

/// Что значат значки справа — без подсказки «i» и часы непонятны.
class _Legend extends StatelessWidget {
  const _Legend();

  @override
  Widget build(BuildContext context) {
    final style = Theme.of(context).textTheme.bodySmall;
    return Padding(
      padding: const EdgeInsets.fromLTRB(16, 0, 16, 8),
      child: Wrap(
        spacing: 12,
        runSpacing: 4,
        children: [
          for (final s in AttendanceStatus.values)
            Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                Icon(_statusIcon(s), size: 14, color: _statusColor(s)),
                const SizedBox(width: 4),
                Text(s.label(context.l10n), style: style),
              ],
            ),
        ],
      ),
    );
  }
}

/// Строка ученика: имя и статус текстом, справа 4 кнопки статуса.
/// Тап ставит статус, повторный тап по нему же снимает отметку.
class _RosterRow extends StatelessWidget {
  const _RosterRow({
    required this.entry,
    required this.enabled,
    required this.onTap,
  });

  final RosterEntry entry;
  final bool enabled;
  final void Function(AttendanceStatus) onTap;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final l10n = context.l10n;
    final status = entry.status;
    return Padding(
      padding: const EdgeInsets.fromLTRB(16, 6, 8, 6),
      child: Row(
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  entry.studentName.isEmpty ? '—' : entry.studentName,
                  style: theme.textTheme.titleMedium,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                ),
                Text(
                  status?.label(l10n) ?? l10n.attNotMarked,
                  style: theme.textTheme.bodySmall?.copyWith(
                    color: status == null
                        ? theme.colorScheme.onSurfaceVariant
                        : _statusColor(status),
                  ),
                ),
                // Ученик нажал «Опаздываю» / «Не приду» — подсказка, отметку
                // всё равно ставит репетитор.
                if (entry.notice != null)
                  Text(
                    entry.notice == 'absent'
                        ? l10n.attNoticeAbsent
                        : l10n.attNoticeLate,
                    style: theme.textTheme.bodySmall?.copyWith(
                      color: _statusColor(
                        entry.notice == 'absent'
                            ? AttendanceStatus.absent
                            : AttendanceStatus.late,
                      ),
                      fontWeight: FontWeight.w600,
                    ),
                  ),
              ],
            ),
          ),
          for (final s in AttendanceStatus.values)
            _StatusButton(
              status: s,
              selected: status == s,
              enabled: enabled,
              onTap: () => onTap(s),
            ),
        ],
      ),
    );
  }
}

class _StatusButton extends StatelessWidget {
  const _StatusButton({
    required this.status,
    required this.selected,
    required this.enabled,
    required this.onTap,
  });

  final AttendanceStatus status;
  final bool selected;
  final bool enabled;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final color = _statusColor(status);
    final muted = Theme.of(context).colorScheme.outline;
    return Semantics(
      selected: selected,
      child: IconButton(
        tooltip: status.label(context.l10n),
        isSelected: selected,
        onPressed: enabled ? onTap : null,
        style: IconButton.styleFrom(
          backgroundColor: selected ? color.withValues(alpha: 0.15) : null,
        ),
        icon: Icon(_statusIcon(status), color: selected ? color : muted),
      ),
    );
  }
}

// ─── Ученик/родитель: история ─────────────────────────────────────────────────

/// История посещаемости одного ученика. Данные приходят снаружи: ученик берёт
/// свою, родитель — ребёнка через свой модуль (разные эндпоинты и права).
class AttendanceHistoryView extends StatelessWidget {
  const AttendanceHistoryView({
    super.key,
    required this.title,
    required this.records,
    required this.onRetry,
  });

  final String title;
  final AsyncValue<List<Attendance>> records;
  final VoidCallback onRetry;

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: Text(title)),
      body: records.when(
        loading: () => const Center(child: CircularProgressIndicator()),
        error: (e, _) => ErrorView(error: e, onRetry: onRetry),
        data: (list) {
          if (list.isEmpty) return Center(child: Text(context.l10n.noData));
          return Column(
            children: [
              _StatsBanner(list: list),
              Expanded(
                child: ListView.builder(
                  itemCount: list.length,
                  itemBuilder: (_, i) => _HistoryTile(record: list[i]),
                ),
              ),
            ],
          );
        },
      ),
    );
  }
}

/// Итог по статусам — цветные плашки, как значки в списке. Раньше четыре
/// подписи стояли в одну строку и на телефоне слипались (отзыв, 2026-12-01).
class _StatsBanner extends StatelessWidget {
  const _StatsBanner({required this.list});

  final List<Attendance> list;

  @override
  Widget build(BuildContext context) {
    final counts = <AttendanceStatus, int>{};
    for (final a in list) {
      counts[a.status] = (counts[a.status] ?? 0) + 1;
    }
    return Padding(
      padding: const EdgeInsets.fromLTRB(16, 12, 16, 4),
      child: LayoutBuilder(
        builder: (context, constraints) {
          // На телефоне — сетка 2×2, на широком экране — один ряд.
          final perRow = constraints.maxWidth < 480 ? 2 : 4;
          const gap = 8.0;
          final width = (constraints.maxWidth - gap * (perRow - 1)) / perRow;
          return Wrap(
            spacing: gap,
            runSpacing: gap,
            children: [
              for (final s in AttendanceStatus.values)
                SizedBox(
                  width: width,
                  child: _StatTile(status: s, count: counts[s] ?? 0),
                ),
            ],
          );
        },
      ),
    );
  }
}

class _StatTile extends StatelessWidget {
  const _StatTile({required this.status, required this.count});

  final AttendanceStatus status;
  final int count;

  @override
  Widget build(BuildContext context) {
    final color = _statusColor(status);
    final theme = Theme.of(context);
    final countStyle = theme.textTheme.titleLarge?.copyWith(
      fontWeight: FontWeight.bold,
    );
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.12),
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: color.withValues(alpha: 0.35)),
      ),
      child: Row(
        children: [
          Icon(_statusIcon(status), color: color, size: 22),
          const SizedBox(width: 10),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text('$count', style: countStyle),
                Text(
                  status.label(context.l10n),
                  style: theme.textTheme.labelSmall,
                  maxLines: 2,
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _HistoryTile extends StatelessWidget {
  const _HistoryTile({required this.record});

  final Attendance record;

  @override
  Widget build(BuildContext context) {
    final color = _statusColor(record.status);
    final date = DateTime.tryParse(record.lessonDate);
    return ListTile(
      leading: CircleAvatar(
        backgroundColor: color.withValues(alpha: 0.15),
        child: Icon(_statusIcon(record.status), color: color, size: 20),
      ),
      title: Text(record.status.label(context.l10n)),
      subtitle: Text(date == null ? record.lessonDate : _fmtDate(date)),
    );
  }
}
