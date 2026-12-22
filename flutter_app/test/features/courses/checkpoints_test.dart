import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/core/localization/l10n.dart';
import 'package:mamu_learn/features/courses/data/courses_api.dart';
import 'package:mamu_learn/features/courses/domain/course.dart';
import 'package:mamu_learn/features/courses/presentation/courses_providers.dart';
import 'package:mamu_learn/features/courses/presentation/pages/checkpoints_page.dart';

/// Сервер-заглушка: без «*» — «нужен один верный»; сохраняет последний текст.
class _FakeApi implements CoursesApi {
  String? saved;

  @override
  Future<String> checkpointsText(String g, String c, String l) async => '';

  @override
  Future<List<ParsedCheckpoint>> setCheckpoints(
    String g,
    String c,
    String l,
    String text, {
    required bool dryRun,
  }) async {
    if (!dryRun) saved = text;
    return [
      ParsedCheckpoint(
        atSec: 135,
        body: 'Тормоз?',
        options: [
          (body: 'Слева', correct: false),
          (body: 'Справа', correct: text.contains('*')),
        ],
        problems: text.contains('*') ? const [] : const ['not_one'],
      ),
    ];
  }

  @override
  dynamic noSuchMethod(Invocation i) => super.noSuchMethod(i);
}

void main() {
  test('the gate is the first question without a right answer', () {
    final l = CourseLesson.fromJson(const {
      'id': 'l',
      'title': 'L',
      'youtube_id': 'x',
      'checkpoints': [
        {'id': 'a', 'at_sec': 10, 'body': 'A', 'options': [], 'passed': true},
        {
          'id': 'b',
          'at_sec': 40,
          'body': 'B',
          'options': [
            {'id': 'o1', 'body': 'x'},
          ],
        },
      ],
    });
    expect(l.gate?.id, 'b');
    expect(l.gate?.options.single.body, 'x');
    expect(
      const CourseLesson(id: 'l', title: 'L', youtubeId: 'x').gate,
      isNull,
    );
  });

  testWidgets('a problem blocks saving; fixed text is saved', (tester) async {
    final api = _FakeApi();
    await tester.pumpWidget(
      ProviderScope(
        overrides: [coursesApiProvider.overrideWithValue(api)],
        child: const MaterialApp(
          locale: Locale('ru'),
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: CheckpointsPage(
            groupId: 'g',
            courseId: 'c',
            lesson: CourseLesson(id: 'l', title: 'Kabina', youtubeId: 'x'),
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();
    await tester.enterText(
      find.byType(TextField),
      '02:15 Тормоз?\na) Слева\nb) Справа',
    );
    await tester.tap(find.text('Проверить'));
    await tester.pumpAndSettle();
    expect(find.textContaining('Нужен ровно один верный'), findsOneWidget);
    expect(find.text('Сохранить'), findsNothing);
    expect(find.text('2:15  Тормоз?'), findsOneWidget);

    const fixed = '02:15 Тормоз?\na) Слева\nb) *Справа';
    await tester.enterText(find.byType(TextField), fixed);
    await tester.pump();
    expect(
      find.textContaining('Нужен ровно один верный'),
      findsNothing,
      reason: 'old preview is dropped',
    );
    await tester.tap(find.text('Проверить'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Сохранить'));
    await tester.pumpAndSettle();
    expect(api.saved, fixed);
  });
}
