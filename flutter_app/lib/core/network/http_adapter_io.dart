import 'dart:io';

import 'package:dio/dio.dart';
import 'package:dio/io.dart';

/// Сервер далеко: каждый путь туда и обратно ~200 мс. По умолчанию Dart
/// закрывает соединение после 15 с простоя, и следующее нажатие заново
/// открывает TCP и TLS — ~600 мс вместо ~200 (замер 2026-12-22: после паузы
/// 20 с 623 мс против 212 мс). Минута покрывает обычные паузы между
/// действиями и меньше таймаутов простоя у сервера и операторов связи.
HttpClientAdapter keepAliveAdapter() => IOHttpClientAdapter(
  createHttpClient: () =>
      HttpClient()..idleTimeout = const Duration(seconds: 60),
);
