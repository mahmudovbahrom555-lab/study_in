abstract class Routes {
  static const splash = '/';
  static const updateRequired = '/update-required';
  static const phone = '/phone';
  static const verify = '/verify';
  static const roleSelect = '/role-select';
  static const profileSetup = '/profile-setup';
  static const childPicker = '/child-picker';
  static const home = '/home';
  static const groups = '/groups';
  static String group(String id) => '/groups/$id';

  /// fromSearch — группу нашли поиском: заявка репетитору, а не сразу в группу.
  static String joinGroup(String code, {bool fromSearch = false}) =>
      '/join-group/$code${fromSearch ? '?from=search' : ''}';
  static const groupSearch = '/group-search';
  static String groupFeed(String id) => '/groups/$id/feed';

  /// Тест только что создан: [ai] — сразу «Создать с ИИ», [paste] — сразу
  /// окно вставки вопросов (иначе тест открывается пустым).
  static String quiz(
    String groupId,
    String quizId, {
    bool ai = false,
    bool paste = false,
  }) =>
      '/groups/$groupId/quizzes/$quizId${ai
          ? '?ai=1'
          : paste
          ? '?paste=1'
          : ''}';
  static String quizStats(String groupId, String quizId) =>
      '/groups/$groupId/quizzes/$quizId/stats';
  static String quizAttempt(String groupId, String quizId) =>
      '/groups/$groupId/quizzes/$quizId/attempt';
  static String groupGrades(String groupId) => '/groups/$groupId/grades';
  static String groupAttendance(String groupId) =>
      '/groups/$groupId/attendance';
  static String groupAssignments(String groupId) =>
      '/groups/$groupId/assignments';
  static String assignment(String groupId, String assignmentId) =>
      '/groups/$groupId/assignments/$assignmentId';
  static const notifications = '/notifications';
  static const account = '/account';
  static String aiInsights(String groupId) => '/groups/$groupId/ai-insights';
  static String studentProgress(String groupId, String studentId) =>
      '/groups/$groupId/students/$studentId/progress';
  static const ownerRisk = '/owner/risk-alerts';
  static String parentRoi(String studentId, String groupId) =>
      '/parent/children/$studentId/groups/$groupId/roi';
}
