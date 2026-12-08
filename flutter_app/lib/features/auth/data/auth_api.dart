import 'dart:typed_data';

import 'package:dio/dio.dart';

import '../../../core/config/app_config.dart';
import 'models/user_dto.dart';
import '../domain/entities/send_code_result.dart';

class AuthApi {
  AuthApi(this._dio);

  final Dio _dio;

  /// [channel]: 'telegram' — код через бота MaMu Learn, 'sms' — по SMS.
  Future<SendCodeResult> sendCode(
    String phone, {
    required String channel,
  }) async {
    final resp = await _dio.post<Map<String, dynamic>>(
      '/auth/send-code',
      data: {'phone': phone, 'channel': channel},
    );
    final data = resp.data?['data'] as Map<String, dynamic>? ?? const {};
    return SendCodeResult(
      channel: data['channel'] as String? ?? channel,
      delivered: data['delivered'] as bool? ?? true,
      botUrl: data['bot_url'] as String?,
    );
  }

  Future<AuthResponseDto> verify(
    String phone,
    String code, {
    String deviceInfo = '',
  }) async {
    final resp = await _dio.post<Map<String, dynamic>>(
      '/auth/verify',
      data: {
        'phone': phone,
        'code': code,
        'device_info': deviceInfo,
        // Экран входа показывает согласие с этой версией политики.
        'privacy_version': AppConfig.privacyVersion,
      },
    );
    return AuthResponseDto.fromJson(resp.data!['data'] as Map<String, dynamic>);
  }

  Future<AuthResponseDto> googleSignIn(
    String idToken, {
    String deviceInfo = '',
  }) async {
    final resp = await _dio.post<Map<String, dynamic>>(
      '/auth/google',
      data: {
        'id_token': idToken,
        'device_info': deviceInfo,
        'privacy_version': AppConfig.privacyVersion,
      },
    );
    return AuthResponseDto.fromJson(resp.data!['data'] as Map<String, dynamic>);
  }

  Future<({String accessToken, String refreshToken})> refresh(
    String refreshToken,
  ) async {
    final resp = await _dio.post<Map<String, dynamic>>(
      '/auth/refresh',
      data: {'refresh_token': refreshToken},
    );
    final data = resp.data!['data'] as Map<String, dynamic>;
    return (
      accessToken: data['access_token'] as String,
      refreshToken: data['refresh_token'] as String,
    );
  }

  Future<UserDto> createChild(String name) async {
    final resp = await _dio.post<Map<String, dynamic>>(
      '/auth/children',
      data: {'name': name},
    );
    return UserDto.fromJson(resp.data!['data'] as Map<String, dynamic>);
  }

  Future<({String code, DateTime expiresAt})> childLoginCode(
    String childId,
  ) async {
    final resp = await _dio.post<Map<String, dynamic>>(
      '/auth/children/$childId/login-code',
    );
    final d = resp.data!['data'] as Map<String, dynamic>;
    return (
      code: d['code'] as String,
      expiresAt: DateTime.parse(d['expires_at'] as String),
    );
  }

  Future<AuthResponseDto> childSignIn(
    String code, {
    String deviceInfo = '',
  }) async {
    final resp = await _dio.post<Map<String, dynamic>>(
      '/auth/child-login',
      data: {'code': code, 'device_info': deviceInfo},
    );
    return AuthResponseDto.fromJson(resp.data!['data'] as Map<String, dynamic>);
  }

  Future<void> logout(String refreshToken) async {
    await _dio.post<void>(
      '/auth/logout',
      data: {'refresh_token': refreshToken},
    );
  }

  Future<UserDto> setRole(String role) async {
    final resp = await _dio.post<Map<String, dynamic>>(
      '/auth/role',
      data: {'role': role},
    );
    return UserDto.fromJson(resp.data!['data'] as Map<String, dynamic>);
  }

  Future<UserDto> getMe() async {
    final resp = await _dio.get<Map<String, dynamic>>('/me');
    return UserDto.fromJson(resp.data!['data'] as Map<String, dynamic>);
  }

  /// [username] "" убирает @username.
  Future<UserDto> updateMe({
    String? name,
    String? language,
    String? username,
    bool? isChild,
  }) async {
    final body = <String, dynamic>{
      if (name != null) 'name': name,
      if (language != null) 'language': language,
      if (username != null) 'username': username,
      if (isChild != null) 'is_child': isChild,
    };
    final resp = await _dio.patch<Map<String, dynamic>>('/me', data: body);
    return UserDto.fromJson(resp.data!['data'] as Map<String, dynamic>);
  }

  /// Фото профиля (только взрослые): путь — телефон, содержимое — веб.
  Future<UserDto> uploadAvatar({
    String? path,
    Uint8List? bytes,
    required String name,
  }) async {
    final file = bytes != null
        ? MultipartFile.fromBytes(bytes, filename: name)
        : await MultipartFile.fromFile(path!, filename: name);
    final resp = await _dio.post<Map<String, dynamic>>(
      '/me/avatar',
      data: FormData.fromMap({'file': file}),
    );
    return UserDto.fromJson(resp.data!['data'] as Map<String, dynamic>);
  }

  Future<UserDto> setAvatarPreset(String preset) async {
    final resp = await _dio.put<Map<String, dynamic>>(
      '/me/avatar/preset',
      data: {'preset': preset},
    );
    return UserDto.fromJson(resp.data!['data'] as Map<String, dynamic>);
  }

  Future<UserDto> deleteAvatar() async {
    final resp = await _dio.delete<Map<String, dynamic>>('/me/avatar');
    return UserDto.fromJson(resp.data!['data'] as Map<String, dynamic>);
  }

  /// Безвозвратно удаляет аккаунт со всеми данными.
  Future<void> deleteMe() => _dio.delete<void>('/me');

  Future<void> addDeviceToken(String token, String platform) async {
    await _dio.post<void>(
      '/me/device-token',
      data: {'token': token, 'platform': platform},
    );
  }
}
