import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/core/localization/l10n.dart';
import 'package:mamu_learn/features/courses/data/courses_api.dart';
import 'package:mamu_learn/features/courses/domain/course.dart';
import 'package:mamu_learn/features/courses/presentation/courses_providers.dart';
import 'package:mamu_learn/features/courses/presentation/pages/course_progress_page.dart';

class _FakeApi implements CoursesApi {
  @override
  Future<List<StudentProgress>> studentsProgress(String g, String c) async => [
    StudentProgress.fromJson(const {
      'name': 'Ali Valiyev',
      'done': 2,
      'total': 2,
      'final_percent': 90,
      'final_passed': true,
      'completed': true,
      'certificate': 'MAMU-7K3Q-9XWD',
      'last_activity': '2026-12-23T10:00:00Z',
    }),
    StudentProgress.fromJson(const {
      'name': 'Bek Karimov',
      'done': 0,
      'total': 2,
      'current': 'Kirish',
    }),
  ];

  @override
  dynamic noSuchMethod(Invocation i) => super.noSuchMethod(i);
}

void main() {
  testWidgets('the centre sees who finished and who has not started', (
    tester,
  ) async {
    await tester.pumpWidget(
      ProviderScope(
        overrides: [coursesApiProvider.overrideWithValue(_FakeApi())],
        child: const MaterialApp(
          locale: Locale('ru'),
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: CourseProgressPage(
            groupId: 'g',
            courseId: 'c',
            title: 'Ekskavator',
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('Прогресс учеников'), findsOneWidget);
    expect(find.text('Пройдено 2 из 2'), findsOneWidget);
    expect(find.text('Итоговый тест: 90%'), findsOneWidget);
    expect(find.text('Сертификат № MAMU-7K3Q-9XWD'), findsOneWidget);
    expect(find.textContaining('Последнее занятие:'), findsOneWidget);
    expect(find.text('Пройдено 0 из 2'), findsOneWidget);
    expect(find.text('Сейчас: Kirish'), findsOneWidget);
    expect(find.text('Курс ещё не начат'), findsOneWidget);
  });
}
