import 'package:dio/dio.dart';

/// В браузере соединения держит сам браузер.
HttpClientAdapter keepAliveAdapter() => HttpClientAdapter();
