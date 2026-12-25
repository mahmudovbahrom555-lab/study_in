import 'package:dio/dio.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/core/localization/l10n.dart';
import 'package:mamu_learn/core/localization/locale_resolver.dart';
import 'package:mamu_learn/core/network/error_message.dart';

DioException _serverError(String code, String message) {
  final req = RequestOptions(path: '/auth/verify');
  return DioException(
    requestOptions: req,
    type: DioExceptionType.badResponse,
    response: Response(
      requestOptions: req,
      statusCode: 400,
      data: {
        'error': {'code': code, 'message': message},
      },
    ),
  );
}

void main() {
  tearDown(() => currentAppLocale = enLocale);

  // Опечатка в коде из SMS — по-узбекски было «проверьте введённые данные»:
  // сервер пишет по-русски, а своего текста у приложения не было.
  test('a wrong or expired code says what happened, in Uzbek too', () {
    currentAppLocale = const Locale('uz');
    expect(
      userErrorMessage(_serverError('INVALID_CODE', 'Неверный код')),
      'Kod noto‘g‘ri — xabardagi raqamlarni tekshiring',
    );
    expect(
      userErrorMessage(_serverError('CODE_EXPIRED', 'Код истёк или не найден')),
      contains('Kodni qayta yuborish'),
    );
    expect(
      userErrorMessage(_serverError('CODE_INVALID', 'Код неверный или истёк')),
      contains('farzandingizdan'),
    );
  });

  // Тест из одних пропусков/пар нельзя вести вживую — было «проверьте данные».
  test('a live quiz without choice questions says why', () {
    currentAppLocale = const Locale('ru');
    expect(
      userErrorMessage(
        _serverError(
          'LIVE_NO_QUESTIONS',
          'no choice questions for a live quiz',
        ),
      ),
      contains('вариантами ответа'),
    );
  });
}
