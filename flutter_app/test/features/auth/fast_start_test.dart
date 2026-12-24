import 'dart:async';
import 'dart:io';

import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:hive/hive.dart';
import 'package:mamu_learn/core/storage/secure_storage.dart';
import 'package:mamu_learn/features/auth/data/user_cache.dart';
import 'package:mamu_learn/features/auth/domain/entities/user.dart';
import 'package:mamu_learn/features/auth/domain/repositories/auth_repository.dart';
import 'package:mamu_learn/features/auth/presentation/providers/auth_provider.dart';

const _ali = User(
  id: 'u1',
  phone: '+998901234567',
  name: 'Ali',
  role: 'teacher',
  language: 'ru',
  isActive: true,
);

/// getMe отвечает только когда тест скажет — видно, ждёт ли запуск сервер.
class _Repo extends Fake implements AuthRepository {
  final me = Completer<User>();

  @override
  Future<User> getMe() => me.future;
}

class _Storage extends Fake implements SecureStorage {
  bool cleared = false;

  @override
  Future<bool> hasTokens() async => !cleared;

  @override
  Future<void> clearTokens() async => cleared = true;
}

DioException _unauthorized() {
  final o = RequestOptions(path: '/users/me');
  return DioException(
    requestOptions: o,
    response: Response(requestOptions: o, statusCode: 401),
  );
}

void main() {
  late UserCache cache;

  setUp(() async {
    Hive.init(Directory.systemTemp.createTempSync('mamu').path);
    cache = UserCache(await Hive.openBox<dynamic>('settings'));
  });

  tearDown(Hive.deleteFromDisk);

  test('cached profile: home right away, server checked after', () async {
    await cache.save(_ali);
    final repo = _Repo();
    final n = AuthNotifier(repo, _Storage(), cache);

    await n.checkAuth(); // не ждёт getMe — он ещё не ответил
    expect(n.state.isAuthenticated, isTrue);
    expect(n.state.user?.name, 'Ali');

    repo.me.complete(_ali.copyWithName('Ali V.'));
    await Future<void>.delayed(const Duration(milliseconds: 100));
    expect(n.state.user?.name, 'Ali V.');
  });

  test(
    'server rejects the cached session: logged out, cache cleared',
    () async {
      await cache.save(_ali);
      final repo = _Repo();
      final storage = _Storage();
      final n = AuthNotifier(repo, storage, cache);

      await n.checkAuth();
      repo.me.completeError(_unauthorized());
      // Выход стирает кэш асинхронно — дождаться, пока закончит.
      await Future<void>.delayed(const Duration(milliseconds: 100));

      expect(n.state.isAuthenticated, isFalse);
      expect(storage.cleared, isTrue);
      expect(cache.read(), isNull);
    },
  );

  test('no network after fast start: stays in with the cache', () async {
    await cache.save(_ali);
    final repo = _Repo();
    final n = AuthNotifier(repo, _Storage(), cache);

    await n.checkAuth();
    repo.me.completeError(
      DioException(requestOptions: RequestOptions(path: '/users/me')),
    );
    await Future<void>.delayed(const Duration(milliseconds: 100));
    expect(n.state.isAuthenticated, isTrue);
    expect(cache.read()?.name, 'Ali');
  });
}

extension on User {
  User copyWithName(String name) => User(
    id: id,
    phone: phone,
    name: name,
    role: role,
    language: language,
    isActive: isActive,
  );
}
