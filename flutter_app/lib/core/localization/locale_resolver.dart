import 'dart:ui';

/// Язык интерфейса и его название на нём самом — чтобы человек нашёл свой
/// язык, даже если автоопределение выбрало непонятный ему.
class AppLanguage {
  const AppLanguage(this.locale, this.nativeName);

  final Locale locale;
  final String nativeName;
}

const ruLocale = Locale('ru');
const enLocale = Locale('en');
const uzLocale = Locale('uz');

/// Языки приложения. Новый язык: arb/intl_<код>.arb + строка здесь (+ код в
/// domain.SupportedLanguages на сервере, если сервер пишет на нём push).
/// Узбекский (латиница, docs/i18n/uz-glossary.md) в меню — только с флагом
/// lang_uz, пока перевод вычитывают (LanguageSwitcher); выбранный раньше
/// работает всегда.
const appLanguages = [
  AppLanguage(ruLocale, 'Русский'),
  AppLanguage(uzLocale, 'O‘zbekcha'),
  AppLanguage(enLocale, 'English'),
];

final appLocales = [for (final l in appLanguages) l.locale];

/// Языки телефона, при которых по умолчанию включаем русский:
/// страны бывшего СССР, где русский широко понятен.
///
/// Намеренно НЕ включены украинский (uk), грузинский (ka), литовский (lt),
/// латышский (lv), эстонский (et): русский по умолчанию там многие воспримут
/// негативно — для них английский. Пользователь всегда может переключить язык.
const ruByDefaultLanguages = {
  'ru', // русский
  'uz', // узбекский
  'kk', // казахский
  'ky', // киргизский
  'tg', // таджикский
  'tk', // туркменский
  'az', // азербайджанский
  'hy', // армянский
  'be', // белорусский
};

/// Выбирает язык интерфейса.
///
/// 1. Язык, который пользователь уже выбрал в приложении ([savedLanguageCode]).
/// 2. Основной язык телефона — английский → английский (человек выбрал его сам,
///    даже если живёт в Узбекистане).
/// 3. Язык телефона из [ruByDefaultLanguages] → русский.
/// 4. Всё остальное (филиппинский и остальной мир) → английский.
Locale resolveAppLocale({
  String? savedLanguageCode,
  required List<Locale> deviceLocales,
}) {
  for (final l in appLocales) {
    if (l.languageCode == savedLanguageCode) return l;
  }

  // Решает основной язык телефона — тот, что пользователь поставил первым.
  final primary = deviceLocales.isEmpty
      ? null
      : deviceLocales.first.languageCode;
  if (primary == 'en') return enLocale;
  if (ruByDefaultLanguages.contains(primary)) return ruLocale;
  return enLocale;
}
