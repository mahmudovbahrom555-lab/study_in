import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/core/localization/l10n.dart';
import 'package:mamu_learn/features/assignments/domain/entities/assignment.dart';
import 'package:mamu_learn/features/assignments/domain/repositories/assignments_repository.dart';
import 'package:mamu_learn/features/assignments/presentation/pages/assignment_page.dart';
import 'package:mamu_learn/features/assignments/presentation/providers/assignments_provider.dart';

final _old = Assignment(
  id: 'a1',
  groupId: 'g1',
  teacherId: 't1',
  title: 'Old homework',
  createdAt: DateTime(2026, 12, 20),
);

class _Repo extends Fake implements AssignmentsRepository {
  int calls = 0;

  @override
  Future<List<Assignment>> listAssignments(String groupId) async {
    calls++;
    return [_old];
  }
}

void main() {
  // Список заданий загрузил главный экран; потом задание удалили (или дали
  // новое) — по уведомлению был вечный индикатор загрузки.
  testWidgets(
    'an assignment not in the loaded list: reload, then «not found»',
    (tester) async {
      final repo = _Repo();
      final container = ProviderContainer(
        overrides: [assignmentsRepositoryProvider.overrideWithValue(repo)],
      );
      addTearDown(container.dispose);
      await container.read(assignmentsProvider('g1').notifier).load();

      await tester.pumpWidget(
        UncontrolledProviderScope(
          container: container,
          child: const MaterialApp(
            locale: Locale('ru'),
            localizationsDelegates: AppLocalizations.localizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: AssignmentPage(groupId: 'g1', assignmentId: 'gone'),
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(repo.calls, 2);
      expect(find.byType(CircularProgressIndicator), findsNothing);
      expect(
        find.text('Не найдено. Возможно, это уже удалили.'),
        findsOneWidget,
      );
    },
  );
}
