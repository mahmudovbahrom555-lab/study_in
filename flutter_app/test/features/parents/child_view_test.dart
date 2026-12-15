import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/features/parents/domain/entities/child_assignment_status.dart';
import 'package:mamu_learn/features/parents/domain/entities/child_summary.dart';

ChildAssignment a({int? grade, DateTime? submitted, bool overdue = false}) =>
    ChildAssignment(
      id: '1',
      title: 't',
      grade: grade,
      submittedAt: submitted,
      overdue: overdue,
    );

void main() {
  test('one state per assignment, grade wins', () {
    final now = DateTime(2026, 12, 10);
    expect(childAssignmentStatus(a(grade: 90, submitted: now)), ChildAssignmentState.graded);
    expect(childAssignmentStatus(a(submitted: now)), ChildAssignmentState.submitted);
    expect(childAssignmentStatus(a(overdue: true)), ChildAssignmentState.overdue);
    expect(childAssignmentStatus(a()), ChildAssignmentState.pending);
  });

  test('summary json: package, last grade, counters', () {
    final s = ChildGroupSummary.fromJson(const {
      'group_id': 'g',
      'name': 'English A1',
      'schedule': [
        {'weekday': 1, 'start_time': '17:00', 'duration_min': 60},
      ],
      'package_total': 8,
      'package_left': 7,
      'last_grade': {'value': 90, 'max_value': 100},
      'absences_30d': 1,
      'homework_overdue': 2,
    });
    expect(s.packageLeft, 7);
    expect(s.packageTotal, 8);
    expect(s.lastGradeValue, 90);
    expect(s.schedule.single.startTime, '17:00');
    expect(s.homeworkOverdue, 2);
    expect(s.homeworkPending, 0);
  });

  test('summary without package or grades', () {
    final s = ChildGroupSummary.fromJson(const {'group_id': 'g', 'name': 'x'});
    expect(s.packageTotal, isNull);
    expect(s.lastGradeValue, isNull);
    expect(s.schedule, isEmpty);
  });

  test('summary: the tutor to contact; Google sign-in has no phone', () {
    final s = ChildGroupSummary.fromJson(const {
      'group_id': 'g1',
      'name': 'IELTS',
      'teacher': {'name': 'Dilnoza', 'phone': '+998901112233'},
    });
    expect(s.teacherName, 'Dilnoza');
    expect(s.teacherPhone, '+998901112233');

    final google = ChildGroupSummary.fromJson(const {
      'group_id': 'g2',
      'name': 'Math',
      'teacher': {'name': 'Aziz', 'phone': null},
    });
    expect(google.teacherName, 'Aziz');
    expect(google.teacherPhone, isNull);
  });
}
