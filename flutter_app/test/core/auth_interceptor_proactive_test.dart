import 'dart:convert';
import 'dart:typed_data';

import 'package:dio/dio.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/core/network/interceptors/auth_interceptor.dart';
import 'package:mamu_learn/core/storage/secure_storage.dart';

class _MemStorage extends SecureStorage {
  _MemStorage(this.access) : super(const FlutterSecureStorage());

  String? access;
  String? refresh = 'r1';

  @override
  Future<void> saveTokens({
    required String accessToken,
    required String refreshToken,
  }) async {
    access = accessToken;
    refresh = refreshToken;
  }

  @override
  Future<String?> getAccessToken() async => access;
  @override
  Future<String?> getRefreshToken() async => refresh;
  @override
  Future<void> clearTokens() async => access = refresh = null;
}

int _localNow() => DateTime.now().millisecondsSinceEpoch ~/ 1000;

String _jwt({required int iat, required int exp}) =>
    'h.${base64Url.encode(utf8.encode(jsonEncode({'iat': iat, 'exp': exp}))).replaceAll('=', '')}.s';

/// Сервер со своими часами: [skew] — на сколько секунд часы телефона спешат.
class _Server implements HttpClientAdapter {
  _Server({this.skew = 0});

  final int skew;
  int refreshCalls = 0;
  final authHeaders = <String?>[];

  int get serverNow => _localNow() - skew;

  @override
  Future<ResponseBody> fetch(
    RequestOptions o,
    Stream<Uint8List>? _,
    Future<void>? __,
  ) async {
    ResponseBody json(int status, Object body) => ResponseBody.fromString(
      jsonEncode(body),
      status,
      headers: {
        Headers.contentTypeHeader: [Headers.jsonContentType],
      },
    );
    if (o.path == '/auth/refresh') {
      refreshCalls++;
      final now = serverNow;
      return json(200, {
        'data': {
          'access_token': _jwt(iat: now, exp: now + 900),
          'refresh_token': 'r${refreshCalls + 1}',
        },
      });
    }
    authHeaders.add(o.headers['Authorization'] as String?);
    return json(200, {
      'data': {'id': 'u1'},
    });
  }

  @override
  void close({bool force = false}) {}
}

Dio _dio(_Server server, _MemStorage storage) {
  final dio = Dio(BaseOptions(baseUrl: 'http://test'))
    ..httpClientAdapter = server;
  // refreshDio не передан: обновление должно идти тем же адаптером.
  dio.interceptors.add(AuthInterceptor(storage, dio, onSessionExpired: () {}));
  return dio;
}

void main() {
  test(
    'a token about to expire is refreshed before the request, no 401 trip',
    () async {
      final server = _Server();
      final now = server.serverNow;
      final storage = _MemStorage(_jwt(iat: now - 890, exp: now + 10));
      final dio = _dio(server, storage);

      await dio.get<dynamic>('/me');

      expect(server.refreshCalls, 1, reason: 'through the shared adapter');
      expect(server.authHeaders, ['Bearer ${storage.access}']);
    },
  );

  test('a fresh token is sent as is', () async {
    final server = _Server();
    final now = server.serverNow;
    final token = _jwt(iat: now, exp: now + 900);
    final dio = _dio(server, _MemStorage(token));

    await dio.get<dynamic>('/me');

    expect(server.refreshCalls, 0);
    expect(server.authHeaders, ['Bearer $token']);
  });

  test('phone clock an hour ahead: at most one extra refresh', () async {
    final server = _Server(skew: 3600);
    final now = server.serverNow;
    // По часам сервера токен живёт ещё 10 минут, по часам телефона — истёк.
    final dio = _dio(server, _MemStorage(_jwt(iat: now - 300, exp: now + 600)));

    for (var i = 0; i < 3; i++) {
      await dio.get<dynamic>('/me');
    }

    expect(server.refreshCalls, 1);
    expect(server.authHeaders, hasLength(3));
  });
}
