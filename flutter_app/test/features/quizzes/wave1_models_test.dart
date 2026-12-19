import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/features/quizzes/data/models/quiz_dto.dart';

void main() {
  test('cloze shows numbered gaps, never the answers', () {
    final q = QuestionDto.fromJson(const {
      'id': 'q',
      'quiz_id': 'z',
      'body': 'I {1} home. It {2} late.',
      'kind': 'cloze',
      'blanks': 2,
    }).toDomain();
    expect(q.displayBody, 'I (1) ______ home. It (2) ______ late.');
    expect(q.blanks, 2);
  });

  test('match: shuffled right parts for the student, pairs for the tutor', () {
    final q = QuestionDto.fromJson(const {
      'id': 'q',
      'quiz_id': 'z',
      'body': 'Pairs',
      'kind': 'match',
      'matches': ['kitob', 'olma'],
      'options': [
        {'id': 'o1', 'body': 'apple', 'match': 'olma'},
      ],
    }).toDomain();
    expect(q.matches, ['kitob', 'olma']);
    expect(q.options.single.tutorText, 'apple = olma');
  });

  test('a one-letter typo comes back as «almost», score unchanged', () {
    final r = QuestionResultDto.fromJson(const {
      'question_id': 'q1',
      'question_body': 'The opposite of ugly',
      'points': 1,
      'correct_body': 'beautiful',
      'is_correct': false,
      'kind': 'text',
      'answered': true,
      'earned': 0,
      'almost': true,
    }).toDomain();
    expect(r.isCorrect, isFalse);
    expect(r.almost, isTrue);
    expect(r.earned, 0);
  });
}
