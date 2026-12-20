import 'dart:async';
import 'dart:convert';

import 'package:dio/dio.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:web_socket_channel/web_socket_channel.dart';

import '../../features/auth/presentation/providers/auth_provider.dart';
import '../config/app_config.dart';
import '../network/api_client.dart';

/// Событие от сервера (backend/internal/features/realtime).
@immutable
class RealtimeEvent {
  const RealtimeEvent(this.type, this.data, {this.groupId});

  factory RealtimeEvent.fromJson(Map<String, dynamic> j) => RealtimeEvent(
    j['type'] as String? ?? '',
    j['data'],
    groupId: j['group_id'] as String?,
  );

  final String type;
  final String? groupId;
  final Object? data;
}

/// Одно соединение на приложение: `GET /ws?ticket=…`. Билет берётся обычным
/// запросом с токеном (браузер не даёт заголовков у WebSocket). Оборвалось —
/// переподключение с паузой 1, 2, 4 … 30 с. Писать — через REST, сокет только
/// доставляет события.
class RealtimeClient {
  RealtimeClient(this._dio, {WebSocketChannel Function(Uri)? connect})
    : _connect = connect ?? WebSocketChannel.connect;

  final Dio _dio;
  final WebSocketChannel Function(Uri) _connect;
  final _events = StreamController<RealtimeEvent>.broadcast();
  WebSocketChannel? _channel;
  StreamSubscription<dynamic>? _sub;
  Timer? _retry;
  int _attempt = 0;
  bool _closed = false;

  Stream<RealtimeEvent> get events => _events.stream;

  /// Соединение (пере)установлено.
  static const connectedEvent = 'realtime.connected';

  /// Адрес сокета из адреса API: http→ws, https→wss.
  static Uri socketUri(String apiUrl, String ticket) {
    final api = Uri.parse(apiUrl);
    return api.replace(
      scheme: api.scheme == 'https' ? 'wss' : 'ws',
      path: '${api.path}/ws',
      queryParameters: {'ticket': ticket},
    );
  }

  Future<void> start() async {
    if (_closed) return;
    try {
      final res = await _dio.post<Map<String, dynamic>>('/ws/ticket');
      final ticket = (res.data!['data'] as Map<String, dynamic>)['ticket'];
      final channel = _connect(socketUri(AppConfig.apiUrl, ticket as String));
      await channel.ready;
      _channel = channel;
      _attempt = 0;
      // Пока соединения не было, события могли пройти мимо — экраны по
      // этому сигналу заново берут состояние через REST.
      _events.add(const RealtimeEvent(connectedEvent, null));
      _sub = channel.stream.listen(
        (raw) => _events.add(
          RealtimeEvent.fromJson(
            jsonDecode(raw as String) as Map<String, dynamic>,
          ),
        ),
        onDone: _reconnect,
        onError: (_) => _reconnect(),
      );
    } catch (e) {
      debugPrint('realtime: $e');
      _reconnect();
    }
  }

  void _reconnect() {
    if (_closed) return;
    unawaited(_sub?.cancel());
    _sub = null;
    _channel = null;
    final seconds = [1, 2, 4, 8, 16, 30][_attempt.clamp(0, 5)];
    _attempt++;
    _retry = Timer(Duration(seconds: seconds), start);
  }

  Future<void> close() async {
    _closed = true;
    _retry?.cancel();
    await _sub?.cancel();
    await _channel?.sink.close();
    await _events.close();
  }
}

/// Соединение живёт, пока пользователь вошёл.
final realtimeClientProvider = Provider<RealtimeClient?>((ref) {
  final signedIn = ref.watch(authProvider.select((s) => s.isAuthenticated));
  if (!signedIn) return null;
  final client = RealtimeClient(ref.watch(dioProvider));
  unawaited(client.start());
  ref.onDispose(client.close);
  return client;
});

/// Все события от сервера.
final realtimeEventsProvider = StreamProvider<RealtimeEvent>((ref) {
  final client = ref.watch(realtimeClientProvider);
  return client?.events ?? const Stream.empty();
});
