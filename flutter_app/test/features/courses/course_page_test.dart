import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/core/localization/l10n.dart';
import 'package:mamu_learn/features/courses/data/courses_api.dart';
import 'package:mamu_learn/features/courses/domain/course.dart';
import 'package:mamu_learn/features/courses/presentation/courses_providers.dart';
import 'package:mamu_learn/features/courses/presentation/pages/course_page.dart';

class _FakeApi implements CoursesApi {
  _FakeApi(this.course);
  final CourseDetail course;
  @override
  Future<CourseDetail> get(String groupId, String courseId) async => course;
  @override
  dynamic noSuchMethod(Invocation i) => super.noSuchMethod(i);
}

CourseDetail _course({required bool student}) => CourseDetail(
  id: 'c',
  title: 'Ekskavator',
  description: '',
  published: true,
  done: student ? 1 : 0,
  total: 2,
  modules: [
    CourseModule(
      id: 'm1',
      title: 'Kirish',
      completed: student,
      lessons: [
        CourseLesson(
          id: 'a',
          title: 'Xush kelibsiz',
          youtubeId: 'x',
          durationSec: 125,
          completed: student,
          checkpoints: const [
            LessonCheckpoint(id: 'q', atSec: 30, body: 'Q', options: []),
          ],
        ),
      ],
    ),
    CourseModule(
      id: 'm2',
      title: 'Xavfsizlik',
      completed: false,
      lessons: [
        CourseLesson(
          id: 'b',
          title: 'Kabina',
          youtubeId: 'y',
          locked: student,
          durationSec: 600,
        ),
      ],
    ),
  ],
);

Widget _app(CourseDetail c, {required bool owner}) => ProviderScope(
  overrides: [coursesApiProvider.overrideWithValue(_FakeApi(c))],
  child: MaterialApp(
    locale: const Locale('ru'),
    localizationsDelegates: AppLocalizations.localizationsDelegates,
    supportedLocales: AppLocalizations.supportedLocales,
    home: CoursePage(groupId: 'g', courseId: 'c', isOwner: owner),
  ),
);

void main() {
  testWidgets(
    'student: progress, modules in order, a locked lesson explains itself',
    (tester) async {
      await tester.pumpWidget(_app(_course(student: true), owner: false));
      await tester.pumpAndSettle();
      expect(find.text('Пройдено 1 из 2'), findsOneWidget);
      expect(find.text('Модуль 1: Kirish'), findsOneWidget);
      expect(find.text('Модуль 2: Xavfsizlik'), findsOneWidget);
      expect(find.text('2:05 · 1 вопрос'), findsOneWidget);
      expect(find.text('Добавить урок'), findsNothing);
      await tester.tap(find.text('Kabina'));
      await tester.pump();
      expect(find.text('Сначала пройдите предыдущие уроки'), findsOneWidget);
    },
  );

  testWidgets('tutor: add buttons, deleting asks first', (tester) async {
    await tester.pumpWidget(_app(_course(student: false), owner: true));
    await tester.pumpAndSettle();
    expect(find.text('Добавить модуль'), findsOneWidget);
    expect(find.text('Добавить урок'), findsNWidgets(2));
    expect(find.text('2 урока'), findsOneWidget);
    expect(find.byTooltip('Вопросы в видео'), findsNWidgets(2));
    await tester.tap(find.byTooltip('Удалить').first);
    await tester.pumpAndSettle();
    expect(find.textContaining('удалится прогресс учеников'), findsOneWidget);
  });
}
