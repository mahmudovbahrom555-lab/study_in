import 'package:flutter/foundation.dart';

@immutable
class Grade {
  const Grade({
    required this.id,
    required this.groupId,
    required this.studentId,
    required this.teacherId,
    required this.subject,
    required this.value,
    required this.maxValue,
    required this.gradedAt,
    required this.createdAt,
    this.studentName = '',
    this.isHomework = false,
    this.isQuiz = false,
    this.comment,
    this.assignmentId,
  });

  final String id;
  final String groupId;
  final String studentId;
  final String studentName;
  final String teacherId;
  final String subject;
  final double value;
  final double maxValue;
  final String? comment;

  /// У оценки за ДЗ — задание, где её проверяют и меняют.
  final String? assignmentId;

  /// Оценка за ДЗ: ставится и меняется при проверке работы, в журнале — только чтение.
  final bool isHomework;

  /// Результат теста: ставится сам (лучшая попытка), руками не меняется.
  final bool isQuiz;
  final DateTime gradedAt;
  final DateTime createdAt;

  double get percentage => maxValue > 0 ? value / maxValue * 100 : 0;
}
