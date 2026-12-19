import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';

/// Каждый язык приложения переведён полностью: те же ключи, что в шаблоне
/// (intl_en.arb), и те же подстановки {name}. Иначе новая строка молча
/// покажется на английском посреди узбекского или русского экрана.
void main() {
  const dir = 'lib/core/localization/arb';
  Map<String, dynamic> read(String f) =>
      jsonDecode(File('$dir/$f').readAsStringSync()) as Map<String, dynamic>;
  final template = read('intl_en.arb');
  final keys = template.keys.where((k) => !k.startsWith('@')).toSet();
  final placeholder = RegExp(r'\{(\w+)\}');
  Set<String> names(String s) => {
    for (final m in placeholder.allMatches(s)) m.group(1)!,
  };

  for (final file in ['intl_ru.arb', 'intl_uz.arb']) {
    test('$file has every string, with the same placeholders', () {
      final arb = read(file);
      final own = arb.keys.where((k) => !k.startsWith('@')).toSet();
      expect(keys.difference(own), isEmpty, reason: 'missing in $file');
      expect(own.difference(keys), isEmpty, reason: 'not in intl_en.arb');
      for (final k in keys) {
        // Формы множественного числа у языков разные — сверяем только
        // подстановки вне них.
        final en = template[k] as String;
        if (en.contains('plural,')) continue;
        expect(names(arb[k] as String), names(en), reason: '$file: $k');
      }
    });
  }
}
