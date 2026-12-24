import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/features/dictionary/domain/translation_check.dart';

void main() {
  const known = ['erishmoq', 'qo‘lga kiritmoq'];

  test('exact, ignoring case, spaces and Uzbek apostrophes', () {
    expect(
      checkTranslation('  Erishmoq ', known).match,
      TranslationMatch.exact,
    );
    expect(
      checkTranslation("qo'lga kiritmoq", known).match,
      TranslationMatch.exact,
    );
    expect(
      checkTranslation('qoʻlga  kiritmoq.', known).match,
      TranslationMatch.exact,
    );
  });

  test('a typo points to the right word', () {
    final c = checkTranslation('erishmok', known);
    expect(c.match, TranslationMatch.typo);
    expect(c.closest, 'erishmoq');
    expect(checkTranslation('olmo', ['olma']).match, TranslationMatch.typo);
  });

  test('another word is not a typo', () {
    expect(checkTranslation('urinmoq', known).match, TranslationMatch.differs);
    expect(checkTranslation('nok', ['olma']).match, TranslationMatch.differs);
    expect(checkTranslation('x', const []).match, TranslationMatch.differs);
  });

  test('Russian: case ignored, one slip is a typo', () {
    expect(
      checkTranslation('Достигать', ['достигать']).match,
      TranslationMatch.exact,
    );
    expect(
      checkTranslation('достегать', ['достигать']).match,
      TranslationMatch.typo,
    );
  });
}
