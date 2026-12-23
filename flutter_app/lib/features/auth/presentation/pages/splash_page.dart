import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../../core/launch_screen.dart';
import '../../../../core/remote_config/remote_config_provider.dart';
import '../../../../core/router/app_router.dart';
import '../../../../core/router/routes.dart';
import '../../../../core/widgets/brand_mark.dart';
import '../../../../core/widgets/error_view.dart';
import '../providers/auth_provider.dart';

class SplashPage extends ConsumerStatefulWidget {
  const SplashPage({super.key});

  @override
  ConsumerState<SplashPage> createState() => _SplashPageState();
}

class _SplashPageState extends ConsumerState<SplashPage> {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _init());
  }

  Future<void> _init() async {
    final appVersion = ref.read(appInfoProvider).version;
    final router = ref.read(routerProvider);
    // Настройки сервера — из кэша, свежие подтянутся в фоне: ждать их на
    // старте — лишний запрос через океан. Потребовал обновиться — уводим.
    unawaited(
      // ref после ухода со splash недоступен — только результат и router.
      ref.read(remoteConfigProvider.notifier).refresh().then((config) {
        if (config.requiresUpdate(appVersion)) {
          router.go(Routes.updateRequired);
        }
      }),
    );
    await ref.read(authProvider.notifier).checkAuth();
    if (!mounted) return;

    if (ref.read(remoteConfigProvider).requiresUpdate(appVersion)) {
      context.go(Routes.updateRequired);
      return;
    }

    final state = ref.read(authProvider);
    if (state.isAuthenticated) {
      final user = state.user;
      if (user != null && !user.hasRole) {
        context.go(Routes.roleSelect);
      } else if (user != null && user.name.isEmpty) {
        context.go(Routes.profileSetup);
      } else {
        context.go(Routes.home);
      }
    } else if (state.error == null) {
      context.go(Routes.phone);
    }
    // Иначе сервер недоступен, а вход сохранён — остаёмся здесь с «Повторить».
  }

  @override
  Widget build(BuildContext context) {
    final auth = ref.watch(authProvider);
    return Scaffold(
      body: !auth.isLoading && auth.error != null
          ? ErrorView(message: auth.error, onRetry: _init)
          // Тот же значок, что на системном экране запуска, на том же месте.
          : AnnotatedRegion(
              value: _launchBars(context),
              child: Center(
                child: Transform.translate(
                  offset: toLaunchIconCenter(context),
                  child: const LaunchLogo(),
                ),
              ),
            ),
    );
  }
}

/// Прозрачная строка состояния, как на системном экране запуска: без
/// серой подложки, которая иначе мелькает при старте.
SystemUiOverlayStyle _launchBars(BuildContext context) =>
    Theme.of(context).brightness == Brightness.dark
    ? SystemUiOverlayStyle.light.copyWith(statusBarColor: Colors.transparent)
    : SystemUiOverlayStyle.dark.copyWith(statusBarColor: Colors.transparent);
