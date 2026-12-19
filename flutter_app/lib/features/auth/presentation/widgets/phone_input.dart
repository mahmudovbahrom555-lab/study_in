import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import '../../../../core/localization/l10n.dart';

class PhoneInput extends StatelessWidget {
  const PhoneInput({
    super.key,
    required this.controller,
    required this.onChanged,
    this.onSubmitted,
  });

  final TextEditingController controller;
  final ValueChanged<String> onChanged;
  final ValueChanged<String>? onSubmitted;

  /// Цифр в номере без кода страны.
  static const digits = 9;

  int get _left =>
      digits - controller.text.replaceAll(RegExp(r'\D'), '').length;

  @override
  Widget build(BuildContext context) {
    return Semantics(
      container: true,
      identifier: 'auth.phone',
      child: TextFormField(
        controller: controller,
        keyboardType: TextInputType.phone,
        inputFormatters: [UzPhoneFormatter()],
        decoration: InputDecoration(
          prefixText: '+998 ',
          labelText: context.l10n.phoneNumber,
          hintText: '90 123 45 67',
          border: const OutlineInputBorder(),
          counterText: '',
          // Неполный номер: кнопка «Получить код» серая — говорим почему.
          helperText: _left > 0 && _left < digits
              ? context.l10n.phoneDigitsLeft(_left)
              : null,
        ),
        onChanged: (v) => onChanged('+998${v.replaceAll(' ', '')}'),
        onFieldSubmitted: onSubmitted,
      ),
    );
  }
}

/// Номер без кода страны группами «90 123 45 67»: так его легче проверить
/// глазами. Не больше 9 цифр, всё, кроме цифр, отбрасывается.
class UzPhoneFormatter extends TextInputFormatter {
  @override
  TextEditingValue formatEditUpdate(
    TextEditingValue oldValue,
    TextEditingValue newValue,
  ) {
    var digits = newValue.text.replaceAll(RegExp(r'\D'), '');
    // Вставили номер целиком, с кодом страны: +998 90 123 45 67.
    if (digits.length > 9 && digits.startsWith('998')) {
      digits = digits.substring(3);
    }
    if (digits.length > 9) digits = digits.substring(0, 9);
    final out = StringBuffer();
    for (var i = 0; i < digits.length; i++) {
      if (i == 2 || i == 5 || i == 7) out.write(' ');
      out.write(digits[i]);
    }
    final text = out.toString();
    return TextEditingValue(
      text: text,
      selection: TextSelection.collapsed(offset: text.length),
    );
  }
}
