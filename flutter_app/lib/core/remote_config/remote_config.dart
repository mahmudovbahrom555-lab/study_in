/// Ключи фич, которые сервер включает без релиза в стор (APP_FEATURES).
///
/// Новая фича: ключ здесь + проверка `isEnabled` там, где она появляется
/// в интерфейсе. Пока ключа нет в APP_FEATURES — фича скрыта.
abstract final class Feature {
  /// Тесты — скрыты в MVP до создания теста ИИ (DECISIONS.md, 2026-10-15).
  static const quizzes = 'quizzes';

  /// Отчёты замороженного ИИ: «Риски» у репетитора, «ROI» у родителя —
  /// скрыты до этапа ИИ (release-strategy, DECISIONS.md 2026-10-19).
  static const reports = 'reports';

  /// Тест от ИИ по теме или тексту — у репетитора в окне вставки теста.
  /// Сервер дополнительно проверяет ключ ИИ, роль и месячный лимит.
  static const aiQuizzes = 'ai_quizzes';

  /// Виды вопросов «несколько верных» и «впишите ответ» — включаем, когда
  /// версия приложения, которая их показывает, есть в сторе.
  static const quizKinds = 'quiz_kinds';

  /// Волна 1: пропуски в тексте, соберите предложение, пары.
  static const quizKindsV2 = 'quiz_kinds_v2';

  /// Карточки слов с повторением по дням (как DuoCards).
  static const flashcards = 'flashcards';

  /// Узбекский язык в меню языков — пока перевод вычитывает носитель.
  static const langUz = 'lang_uz';

  /// Живой тест на уроке (docs/design/LIVE-QUIZ.md).
  static const liveQuiz = 'live_quiz';

  /// Курсы с видео для учебных центров (docs/design/COURSES.md).
  static const courses = 'courses';

  /// «Мой словарь» ученика и отчёт репетитору (docs/design/DICTIONARY.md).
  static const dictionary = 'dictionary';
}

/// Настройки с сервера (`GET /app-config`): минимальная версия и флаги фич.
class RemoteConfig {
  const RemoteConfig({
    this.minVersion,
    this.features = const {},
    this.communityUrl,
  });

  factory RemoteConfig.fromJson(Map<String, dynamic> json) => RemoteConfig(
    minVersion: json['min_version'] as String?,
    features: {
      for (final e in (json['features'] as Map? ?? const {}).entries)
        if (e.value == true) e.key as String,
    },
    communityUrl: json['community_url'] as String?,
  );

  Map<String, dynamic> toJson() => {
    'min_version': minVersion,
    'features': {for (final f in features) f: true},
    'community_url': communityUrl,
  };

  final String? minVersion;
  final Set<String> features;

  /// Группа репетиторов в Telegram; null — пункта «Сообщество» нет.
  final String? communityUrl;

  bool isEnabled(String feature) => features.contains(feature);

  /// Версия [appVersion] ниже минимальной — работать нельзя, нужно обновиться.
  bool requiresUpdate(String appVersion) {
    final min = minVersion;
    return min != null && compareVersions(appVersion, min) < 0;
  }
}

/// Сравнивает версии вида 1.2.3 (суффиксы +build и -pre не учитываются).
int compareVersions(String a, String b) {
  List<int> parts(String v) => v
      .split(RegExp('[+-]'))
      .first
      .split('.')
      .map((p) => int.tryParse(p) ?? 0)
      .toList();
  final pa = parts(a), pb = parts(b);
  for (var i = 0; i < 3; i++) {
    final x = i < pa.length ? pa[i] : 0;
    final y = i < pb.length ? pb[i] : 0;
    if (x != y) return x.compareTo(y);
  }
  return 0;
}
