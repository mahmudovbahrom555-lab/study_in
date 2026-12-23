import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/core/localization/l10n.dart';
import 'package:mamu_learn/features/parents/domain/repositories/parents_repository.dart';
import 'package:mamu_learn/features/parents/presentation/parent_code_card.dart';
import 'package:mamu_learn/features/parents/presentation/providers/parents_provider.dart';

class _FakeRepo implements ParentsRepository {
  var calls = 0;

  @override
  Future<({String code, DateTime expiresAt})> createLinkCode({
    bool invite = false,
  }) async {
    calls++;
    return (code: 'K7M2Q9', expiresAt: DateTime(2026, 12, 25, 10));
  }

  @override
  dynamic noSuchMethod(Invocation i) => super.noSuchMethod(i);
}

Future<_FakeRepo> _pump(WidgetTester tester, {required bool auto}) async {
  final repo = _FakeRepo();
  await tester.pumpWidget(
    ProviderScope(
      overrides: [parentsRepositoryProvider.overrideWithValue(repo)],
      child: MaterialApp(
        locale: const Locale('ru'),
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        home: Scaffold(body: ParentCodeCard(autoGenerate: auto)),
      ),
    ),
  );
  await tester.pumpAndSettle();
  return repo;
}

void main() {
  testWidgets('на экране заявки код для родителя виден сразу', (tester) async {
    final repo = await _pump(tester, auto: true);
    expect(repo.calls, 1);
    expect(find.text('K7M2Q9'), findsOneWidget);
  });

  testWidgets('в аккаунте код — по нажатию, как раньше', (tester) async {
    final repo = await _pump(tester, auto: false);
    expect(repo.calls, 0);
    expect(find.text('K7M2Q9'), findsNothing);
  });
}
