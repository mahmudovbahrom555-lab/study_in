import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/features/groups/presentation/widgets/member_tile.dart';

void main() {
  test('Узбекский номер — группами, остальные как есть', () {
    expect(formatPhone('+998901234567'), '+998 90 123 45 67');
    expect(formatPhone('+12025550123'), '+12025550123');
  });
}
