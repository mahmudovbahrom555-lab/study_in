import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/core/localization/l10n.dart';
import 'package:mamu_learn/features/courses/data/courses_api.dart';
import 'package:mamu_learn/features/courses/domain/course.dart';
import 'package:mamu_learn/features/courses/presentation/courses_providers.dart';
import 'package:mamu_learn/features/courses/presentation/final_section.dart';
import 'package:mamu_learn/features/courses/presentation/pages/course_page.dart';
import 'package:mamu_learn/features/courses/presentation/question_sheet.dart';

/// Экраны, где раньше нужна была инструкция (правило «без инструкций»).
class _FakeApi implements CoursesApi {
  _FakeApi(this.course);
  final CourseDetail course;
  String? saved;

  @override
  Future<CourseDetail> get(String g, String c) async => course;
  @override
  Future<String> checkpointsText(String g, String c, String l) async =>
      '00:05 Old?\na) *x\nb) y\n';
  @override
  Future<List<ParsedCheckpoint>> setCheckpoints(
    String g,
    String c,
    String l,
    String text, {
    required bool dryRun,
  }) async {
    saved = text;
    return const [];
  }

  @override
  dynamic noSuchMethod(Invocation i) => super.noSuchMethod(i);
}

CourseDetail _draft(int lessons) => CourseDetail(
  id: 'c',
  title: 'C',
  description: '',
  published: false,
  done: 0,
  total: lessons,
  modules: [
    CourseModule(
      id: 'm',
      title: 'M',
      completed: false,
      lessons: [
        for (var i = 0; i < lessons; i++)
          CourseLesson(id: 'l$i', title: 'L$i', youtubeId: 'x'),
      ],
    ),
  ],
);

Widget _app(Widget home, _FakeApi api) => ProviderScope(
  overrides: [coursesApiProvider.overrideWithValue(api)],
  child: MaterialApp(
    locale: const Locale('ru'),
    localizationsDelegates: AppLocalizations.localizationsDelegates,
    supportedLocales: AppLocalizations.supportedLocales,
    home: Scaffold(body: home),
  ),
);

void main() {
  testWidgets('a draft shows Publish right away; empty — says why not', (
    tester,
  ) async {
    await tester.pumpWidget(
      _app(
        const CoursePage(groupId: 'g', courseId: 'c', isOwner: true),
        _FakeApi(_draft(1)),
      ),
    );
    await tester.pumpAndSettle();
    final publish = find.widgetWithText(
      FilledButton,
      'Опубликовать для учеников',
    );
    expect(tester.widget<FilledButton>(publish).onPressed, isNotNull);

    await tester.pumpWidget(
      _app(
        const CoursePage(groupId: 'g', courseId: 'c', isOwner: true),
        _FakeApi(_draft(0)),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.textContaining('Добавьте хотя бы один урок'), findsOneWidget);
  });

  testWidgets('a question at the minute — no format to know', (tester) async {
    final api = _FakeApi(_draft(1));
    await tester.pumpWidget(
      _app(
        const QuestionSheet(
          groupId: 'g',
          courseId: 'c',
          lessonId: 'l',
          atSec: 135,
        ),
        api,
      ),
    );
    expect(find.text('Вопрос на 2:15'), findsOneWidget);
    final save = find.widgetWithText(FilledButton, 'Сохранить');
    expect(tester.widget<FilledButton>(save).onPressed, isNull);
    await tester.enterText(find.byType(TextField).at(0), 'Qaysi hayvon?');
    await tester.enterText(find.byType(TextField).at(1), 'Sher');
    await tester.enterText(find.byType(TextField).at(2), 'Fil');
    await tester.tap(find.byType(Radio<int>).at(1));
    await tester.pump();
    await tester.tap(save);
    await tester.pumpAndSettle();
    expect(
      api.saved,
      '00:05 Old?\na) *x\nb) y\n\n2:15 Qaysi hayvon?\na) Sher\nb) *Fil',
      reason: 'appended to the lesson questions, the picked option marked',
    );
  });

  testWidgets('an unpublished final test warns the tutor', (tester) async {
    await tester.pumpWidget(
      _app(
        FinalSection(
          groupId: 'g',
          course: const CourseDetail(
            id: 'c',
            title: 'C',
            description: '',
            published: true,
            done: 0,
            total: 1,
            modules: [],
            finalTest: FinalTest(
              quizId: 'q',
              title: 'Yakuniy',
              passPercent: 70,
              published: false,
            ),
          ),
          isOwner: true,
          onChanged: () {},
        ),
        _FakeApi(_draft(1)),
      ),
    );
    expect(find.textContaining('ученики его не увидят'), findsOneWidget);
  });
}
