/// «Мой словарь» (docs/design/DICTIONARY.md).
class DictWord {
  const DictWord({
    required this.id,
    required this.word,
    required this.translation,
    required this.percent,
    required this.learned,
  });

  factory DictWord.fromJson(Map<String, dynamic> j) => DictWord(
    id: j['id'] as String,
    word: j['word'] as String,
    translation: j['translation'] as String,
    percent: j['percent'] as int? ?? 0,
    learned: j['learned'] as bool? ?? false,
  );

  final String id;
  final String word;
  final String translation;

  /// 0, 33, 67, 100 — правильные ответы в разные дни подряд.
  final int percent;
  final bool learned;
}

/// Подсказка ИИ при добавлении слова.
class WordLookup {
  const WordLookup({required this.translations, required this.decoys});

  factory WordLookup.fromJson(Map<String, dynamic> j) => WordLookup(
    translations: [for (final t in j['translations'] as List) t as String],
    decoys: [for (final d in j['decoys'] as List) d as String],
  );

  final List<String> translations;
  final List<String> decoys;
}

/// Проверка парами: слова слева, переводы (с лишними) справа.
class PairsRound {
  const PairsRound({required this.words, required this.choices});

  factory PairsRound.fromJson(Map<String, dynamic> j) => PairsRound(
    words: [
      for (final w in j['words'] as List)
        (
          id: (w as Map<String, dynamic>)['id'] as String,
          word: w['word'] as String,
          translation: w['translation'] as String,
        ),
    ],
    choices: [for (final c in j['choices'] as List) c as String],
  );

  final List<({String id, String word, String translation})> words;
  final List<String> choices;
}

/// Строка отчёта репетитору.
class StudentDictionary {
  const StudentDictionary({
    required this.studentId,
    required this.name,
    required this.words,
    required this.added7d,
    required this.learned,
    required this.answered7d,
    required this.percent,
  });

  factory StudentDictionary.fromJson(Map<String, dynamic> j) =>
      StudentDictionary(
        studentId: j['student_id'] as String,
        name: j['name'] as String,
        words: j['words'] as int? ?? 0,
        added7d: j['added_7d'] as int? ?? 0,
        learned: j['learned'] as int? ?? 0,
        answered7d: j['answered_7d'] as int? ?? 0,
        percent: j['percent'] as int? ?? 0,
      );

  final String studentId;
  final String name;
  final int words;
  final int added7d;
  final int learned;
  final int answered7d;
  final int percent;
}

/// Неделя группы: сколько слов добавлено и выучено.
typedef DictionaryWeek = ({DateTime week, int added, int learned});

class DictionaryReport {
  const DictionaryReport({required this.students, required this.weeks});

  factory DictionaryReport.fromJson(Map<String, dynamic> j) => DictionaryReport(
    students: [
      for (final s in j['students'] as List)
        StudentDictionary.fromJson(s as Map<String, dynamic>),
    ],
    weeks: [
      for (final w in j['weeks'] as List)
        (
          week: DateTime.parse((w as Map<String, dynamic>)['week'] as String),
          added: w['added'] as int? ?? 0,
          learned: w['learned'] as int? ?? 0,
        ),
    ],
  );

  final List<StudentDictionary> students;
  final List<DictionaryWeek> weeks;
}
