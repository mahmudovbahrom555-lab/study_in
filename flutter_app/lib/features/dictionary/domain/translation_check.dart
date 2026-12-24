/// Сверка перевода, который ученик написал сам, с известными переводами слова
/// (общая база или ИИ) — без ИИ, на устройстве (docs/design/DICTIONARY.md).
enum TranslationMatch { exact, typo, differs }

/// Итог сверки: как совпало и с каким известным переводом.
typedef TranslationCheck = ({TranslationMatch match, String? closest});

/// Регистр, лишние пробелы, точки и разные апострофы узбекской латиницы
/// (o‘ / oʻ / o' / o’) не считаются ошибкой.
String normalizeTranslation(String s) => s
    .toLowerCase()
    .replaceAll(RegExp('[‘ʻ’ʼ`´]'), "'")
    .replaceAll(RegExp(r'[.,!?;:«»"()]'), ' ')
    .replaceAll(RegExp(r'\s+'), ' ')
    .trim();

int _distance(String a, String b) {
  var prev = List<int>.generate(b.length + 1, (i) => i);
  for (var i = 1; i <= a.length; i++) {
    final cur = List<int>.filled(b.length + 1, 0)..[0] = i;
    for (var j = 1; j <= b.length; j++) {
      final cost = a[i - 1] == b[j - 1] ? 0 : 1;
      cur[j] = [
        prev[j] + 1,
        cur[j - 1] + 1,
        prev[j - 1] + cost,
      ].reduce((x, y) => x < y ? x : y);
    }
    prev = cur;
  }
  return prev[b.length];
}

/// Опечатка — 1 буква в коротком слове (до 6), 2 — в длинном.
TranslationCheck checkTranslation(String mine, List<String> known) {
  final m = normalizeTranslation(mine);
  String? closest;
  var best = 1 << 30;
  for (final k in known) {
    final n = normalizeTranslation(k);
    if (n == m) return (match: TranslationMatch.exact, closest: k);
    final d = _distance(m, n);
    if (d < best) {
      best = d;
      closest = k;
    }
  }
  final allowed = m.length <= 6 ? 1 : 2;
  if (closest != null && best <= allowed) {
    return (match: TranslationMatch.typo, closest: closest);
  }
  return (match: TranslationMatch.differs, closest: closest);
}
