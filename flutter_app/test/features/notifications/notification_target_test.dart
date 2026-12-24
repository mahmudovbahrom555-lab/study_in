import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/core/router/routes.dart';
import 'package:mamu_learn/features/notifications/domain/entities/notification.dart';
import 'package:mamu_learn/features/notifications/presentation/notification_target.dart';

AppNotification n(String type, Map<String, String> data) => AppNotification(
  id: '1',
  title: 't',
  body: 'b',
  isRead: false,
  createdAt: DateTime(2026),
  type: type,
  data: {'type': type, ...data},
);

void main() {
  const g = 'g1', a = 'a1';

  test('homework events open the assignment', () {
    for (final t in [
      'new_assignment',
      'homework_graded',
      'homework_submitted',
    ]) {
      expect(
        notificationTarget(
          n(t, {'group_id': g, 'assignment_id': a}),
          role: 'student',
        ),
        Routes.assignment(g, a),
        reason: t,
      );
    }
  });

  test('tutor: late/absent open attendance, join request opens the group', () {
    expect(
      notificationTarget(n('student_late', {'group_id': g}), role: 'teacher'),
      '${Routes.groupAttendance(g)}?role=teacher',
    );
    expect(
      notificationTarget(n('join_request', {'group_id': g}), role: 'teacher'),
      Routes.group(g),
    );
  });

  test('lesson started opens the group (the page opens the link itself)', () {
    expect(
      notificationTarget(
        n('lesson_started', {
          'group_id': g,
          'url': 'https://meet.google.com/x',
        }),
        role: 'student',
      ),
      Routes.group(g),
    );
  });

  test('parent goes to the child screen, never into the group', () {
    expect(
      notificationTarget(n('child_absent', {'group_id': g}), role: 'parent'),
      Routes.home,
    );
    expect(
      notificationTarget(n('weekly_digest', {}), role: 'parent'),
      Routes.home,
    );
    expect(
      notificationTarget(
        n('new_assignment', {'group_id': g, 'assignment_id': a}),
        role: 'parent',
      ),
      isNull,
    );
  });

  test('old notifications without links just get marked read', () {
    expect(
      notificationTarget(n('homework_graded', {}), role: 'student'),
      isNull,
    );
    expect(
      notificationTarget(n('new_assignment', {'group_id': g}), role: 'student'),
      isNull,
    );
  });
}
