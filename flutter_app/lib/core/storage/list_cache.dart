import 'dart:convert';

import 'package:hive_flutter/hive_flutter.dart';

/// Последний ответ-список сервера под ключом `cache:<name>`: экран
/// показывает его сразу, пока идёт запрос. Все такие ключи стираются при
/// выходе из аккаунта ([clearAll]).
class ListCache {
  ListCache(this._box, String name) : _key = '$prefix$name';

  static const prefix = 'cache:';

  final Box<dynamic> _box;
  final String _key;

  List<dynamic>? read() {
    final raw = _box.get(_key);
    if (raw is! String) return null;
    try {
      return jsonDecode(raw) as List<dynamic>;
    } catch (_) {
      return null;
    }
  }

  Future<void> save(List<dynamic> list) => _box.put(_key, jsonEncode(list));

  static Future<void> clearAll(Box<dynamic> box) => box.deleteAll(
    box.keys.where((k) => k is String && k.startsWith(prefix)).toList(),
  );
}
