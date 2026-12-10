import '../../../core/router/routes.dart';
import '../domain/entities/notification.dart';

/// Куда ведёт уведомление: экран того, о чём оно. null — только отметить
/// прочитанным (старые уведомления без ссылок, неизвестный тип).
String? notificationTarget(AppNotification n, {required String? role}) {
  final group = n.data['group_id'];
  final assignment = n.data['assignment_id'];
  // Родитель не открывает группы ребёнка — его экран с успехами ребёнка.
  if (role == 'parent') {
    return switch (n.type) {
      'child_absent' || 'package_low' => Routes.home,
      _ => null,
    };
  }
  if (group == null) return null;
  return switch (n.type) {
    'new_assignment' ||
    'homework_graded' ||
    'homework_submitted' when assignment != null =>
      Routes.assignment(group, assignment),
    'student_late' || 'student_absent' => Routes.groupAttendance(group),
    'join_request' || 'package_low' || 'lesson_soon' => Routes.group(group),
    _ => null,
  };
}
