import '../../config/client_info.dart';
import 'dart:convert';

import 'package:dio/dio.dart';

import '../../storage/secure_storage.dart';

/// Добавляет Bearer-токен к каждому запросу. Токен, который вот-вот истечёт,
/// обновляет заранее; при 401 обновляет через /auth/refresh и повторяет запрос.
class AuthInterceptor extends Interceptor {
  AuthInterceptor(
    this._storage,
    this._dio, {
    required this.onSessionExpired,
    Dio? refreshDio,
  }) : _refreshDio =
           refreshDio ??
           (Dio(_dio.options.copyWith())
             // Те же соединения: иначе обновление открывает новое (~600 мс).
             ..httpClientAdapter = _dio.httpClientAdapter);

  final SecureStorage _storage;
  final Dio _dio;

  /// Обновление идёт отдельным клиентом без этого перехватчика: иначе 401 на
  /// самом /auth/refresh снова запускает обновление — бесконечный цикл.
  final Dio _refreshDio;

  /// Сервер отверг refresh-токен (истёк, отозван, аккаунт удалён) —
  /// приложение должно вернуть пользователя на вход.
  final void Function() onSessionExpired;

  /// Одно обновление на все запросы, получившие 401 одновременно: сервер
  /// меняет refresh-токен при каждом обновлении, второй параллельный запрос
  /// со старым токеном выкинул бы пользователя из аккаунта.
  Future<String?>? _refreshing;

  /// Часы телефона минус часы сервера, с; узнаём по свежему токену. Пока не
  /// знаем — верим часам телефона: если они спешат, обновление будет одно
  /// лишнее, после него поправка известна.
  int? _skew;

  /// Запас до истечения токена, при котором его обновляют заранее.
  static const _margin = 30;

  @override
  Future<void> onRequest(
    RequestOptions options,
    RequestInterceptorHandler handler,
  ) async {
    var token = await _storage.getAccessToken();
    if (token != null && _expiresSoon(token)) {
      // Иначе запрос сначала получит 401 — лишний путь до сервера и обратно.
      token = await _sharedRefresh() ?? token;
    }
    if (token != null) {
      options.headers['Authorization'] = 'Bearer $token';
    }
    handler.next(options);
  }

  bool _expiresSoon(String token) {
    final exp = _claim(token, 'exp');
    if (exp == null) return false;
    final serverNow = _nowSec() - (_skew ?? 0);
    return exp - serverNow <= _margin;
  }

  Future<String?> _sharedRefresh() =>
      _refreshing ??= _refresh().whenComplete(() => _refreshing = null);

  @override
  Future<void> onError(
    DioException err,
    ErrorInterceptorHandler handler,
  ) async {
    if (err.response?.statusCode != 401) {
      handler.next(err);
      return;
    }

    final newToken = await _sharedRefresh();
    if (newToken == null) {
      handler.next(err);
      return;
    }
    try {
      final opts = err.requestOptions
        ..headers['Authorization'] = 'Bearer $newToken';
      handler.resolve(await _dio.fetch<dynamic>(opts));
    } on DioException catch (e) {
      handler.next(e);
    }
  }

  /// Новый access-токен или null, если обновить не удалось.
  Future<String?> _refresh() async {
    final refreshToken = await _storage.getRefreshToken();
    if (refreshToken == null) return null;
    try {
      final resp = await _refreshDio.post<Map<String, dynamic>>(
        '/auth/refresh',
        // Свежая версия и источник установки — сервер запишет их в сессию.
        data: {'refresh_token': refreshToken, 'device_info': appClientInfo},
      );
      final data = resp.data?['data'] as Map<String, dynamic>?;
      if (data == null) return null;
      final access = data['access_token'] as String;
      if (_claim(access, 'iat') case final iat?) _skew = _nowSec() - iat;
      await _storage.saveTokens(
        accessToken: access,
        refreshToken: data['refresh_token'] as String,
      );
      return access;
    } on DioException catch (e) {
      // Выходим, только если сервер отверг refresh-токен.
      // Обрыв сети при обновлении — не повод терять вход.
      final status = e.response?.statusCode;
      if (status == 400 || status == 401) {
        await _storage.clearTokens();
        onSessionExpired();
      }
      return null;
    }
  }

  static int _nowSec() => DateTime.now().millisecondsSinceEpoch ~/ 1000;

  /// Числовое поле из тела JWT; null — токен не разобрать.
  static int? _claim(String jwt, String name) {
    final parts = jwt.split('.');
    if (parts.length != 3) return null;
    try {
      final body = utf8.decode(base64Url.decode(base64Url.normalize(parts[1])));
      return (jsonDecode(body) as Map<String, dynamic>)[name] as int?;
    } catch (_) {
      return null; // не JWT — обновим по 401, как раньше
    }
  }
}
