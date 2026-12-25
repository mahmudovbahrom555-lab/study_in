import 'package:dio/dio.dart';
import 'package:flutter/foundation.dart';

import '../localization/l10n.dart';

/// Переводит любую ошибку в понятный пользователю текст на языке интерфейса.
///
/// Никогда не возвращает текст исключения: пользователь не должен видеть
/// `DioException [bad response]…` и системные сообщения.
/// Сырая ошибка печатается в консоль в debug-сборке, чтобы разработчик её видел.
String userErrorMessage(Object error) {
  if (kDebugMode) debugPrint('userErrorMessage: $error');
  final l10n = currentL10n;

  if (error is DioException) {
    switch (error.type) {
      case DioExceptionType.connectionTimeout:
      case DioExceptionType.sendTimeout:
      case DioExceptionType.receiveTimeout:
        return l10n.errTimeout;
      case DioExceptionType.connectionError:
        return l10n.errNoConnection;
      case DioExceptionType.cancel:
        return l10n.errCancelled;
      case DioExceptionType.badCertificate:
        return l10n.errBadCertificate;
      case DioExceptionType.badResponse:
        final byCode = _byCode(l10n, _serverCode(error.response?.data));
        if (byCode != null) return byCode;
        return _byStatus(
          l10n,
          error.response?.statusCode,
          _serverMessage(error.response?.data),
        );
      case DioExceptionType.unknown:
        return l10n.errGeneric;
    }
  }
  return l10n.errGeneric;
}

/// Коды доменных ошибок, для которых у нас есть точный текст.
String? _byCode(AppLocalizations l10n, String? code) => switch (code) {
  'FILE_TOO_LARGE' => l10n.errFileTooLarge,
  'FILE_TYPE_NOT_ALLOWED' => l10n.errFileType,
  'FILE_EMPTY' => l10n.errFileEmpty,
  'TOO_MANY_FILES' => l10n.errTooManyFiles,
  'ALREADY_GRADED' => l10n.errAlreadyGraded,
  'SUBMISSION_EMPTY' => l10n.errSubmissionEmpty,
  'FILE_IN_USE' ||
  'FILE_NOT_FOUND' ||
  'FILE_MISSING' => l10n.errFileUnavailable,
  'GRADE_ABOVE_MAX' => l10n.errGradeAboveMax,
  'GRADE_MAX_TOO_LARGE' => l10n.errGradeMaxTooLarge,
  'ACCOUNT_BLOCKED' => l10n.errAccountBlocked,
  // Код из SMS/Telegram при входе и код ребёнка для привязки родителя.
  'INVALID_CODE' => l10n.errSmsCodeWrong,
  'CODE_EXPIRED' => l10n.errSmsCodeExpired,
  'CODE_INVALID' => l10n.errLinkCodeInvalid,
  'LIVE_NO_QUESTIONS' => l10n.errLiveNoQuestions,
  'BAD_ONLINE_URL' => l10n.onlineUrlInvalid,
  'YOUTUBE_LINK' => l10n.errYoutubeLink,
  'NOT_A_CHILD' => l10n.errNotAChild,
  'CHILD_CODE_INVALID' => l10n.errChildCodeInvalid,
  'STUDENT_NOT_IN_GROUP' => l10n.errStudentNotInGroup,
  'HOMEWORK_GRADE_READONLY' => l10n.homeworkGradeReadonly,
  'ALREADY_MEMBER' => l10n.errAlreadyMember,
  'INVITE_NOT_FOUND' => l10n.errInviteNotFound,
  'GROUP_ARCHIVED' => l10n.errGroupArchived,
  'BANNED_FROM_GROUP' => l10n.errBannedFromGroup,
  'REQUEST_DECIDED' => l10n.errRequestDecided,
  'USERNAME_TAKEN' => l10n.errUsernameTaken,
  'INVALID_USERNAME' => l10n.usernameRules,
  'AI_LIMIT' => l10n.errAiLimit,
  'QUIZ_EMPTY' => l10n.errQuizEmpty,
  'COURSE_EMPTY' => l10n.courseNeedLesson,
  'DECK_EMPTY' => l10n.errDeckEmpty,
  'WORD_EXISTS' => l10n.dictionaryExists,
  'NO_TRANSLATION' => l10n.errNoTranslation,
  'NO_STUDENTS' => l10n.onlineNoStudents,
  'TIME_UP' => l10n.quizTimeUp,
  'AI_EMPTY_DRAFT' => l10n.errAiEmptyDraft,
  'AI_DISABLED' => l10n.errAiDisabled,
  _ => null,
};

String? _serverCode(Object? data) {
  if (data is Map && data['error'] is Map) {
    final code = (data['error'] as Map)['code'];
    if (code is String) return code;
  }
  return null;
}

String _byStatus(AppLocalizations l10n, int? status, String? serverMessage) {
  // Сервер пока отвечает то по-русски («Роль уже установлена»), то по-английски
  // («forbidden»). Его текст показываем, только если он на языке интерфейса
  // и написан для людей — иначе берём свой перевод по коду ответа.
  final readable = _matchesLanguage(serverMessage, l10n.localeName)
      ? serverMessage
      : null;

  switch (status) {
    case 400:
    case 422:
      return readable ?? l10n.errValidation;
    case 401:
      return l10n.errSessionExpired;
    case 403:
      return l10n.errForbidden;
    case 404:
      return l10n.errNotFound;
    case 409:
      return readable ?? l10n.errConflict;
    case 413:
      return l10n.errFileTooLarge;
    case 429:
      return l10n.errRateLimit;
  }
  if (status != null && status >= 500) return l10n.errServer;
  return readable ?? l10n.errGeneric;
}

final _cyrillic = RegExp('[а-яА-ЯёЁ]');

/// Английские тексты сервера («not found», «forbidden») — технические,
/// поэтому для английского интерфейса текст сервера не используем.
bool _matchesLanguage(String? message, String localeName) =>
    message != null && localeName == 'ru' && _cyrillic.hasMatch(message);

String? _serverMessage(Object? data) {
  // Формат ответа: { "error": { "code": "...", "message": "..." } }
  if (data is Map && data['error'] is Map) {
    final message = (data['error'] as Map)['message'];
    if (message is String) return message;
  }
  return null;
}
