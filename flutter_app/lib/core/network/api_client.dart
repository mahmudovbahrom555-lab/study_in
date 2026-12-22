import 'package:dio/dio.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../config/app_config.dart';
import '../storage/secure_storage.dart';
import 'http_adapter.dart';
import 'interceptors/auth_interceptor.dart';
import 'interceptors/logging_interceptor.dart';

final dioProvider = Provider<Dio>(createDio);

/// Растёт, когда сервер отверг сессию посреди работы; authProvider слушает
/// его и возвращает пользователя на экран входа.
final sessionExpiredProvider = StateProvider<int>((ref) => 0);

Dio createDio([Ref? ref]) {
  final dio = Dio(
    BaseOptions(
      baseUrl: AppConfig.apiUrl,
      connectTimeout: const Duration(seconds: 10),
      receiveTimeout: const Duration(seconds: 30),
      sendTimeout: const Duration(seconds: 30),
      headers: {
        'Content-Type': 'application/json',
        'Accept': 'application/json',
      },
      validateStatus: (status) =>
          status != null && status >= 200 && status < 300,
    ),
  )..httpClientAdapter = keepAliveAdapter();

  if (AppConfig.isDev) {
    dio.interceptors.add(LoggingInterceptor());
  }

  if (ref != null) {
    final storage = ref.read(secureStorageProvider);
    dio.interceptors.add(
      AuthInterceptor(
        storage,
        dio,
        onSessionExpired: () =>
            ref.read(sessionExpiredProvider.notifier).state++,
      ),
    );
  }

  return dio;
}
