import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/core/localization/l10n.dart';
import 'package:mamu_learn/features/courses/data/courses_api.dart';
import 'package:mamu_learn/features/courses/domain/course.dart';
import 'package:mamu_learn/features/courses/presentation/final_section.dart';

CourseDetail _course({
  FinalTest? finalTest,
  bool completed = false,
  String? certificate,
}) => CourseDetail(
  id: 'c',
  title: 'Ekskavator',
  description: '',
  published: true,
  done: 1,
  total: 1,
  modules: const [],
  finalTest: finalTest,
  completed: completed,
  certificate: certificate,
);

Widget _app(CourseDetail c, {bool owner = false}) => ProviderScope(
  child: MaterialApp(
    locale: const Locale('ru'),
    localizationsDelegates: AppLocalizations.localizationsDelegates,
    supportedLocales: AppLocalizations.supportedLocales,
    home: Scaffold(
      body: FinalSection(
        groupId: 'g',
        course: c,
        isOwner: owner,
        onChanged: () {},
      ),
    ),
  ),
);

void main() {
  test('the server reply: final test, completion, certificate', () {
    final c = CourseDetail.fromJson(const {
      'id': 'c',
      'title': 'C',
      'modules': [],
      'final': {
        'quiz_id': 'q',
        'title': 'Yakuniy test',
        'pass_percent': 80,
        'best_percent': 90,
        'passed': true,
      },
      'completed': true,
      'certificate': {
        'number': 'MAMU-7K3Q-9XWD',
        'issued_at': '2026-12-23T00:00:00Z',
      },
    });
    expect(c.finalTest!.bestPercent, 90);
    expect(c.finalTest!.locked, isFalse);
    expect(c.completed, isTrue);
    expect(c.certificate, 'MAMU-7K3Q-9XWD');
    expect(
      certificatePdfUrl('MAMU-7K3Q-9XWD'),
      endsWith('/certificates/MAMU-7K3Q-9XWD/pdf'),
    );
  });

  testWidgets('a locked final test explains itself', (tester) async {
    await tester.pumpWidget(
      _app(
        _course(
          finalTest: const FinalTest(
            quizId: 'q',
            title: 'Yakuniy',
            passPercent: 70,
            locked: true,
          ),
        ),
      ),
    );
    expect(find.text('Итоговый тест: Yakuniy'), findsOneWidget);
    expect(find.text('Проходной балл 70%'), findsOneWidget);
    expect(find.text('Курс пройден!'), findsNothing);
    await tester.tap(find.text('Итоговый тест: Yakuniy'));
    await tester.pump();
    expect(
      find.text('Итоговый тест откроется после всех уроков'),
      findsOneWidget,
    );
  });

  testWidgets('completed: get the certificate, then open it by number', (
    tester,
  ) async {
    const passed = FinalTest(
      quizId: 'q',
      title: 'Y',
      passPercent: 70,
      bestPercent: 85,
      passed: true,
    );
    await tester.pumpWidget(_app(_course(finalTest: passed, completed: true)));
    expect(
      find.text('Проходной балл 70% · лучший результат 85%'),
      findsOneWidget,
    );
    expect(find.text('Курс пройден!'), findsOneWidget);
    expect(find.text('Получить сертификат'), findsOneWidget);
    await tester.pumpWidget(
      _app(
        _course(
          finalTest: passed,
          completed: true,
          certificate: 'MAMU-7K3Q-9XWD',
        ),
      ),
    );
    expect(find.text('Сертификат № MAMU-7K3Q-9XWD'), findsOneWidget);
    expect(find.text('Открыть сертификат'), findsOneWidget);
  });

  testWidgets('tutor: no final test yet, a button to pick one', (tester) async {
    await tester.pumpWidget(_app(_course(), owner: true));
    expect(find.text('Итоговый тест не выбран'), findsOneWidget);
    expect(find.byTooltip('Итоговый тест'), findsOneWidget);
    expect(find.text('Получить сертификат'), findsNothing);
  });
}
