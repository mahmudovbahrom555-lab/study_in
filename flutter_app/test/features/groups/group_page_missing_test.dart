import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/core/localization/l10n.dart';
import 'package:mamu_learn/core/storage/secure_storage.dart';
import 'package:mamu_learn/features/auth/domain/repositories/auth_repository.dart';
import 'package:mamu_learn/features/auth/presentation/providers/auth_provider.dart';
import 'package:mamu_learn/features/groups/domain/entities/group.dart';
import 'package:mamu_learn/features/groups/domain/repositories/groups_repository.dart';
import 'package:mamu_learn/features/groups/presentation/pages/group_detail_page.dart';
import 'package:mamu_learn/features/groups/presentation/providers/groups_provider.dart';

class _Groups implements GroupsRepository {
  int listed = 0;

  @override
  List<Group> cachedMyGroups() => const [];

  @override
  Future<List<Group>> listMyGroups() async {
    listed++;
    return const [];
  }

  @override
  dynamic noSuchMethod(Invocation i) => Future<Never>.error('not used');
}

class _Auth extends Fake implements AuthRepository {}

class _Storage extends Fake implements SecureStorage {}

void main() {
  // Удалили из группы или вступил с другого устройства, а открыл по
  // уведомлению: группы нет в списке — был вечный индикатор загрузки.
  testWidgets('a group not in my list: load it, then «not found»', (
    tester,
  ) async {
    final repo = _Groups();
    await tester.pumpWidget(
      ProviderScope(
        overrides: [
          groupsRepositoryProvider.overrideWithValue(repo),
          authProvider.overrideWith((ref) => AuthNotifier(_Auth(), _Storage())),
        ],
        child: const MaterialApp(
          locale: Locale('ru'),
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: GroupDetailPage(groupId: 'gone'),
        ),
      ),
    );
    await tester.pumpAndSettle();
    expect(repo.listed, 1);
    expect(find.byType(CircularProgressIndicator), findsNothing);
    expect(find.text('Не найдено. Возможно, это уже удалили.'), findsOneWidget);
  });
}
