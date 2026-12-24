import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/core/localization/l10n.dart';
import 'package:mamu_learn/features/groups/domain/entities/group.dart';
import 'package:mamu_learn/features/groups/domain/repositories/groups_repository.dart';
import 'package:mamu_learn/features/groups/presentation/providers/groups_provider.dart';
import 'package:mamu_learn/features/groups/presentation/widgets/schedule_card.dart';

class _FakeRepo implements GroupsRepository {
  final sent = <String>[];

  @override
  Future<({Group group, int sent})> startOnlineLesson(
    String groupId,
    String url,
  ) async {
    sent.add(url);
    final group = Group(
      id: groupId,
      teacherId: 't1',
      name: 'IELTS',
      inviteCode: 'ABC123',
      isArchived: false,
      createdAt: DateTime(2026),
      onlineUrl: url,
    );
    return (group: group, sent: 3);
  }

  @override
  dynamic noSuchMethod(Invocation i) => super.noSuchMethod(i);
}

void main() {
  testWidgets('a fresh link from the clipboard is ready to send', (
    tester,
  ) async {
    const zoom = 'https://us05web.zoom.us/j/8812345?pwd=abc';
    tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
      SystemChannels.platform,
      (call) async => call.method == 'Clipboard.getData'
          ? <String, dynamic>{'text': zoom}
          : null,
    );
    final repo = _FakeRepo();
    final group = Group(
      id: 'g1',
      teacherId: 't1',
      name: 'IELTS',
      inviteCode: 'ABC123',
      isArchived: false,
      createdAt: DateTime(2026),
      onlineUrl: 'https://us05web.zoom.us/j/111',
    );
    await tester.pumpWidget(
      ProviderScope(
        overrides: [groupsRepositoryProvider.overrideWithValue(repo)],
        child: MaterialApp(
          locale: const Locale('ru'),
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: Scaffold(
            body: Builder(
              builder: (context) => TextButton(
                onPressed: () => showDialog<void>(
                  context: context,
                  builder: (_) => StartOnlineDialog(group: group),
                ),
                child: const Text('open'),
              ),
            ),
          ),
        ),
      ),
    );
    await tester.tap(find.text('open'));
    await tester.pumpAndSettle();
    expect(find.text(zoom), findsOneWidget);
    await tester.tap(find.text('Отправить ученикам'));
    await tester.pumpAndSettle();
    expect(repo.sent, [zoom]);
    expect(find.byType(StartOnlineDialog), findsNothing);
    expect(find.text('Ссылка отправлена 3 ученикам'), findsOneWidget);
  });

  test('Russian endings: 1 and 21 ученику, 2 and 5 ученикам', () async {
    final ru = await AppLocalizations.delegate.load(const Locale('ru'));
    expect(ru.onlineLessonSent(1), 'Ссылка отправлена 1 ученику');
    expect(ru.onlineLessonSent(21), 'Ссылка отправлена 21 ученику');
    expect(ru.onlineLessonSent(2), 'Ссылка отправлена 2 ученикам');
    expect(ru.onlineLessonSent(5), 'Ссылка отправлена 5 ученикам');
  });
}
