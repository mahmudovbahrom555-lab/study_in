import 'dart:typed_data';

import 'package:dio/dio.dart';

import '../../../core/storage/secure_storage.dart';
import '../domain/entities/send_code_result.dart';
import '../domain/entities/user.dart';
import '../domain/repositories/auth_repository.dart';
import 'auth_api.dart';
import 'models/user_dto.dart';

class AuthRepositoryImpl implements AuthRepository {
  AuthRepositoryImpl(this._api, this._storage);

  final AuthApi _api;
  final SecureStorage _storage;

  @override
  Future<SendCodeResult> sendCode(String phone) async {
    try {
      return await _api.sendCode(phone, channel: 'telegram');
    } on DioException catch (e) {
      if (_serverCode(e) != 'TELEGRAM_UNAVAILABLE') rethrow;
      return _api.sendCode(phone, channel: 'sms');
    }
  }

  static String? _serverCode(DioException e) {
    final data = e.response?.data;
    if (data is Map && data['error'] is Map) {
      return (data['error'] as Map)['code'] as String?;
    }
    return null;
  }

  @override
  Future<({String accessToken, String refreshToken, User user, bool isNewUser})>
  verify(String phone, String code, {String deviceInfo = ''}) async {
    return _signedIn(await _api.verify(phone, code, deviceInfo: deviceInfo));
  }

  @override
  Future<({String accessToken, String refreshToken, User user, bool isNewUser})>
  googleSignIn(String idToken, {String deviceInfo = ''}) async {
    return _signedIn(await _api.googleSignIn(idToken, deviceInfo: deviceInfo));
  }

  Future<({String accessToken, String refreshToken, User user, bool isNewUser})>
  _signedIn(AuthResponseDto dto) async {
    await _storage.saveTokens(
      accessToken: dto.accessToken,
      refreshToken: dto.refreshToken,
    );
    return (
      accessToken: dto.accessToken,
      refreshToken: dto.refreshToken,
      user: dto.user.toEntity(),
      isNewUser: dto.isNewUser,
    );
  }

  @override
  Future<({String accessToken, String refreshToken})> refresh(
    String refreshToken,
  ) async {
    final tokens = await _api.refresh(refreshToken);
    await _storage.saveTokens(
      accessToken: tokens.accessToken,
      refreshToken: tokens.refreshToken,
    );
    return tokens;
  }

  @override
  Future<void> logout(String refreshToken) async {
    await _api.logout(refreshToken);
    await _storage.clearTokens();
  }

  @override
  Future<User> createChild(String name) async =>
      (await _api.createChild(name)).toEntity();

  @override
  Future<({String code, DateTime expiresAt})> childLoginCode(String childId) =>
      _api.childLoginCode(childId);

  @override
  Future<({String accessToken, String refreshToken, User user, bool isNewUser})>
  childSignIn(String code, {String deviceInfo = ''}) async {
    return _signedIn(await _api.childSignIn(code, deviceInfo: deviceInfo));
  }

  @override
  Future<User> setRole(String role) async {
    final dto = await _api.setRole(role);
    // Роль зашита в JWT, а текущий токен выпущен до её выбора —
    // без перевыпуска API отвечает 403 на эндпоинты с проверкой роли.
    final refreshToken = await _storage.getRefreshToken();
    if (refreshToken != null) {
      await refresh(refreshToken);
    }
    return dto.toEntity();
  }

  @override
  Future<User> getMe() async {
    final dto = await _api.getMe();
    return dto.toEntity();
  }

  @override
  Future<User> updateMe({
    String? name,
    String? language,
    String? username,
    bool? isChild,
  }) async {
    final dto = await _api.updateMe(
      name: name,
      language: language,
      username: username,
      isChild: isChild,
    );
    return dto.toEntity();
  }

  @override
  Future<User> uploadAvatar({
    String? path,
    Uint8List? bytes,
    required String name,
  }) async {
    final dto = await _api.uploadAvatar(path: path, bytes: bytes, name: name);
    return dto.toEntity();
  }

  @override
  Future<User> setAvatarPreset(String preset) async =>
      (await _api.setAvatarPreset(preset)).toEntity();

  @override
  Future<User> deleteAvatar() async => (await _api.deleteAvatar()).toEntity();

  @override
  Future<void> deleteAccount() async {
    await _api.deleteMe();
    await _storage.clearTokens();
  }

  @override
  Future<void> addDeviceToken(String token, String platform) =>
      _api.addDeviceToken(token, platform);
}
