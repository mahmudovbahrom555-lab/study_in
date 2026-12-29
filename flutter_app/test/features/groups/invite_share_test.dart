import 'dart:io';

import 'package:dio/dio.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:hive_flutter/hive_flutter.dart';
import 'package:mamu_learn/core/localization/l10n.dart';
import 'package:mamu_learn/core/remote_config/remote_config_provider.dart';
import 'package:mamu_learn/core/storage/secure_storage.dart';
import 'package:mamu_learn/features/auth/domain/entities/user.dart';
import 'package:mamu_learn/features/auth/domain/repositories/auth_repository.dart';
import 'package:mamu_learn/features/auth/presentation/providers/auth_provider.dart';
import 'package:mamu_learn/features/groups/domain/entities/group.dart';
import 'package:mamu_learn/features/groups/domain/repositories/groups_repository.dart';
import 'package:mamu_learn/features/groups/presentation/pages/group_detail_page.dart';
import 'package:mamu_learn/features/groups/presentation/providers/groups_provider.dart';

final _group = Group(
  id: 'g1',
  teacherId: 't1',
  name: 'IELTS',
  inviteCode: 'ABC123',
  isArchived: false,
  createdAt: DateTime(2026),
);

class _Groups implements GroupsRepository {
  @override
  List<Group> cachedMyGroups() => [_group];
  @override
  Future<List<Group>> listMyGroups() async => [_group];
  @override
  dynamic noSuchMethod(Invocation i) => Future<Never>.error('not used');
}

class _Auth extends Fake implements AuthRepository {}

class _Storage extends Fake implements SecureStorage {}

class _SignedIn extends AuthNotifier {
  _SignedIn() : super(_Auth(), _Storage()) {
    state = const AuthState(
      isAuthenticated: true,
      user: User(
        id: 't1',
        phone: '+998900000101',
        name: 'Tutor',
        role: 'teacher',
        language: 'ru',
        isActive: true,
      ),
    );
  }
}

void main() {
  late Box<dynamic> box;
  setUpAll(() async {
    Hive.init(Directory.systemTemp.createTempSync('invite_share').path);
    box = await Hive.openBox<dynamic>('settings');
  });

  // Репетитор зовёт учеников туда, где с ними общается (Telegram, WhatsApp,
  // Instagram, WeChat…): системный выбор с готовым текстом и ссылкой.
  testWidgets(
    'invite: «Поделиться ссылкой» opens the system share with the link',
    (tester) async {
      tester.view.physicalSize = const Size(360 * 3, 640 * 3);
    tester.view.devicePixelRatio = 3;
    addTearDown(tester.view.reset);
    final shared = <Object?>[];
      tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
        const MethodChannel('dev.fluttercommunity.plus/share'),
        (call) async {
          shared.add(call.arguments);
          return 'dev.fluttercommunity.plus/share/unavailable';
        },
      );
      await tester.pumpWidget(
        ProviderScope(
          overrides: [
            groupsRepositoryProvider.overrideWithValue(_Groups()),
            authProvider.overrideWith((ref) => _SignedIn()),
            remoteConfigProvider.overrideWith(
              (ref) => RemoteConfigController(Dio(), box),
            ),
          ],
          child: const MaterialApp(
            locale: Locale('ru'),
            localizationsDelegates: AppLocalizations.localizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: GroupDetailPage(groupId: 'g1'),
          ),
        ),
      );
      await tester.pumpAndSettle();
      await tester.tap(find.text('Пригласить учеников'));
      await tester.pumpAndSettle();
      expect(find.text('Отправить в Telegram'), findsNothing);
      await tester.tap(find.text('Поделиться ссылкой'));
      await tester.pumpAndSettle();
      expect(shared, hasLength(1));
      final args = shared.single.toString();
      expect(args, contains('IELTS'));
      expect(args, contains('/join/ABC123'));
    },
  );
}
