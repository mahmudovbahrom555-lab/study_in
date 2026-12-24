import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/features/assignments/domain/entities/assignment.dart';
import 'package:mamu_learn/features/groups/domain/entities/group.dart';
import 'package:mamu_learn/features/home/presentation/widgets/student_todo.dart';
import 'package:mamu_learn/features/quizzes/domain/entities/quiz.dart';

final _now = DateTime(2026, 12, 25, 12);

Group _g(String id, {bool archived = false}) => Group(
  id: id,
  teacherId: 't',
  name: 'Group $id',
  inviteCode: 'C',
  isArchived: archived,
  createdAt: DateTime(2026),
);

Assignment _a(String id, {DateTime? due, bool submitted = false}) => Assignment(
  id: id,
  groupId: 'g',
  teacherId: 't',
  title: 'HW $id',
  dueDate: due,
  createdAt: DateTime(2026, 12, 3),
  mySubmission: submitted
      ? SubmissionSummary(submittedAt: DateTime(2026, 12, 2))
      : null,
);

Quiz _q(
  String id, {
  bool published = true,
  bool finished = false,
  bool started = false,
  DateTime? closeAt,
  DateTime? created,
}) => Quiz(
  id: id,
  groupId: 'g',
  teacherId: 't',
  title: 'Test $id',
  isPublished: published,
  maxAttempts: 2,
  closeAt: closeAt,
  createdAt: created ?? DateTime(2026, 12, 10),
  myAttempts: [
    if (finished || started)
      QuizAttempt(
        id: 'a$id',
        quizId: id,
        studentId: 's',
        maxScore: 10,
        startedAt: DateTime(2026, 12, 20),
        finishedAt: finished ? DateTime(2026, 12, 20) : null,
        score: finished ? 7 : null,
      ),
  ],
);

void main() {
  test('only what is left to do, homework by due date, new tests first', () {
    final items = studentTodo(
      [_g('1'), _g('2'), _g('old', archived: true)],
      {
        '1': [
          _a('late', due: DateTime(2026, 12, 28)),
          _a('done', submitted: true),
          _a('soon', due: DateTime(2026, 12, 26)),
          _a('nodue'),
        ],
        'old': [_a('archived')],
      },
      {
        '2': [
          _q('new', created: DateTime(2026, 12, 24)),
          _q('older', created: DateTime(2026, 12, 20)),
          _q('draft', published: false),
          _q('passed', finished: true),
          _q('closed', closeAt: DateTime(2026, 12, 24)),
          _q('inprogress', started: true),
        ],
      },
      _now,
    );
    expect(items.map((i) => i.title), [
      'HW soon',
      'HW late',
      'HW nodue',
      'Test new',
      'Test older',
      'Test inprogress', // начат, но не закончен — всё ещё нужно сделать
    ]);
    expect(items.last.groupName, 'Group 2');
  });

  test('nothing to do — empty', () {
    expect(studentTodo([_g('1')], const {}, const {}, _now), isEmpty);
  });
}
