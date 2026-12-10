import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/features/auth/presentation/widgets/phone_input.dart';

String fmt(String typed) => UzPhoneFormatter()
    .formatEditUpdate(TextEditingValue.empty, TextEditingValue(text: typed))
    .text;

void main() {
  test('groups digits as 90 123 45 67', () {
    expect(fmt('901234567'), '90 123 45 67');
    expect(fmt('90123'), '90 123');
    expect(fmt('9'), '9');
  });

  test('drops non-digits and extra digits', () {
    expect(fmt('90-123 45 67'), '90 123 45 67');
    expect(fmt('9012345678'), '90 123 45 67');
  });

  test('pasted full number keeps the local part', () {
    expect(fmt('+998 90 123 45 67'), '90 123 45 67');
    expect(fmt('998000000001'), '00 000 00 01');
  });
}
