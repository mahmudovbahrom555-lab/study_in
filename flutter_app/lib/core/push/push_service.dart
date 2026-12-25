import 'dart:async';

import 'package:firebase_core/firebase_core.dart';
import 'package:firebase_messaging/firebase_messaging.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../features/auth/presentation/providers/auth_provider.dart';
import '../../features/notifications/data/notifications_api.dart';
import '../../features/notifications/domain/entities/notification.dart';
import '../../features/notifications/presentation/notification_target.dart';
import '../network/api_client.dart';
import '../router/app_router.dart';

/// Push (Firebase): только Android и только если сборка с google-services.json
/// (в CI — из секрета). Иначе молча выключен: уведомления остаются в
/// приложении и в Telegram.
class PushService {
  PushService(this._ref);

  final Ref _ref;
  String? _token;
  StreamSubscription<String>? _refresh;
  StreamSubscription<RemoteMessage>? _opened;
  bool _ready = false;

  NotificationsApi get _api => NotificationsApi(_ref.read(dioProvider));

  /// После входа: спросить разрешение (Android 13+), отдать токен серверу,
  /// открывать по нажатию на push то же, что по уведомлению в приложении.
  Future<void> start() async {
    if (kIsWeb || defaultTargetPlatform != TargetPlatform.android) return;
    try {
      if (!_ready) {
        await Firebase.initializeApp();
        _ready = true;
      }
      final m = FirebaseMessaging.instance;
      final perm = await m.requestPermission();
      if (perm.authorizationStatus == AuthorizationStatus.denied) return;
      // Токен FCM, а не новый FID (register/onRegistered): сервер шлёт по
      // токену (fcm/pusher.go, поле message.token) — проверенный путь.
      // ignore: deprecated_member_use
      final token = await m.getToken();
      if (token != null) await _register(token);
      // ignore: deprecated_member_use
      _refresh ??= m.onTokenRefresh.listen(_register);
      _opened ??= FirebaseMessaging.onMessageOpenedApp.listen(_open);
      final first = await m.getInitialMessage();
      if (first != null) _open(first);
    } catch (e) {
      // Сборка без Firebase или нет Google Play Services — без push.
      debugPrint('push: off ($e)');
    }
  }

  /// Выход: этот телефон больше не получает push этого пользователя.
  Future<void> stop() async {
    final token = _token;
    _token = null;
    await _refresh?.cancel();
    await _opened?.cancel();
    _refresh = _opened = null;
    if (token == null) return;
    try {
      await _api.unregisterDevice(token);
      // ignore: deprecated_member_use
      await FirebaseMessaging.instance.deleteToken();
    } catch (e) {
      debugPrint('push: unregister failed ($e)');
    }
  }

  Future<void> _register(String token) async {
    _token = token;
    try {
      await _api.registerDevice(token);
    } catch (e) {
      debugPrint('push: register failed ($e)');
    }
  }

  void _open(RemoteMessage msg) {
    final data = msg.data;
    final n = AppNotification(
      id: '',
      title: msg.notification?.title ?? '',
      body: msg.notification?.body ?? '',
      isRead: true,
      createdAt: DateTime.now(),
      type: data['type'] as String?,
      data: {for (final e in data.entries) e.key: '${e.value}'},
    );
    final target = notificationTarget(
      n,
      role: _ref.read(authProvider).user?.role,
    );
    if (target != null) _ref.read(routerProvider).push(target);
  }
}

final pushServiceProvider = Provider<PushService>(PushService.new);
