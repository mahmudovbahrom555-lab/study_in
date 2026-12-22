import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/core/localization/l10n.dart';
import 'package:mamu_learn/features/courses/domain/course.dart';
import 'package:mamu_learn/features/courses/presentation/materials_section.dart';

const _pdf = LessonMaterial(
  id: 'f1',
  name: 'qollanma.pdf',
  mimeType: 'application/pdf',
  sizeBytes: 3400000,
  url: 'https://x/qollanma.pdf',
);

Widget _app(List<LessonMaterial> files, {required bool owner}) => ProviderScope(
  child: MaterialApp(
    locale: const Locale('ru'),
    localizationsDelegates: AppLocalizations.localizationsDelegates,
    supportedLocales: AppLocalizations.supportedLocales,
    home: Scaffold(
      body: MaterialsSection(
        groupId: 'g',
        courseId: 'c',
        lessonId: 'l',
        files: files,
        isOwner: owner,
        onChanged: (_) {},
      ),
    ),
  ),
);

void main() {
  test('files parse; sizes read like people write them', () async {
    final l = CourseLesson.fromJson(const {
      'id': 'l',
      'title': 'L',
      'youtube_id': 'x',
      'files': [
        {'id': 'f', 'name': 'a.pptx', 'mime_type': 'x', 'size_bytes': 1536},
      ],
    });
    expect(l.files.single.name, 'a.pptx');
    expect(l.files.single.url, isNull, reason: 'a locked lesson has no link');
    final ru = await AppLocalizations.delegate.load(const Locale('ru'));
    expect(formatSize(ru, 1536), '2 КБ');
    expect(formatSize(ru, 3400000), '3,2 МБ');
  });

  testWidgets('student: the file, no tutor buttons; nothing when empty', (
    tester,
  ) async {
    await tester.pumpWidget(_app(const [_pdf], owner: false));
    expect(find.text('Материалы'), findsOneWidget);
    expect(find.text('qollanma.pdf'), findsOneWidget);
    expect(find.text('3,2 МБ'), findsOneWidget);
    expect(find.text('Прикрепить файл'), findsNothing);
    await tester.pumpWidget(_app(const [], owner: false));
    expect(find.text('Материалы'), findsNothing);
  });

  testWidgets('tutor: attach button; removing asks first', (tester) async {
    await tester.pumpWidget(_app(const [_pdf], owner: true));
    expect(find.text('Прикрепить файл'), findsOneWidget);
    await tester.tap(find.byTooltip('Удалить'));
    await tester.pumpAndSettle();
    expect(find.textContaining('qollanma.pdf'), findsNWidgets(2));
    expect(find.textContaining('удалится прогресс'), findsOneWidget);
  });
}
