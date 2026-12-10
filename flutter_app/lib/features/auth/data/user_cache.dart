import 'dart:convert';

import 'package:hive_flutter/hive_flutter.dart';

import '../../../core/storage/list_cache.dart';
import '../domain/entities/user.dart';
import 'models/user_dto.dart';

/// Последний известный профиль: с ним приложение открывает главный экран
/// сразу, не дожидаясь сервера (он далеко — каждый запрос заметен). Сервер
/// проверяет вход следом; отклонил — профиль стирается и нужен вход.
class UserCache {
  UserCache(this._box);

  final Box<dynamic> _box;
  static const _key = 'me';

  User? read() {
    final raw = _box.get(_key);
    if (raw is! String) return null;
    try {
      final json = jsonDecode(raw) as Map<String, dynamic>;
      return UserDto.fromJson(json).toEntity();
    } catch (_) {
      return null;
    }
  }

  Future<void> save(User u) =>
      _box.put(_key, jsonEncode(UserDto.fromEntity(u).toJson()));

  /// Выход: профиль и все сохранённые списки (группы и т.п.).
  Future<void> clear() async {
    await _box.delete(_key);
    await ListCache.clearAll(_box);
  }
}
