import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/features/courses/domain/course.dart';
import 'package:mamu_learn/features/courses/domain/watch_guard.dart';
import 'package:mamu_learn/features/courses/presentation/pages/course_page.dart';

CourseLesson _l(String id) => CourseLesson(id: id, title: id, youtubeId: 'x');

void main() {
  test(
    'watching moves forward; a jump ahead is sent back; rewinding is free',
    () {
      final g = WatchGuard(watchedSec: 30);
      expect(g.onPosition(31), isNull);
      expect(g.onPosition(33), isNull, reason: 'ordinary playback');
      expect(g.reachedSec, 33);
      expect(g.onPosition(120), 33, reason: 'skip ahead → back to 33 s');
      expect(g.onPosition(5), isNull, reason: 'rewind is allowed');
      expect(
        g.onPosition(34.5),
        isNull,
        reason: 'within the slack after rewinding back up',
      );
      g.serverWatched(200);
      expect(g.onPosition(150), isNull, reason: 'the server counted more');
    },
  );

  test('next lesson crosses modules; the last has none', () {
    final c = CourseDetail(
      id: 'c',
      title: 'C',
      description: '',
      published: true,
      done: 0,
      total: 3,
      modules: [
        CourseModule(
          id: 'm1',
          title: 'A',
          completed: false,
          lessons: [_l('a'), _l('b')],
        ),
        const CourseModule(id: 'm2', title: 'B', completed: false, lessons: []),
        CourseModule(
          id: 'm3',
          title: 'C',
          completed: false,
          lessons: [_l('c')],
        ),
      ],
    );
    expect(c.nextAfter('a')?.id, 'b');
    expect(c.nextAfter('b')?.id, 'c', reason: 'an empty module is skipped');
    expect(c.nextAfter('c'), isNull);
  });

  test('clock', () {
    expect(formatClock(125), '2:05');
    expect(formatClock(3725), '1:02:05');
  });
}
