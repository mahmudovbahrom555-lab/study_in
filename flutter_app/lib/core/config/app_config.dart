/// Конфигурация приложения. Значения задаются через --dart-define.
///
/// Запуск:
///   Android эмулятор: flutter run --dart-define=API_URL=http://10.0.2.2:8080/api/v1
///   iOS симулятор:    flutter run --dart-define=API_URL=http://localhost:8080/api/v1
///   Реальное устройство: flutter run --dart-define=API_URL=http://<IP>:8080/api/v1
class AppConfig {
  /// Базовый URL API. По умолчанию — Android-эмулятор (10.0.2.2 = хост-машина).
  /// Для iOS симулятора передайте --dart-define=API_URL=http://localhost:8080/api/v1
  static const String apiUrl = String.fromEnvironment(
    'API_URL',
    defaultValue: 'http://10.0.2.2:8080/api/v1',
  );

  /// Окружение: development, staging, production.
  static const String env = String.fromEnvironment(
    'ENV',
    defaultValue: 'development',
  );

  /// Включён ли подробный логгинг.
  static bool get isDev => env == 'development';

  /// OAuth-клиент Google типа «Web application» (тот же, что GOOGLE_CLIENT_ID
  /// на сервере). Пусто — кнопка «Войти через Google» скрыта.
  static const String googleClientId = String.fromEnvironment(
    'GOOGLE_CLIENT_ID',
  );

  /// Куда слать краши (Sentry). Пусто — сбор выключен.
  static const String sentryDsn = String.fromEnvironment('SENTRY_DSN');

  /// Политика конфиденциальности (docs/legal/privacy-policy.ru.md). Страница
  /// публикуется на домене; до этого ссылка не откроется.
  static const String privacyUrl = String.fromEnvironment(
    'PRIVACY_URL',
    defaultValue: 'https://mamu.education/privacy',
  );

  /// Адрес веб-версии: из него собираются ссылки-приглашения в группы.
  static const String webUrl = String.fromEnvironment(
    'WEB_URL',
    defaultValue: 'https://mamu.education',
  );

  /// Ссылка, которую репетитор отправляет ученикам в мессенджере.
  /// Без «#»: такую ссылку перехватывает установленное приложение (App Links),
  /// а в браузере Caddy переадресует её в веб-версию (/#/join/…).
  static String joinLink(String inviteCode) => '$webUrl/join/$inviteCode';

  /// Ссылка, которую ученик отправляет родителю: вход и сразу привязка.
  static String parentInviteLink(String code) => '$webUrl/parent/$code';

  /// Правила пользования (deploy/site/terms.html).
  static const String termsUrl = String.fromEnvironment(
    'TERMS_URL',
    defaultValue: 'https://mamu.education/terms',
  );

  /// Версия политики, с которой человек соглашается на экране входа.
  /// Меняется вместе с текстом политики — сервер хранит её в журнале согласий.
  static const String privacyVersion = '2026-12-01';
}
