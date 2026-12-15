import 'package:flutter/foundation.dart';

import '../../../groups/domain/entities/schedule_slot.dart';

/// Сводка по одной группе ребёнка — для карточки у родителя.
@immutable
class ChildGroupSummary {
  const ChildGroupSummary({
    required this.groupId,
    required this.name,
    this.subject,
    this.schedule = const [],
    this.packageTotal,
    this.packageLeft,
    this.lastGradeValue,
    this.lastGradeMax,
    this.absences30d = 0,
    this.late30d = 0,
    this.homeworkOverdue = 0,
    this.homeworkPending = 0,
    this.teacherName,
    this.teacherPhone,
  });

  factory ChildGroupSummary.fromJson(Map<String, dynamic> j) {
    final last = j['last_grade'] as Map<String, dynamic>?;
    final teacher = j['teacher'] as Map<String, dynamic>?;
    return ChildGroupSummary(
      groupId: j['group_id'] as String,
      name: j['name'] as String? ?? '',
      subject: j['subject'] as String?,
      schedule: [
        for (final s in (j['schedule'] as List<dynamic>? ?? const []))
          ScheduleSlot.fromJson(s as Map<String, dynamic>),
      ],
      packageTotal: j['package_total'] as int?,
      packageLeft: j['package_left'] as int?,
      lastGradeValue: (last?['value'] as num?)?.toDouble(),
      lastGradeMax: (last?['max_value'] as num?)?.toDouble(),
      absences30d: j['absences_30d'] as int? ?? 0,
      late30d: j['late_30d'] as int? ?? 0,
      homeworkOverdue: j['homework_overdue'] as int? ?? 0,
      homeworkPending: j['homework_pending'] as int? ?? 0,
      teacherName: teacher?['name'] as String?,
      teacherPhone: teacher?['phone'] as String?,
    );
  }

  final String groupId;
  final String name;
  final String? subject;
  final List<ScheduleSlot> schedule;

  /// Абонемент: null — абонемента нет.
  final int? packageTotal;
  final int? packageLeft;
  final double? lastGradeValue;
  final double? lastGradeMax;
  final int absences30d;
  final int late30d;
  final int homeworkOverdue;
  final int homeworkPending;

  /// Репетитор группы — родителю, чтобы связаться. Телефона нет у вошедших
  /// через Google.
  final String? teacherName;
  final String? teacherPhone;
}

/// Задание группы и что с ним у ребёнка.
@immutable
class ChildAssignment {
  const ChildAssignment({
    required this.id,
    required this.title,
    required this.overdue,
    this.description,
    this.dueDate,
    this.submittedAt,
    this.grade,
  });

  factory ChildAssignment.fromJson(Map<String, dynamic> j) => ChildAssignment(
    id: j['id'] as String,
    title: j['title'] as String? ?? '',
    description: j['description'] as String?,
    dueDate: _date(j['due_date']),
    submittedAt: _date(j['submitted_at']),
    grade: j['grade'] as int?,
    overdue: j['overdue'] as bool? ?? false,
  );

  final String id;
  final String title;
  final String? description;
  final DateTime? dueDate;
  final DateTime? submittedAt;
  final int? grade;
  final bool overdue;
}

DateTime? _date(Object? v) =>
    v == null ? null : DateTime.parse(v as String).toLocal();
