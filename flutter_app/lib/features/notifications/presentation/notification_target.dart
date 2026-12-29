import '../../../core/router/routes.dart';
import '../domain/entities/notification.dart';

const _assignmentKinds = {
  'new_assignment',
  'homework_graded',
  'homework_submitted',
};
const _groupKinds = {
  'join_request',
  'student_joined',
  'package_low',
  'lesson_soon',
  'lesson_started',
};
const _attendanceKinds = {'student_late', 'student_absent'};
const _parentKinds = {'child_absent', 'package_low', 'weekly_digest'};

/// Куда ведёт уведомление: экран того, о чём оно. null — только отметить
/// прочитанным (старые уведомления без ссылок, неизвестный тип).
String? notificationTarget(AppNotification n, {required String? role}) {
  final type = n.type;
  // Родитель не открывает группы ребёнка — его экран с успехами ребёнка.
  if (role == 'parent') {
    return _parentKinds.contains(type) ? Routes.home : null;
  }
  final group = n.data['group_id'];
  if (group == null) return null;
  final assignment = n.data['assignment_id'];
  if (_assignmentKinds.contains(type)) {
    return assignment == null ? null : Routes.assignment(group, assignment);
  }
  // Экран посещаемости выбирает вид по ?role= (так же открывает группа):
  // без него репетитор видел «Мою посещаемость» ученика — пустую.
  if (_attendanceKinds.contains(type)) {
    return '${Routes.groupAttendance(group)}?role=$role';
  }
  if (_groupKinds.contains(type)) return Routes.group(group);
  return null;
}
