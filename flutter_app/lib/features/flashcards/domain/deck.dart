import 'package:flutter/foundation.dart';

/// Колода карточек слов. Ученику — сколько повторить, новых и выучено;
/// репетитору — сколько учеников начали и средний процент выученного.
@immutable
class Deck {
  const Deck({
    required this.id,
    required this.title,
    required this.cards,
    this.due = 0,
    this.fresh = 0,
    this.learned = 0,
    this.students = 0,
    this.learnedPct = 0,
  });

  factory Deck.fromJson(Map<String, dynamic> j) {
    final s = j['student'] as Map<String, dynamic>? ?? const {};
    final t = j['teacher'] as Map<String, dynamic>? ?? const {};
    return Deck(
      id: j['id'] as String,
      title: j['title'] as String? ?? '',
      cards: j['cards'] as int? ?? 0,
      due: s['due'] as int? ?? 0,
      fresh: s['new'] as int? ?? 0,
      learned: s['learned'] as int? ?? 0,
      students: t['students'] as int? ?? 0,
      learnedPct: (t['learned_pct'] as num?)?.toDouble() ?? 0,
    );
  }

  final String id;
  final String title;
  final int cards;
  final int due;
  final int fresh;
  final int learned;
  final int students;
  final double learnedPct;

  /// Есть что учить прямо сейчас.
  int get toStudy => due + fresh;
}

@immutable
class FlashCard {
  const FlashCard({required this.id, required this.front, required this.back});

  factory FlashCard.fromJson(Map<String, dynamic> j) => FlashCard(
    id: j['id'] as String,
    front: j['front'] as String? ?? '',
    back: j['back'] as String? ?? '',
  );

  final String id;
  final String front;
  final String back;
}

/// Самооценка после показа ответа: четыре оценки, от «не помню» до «легко».
enum CardGrade { again, hard, good, easy }
