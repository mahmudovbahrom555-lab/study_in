import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

/// Android 12+: система рисует экран запуска на весь экран (MainActivity).
/// Читается в main() до первого кадра, чтобы значок не сдвинулся после.
bool _fullScreenSplash = false;

Future<void> readLaunchScreen() async {
  if (kIsWeb || defaultTargetPlatform != TargetPlatform.android) return;
  try {
    _fullScreenSplash =
        await const MethodChannel(
          'mamu/launch',
        ).invokeMethod<bool>('fullScreenSplash') ??
        false;
  } on PlatformException {
    _fullScreenSplash = false;
  } on MissingPluginException {
    _fullScreenSplash = false;
  }
}

/// Сдвиг значка SplashPage в середину экрана. Android 12–14 рисует свой
/// экран запуска на весь экран, а окно приложения кончается над нижней
/// панелью — его середина выше (на эмуляторе Android 14 на 12dp). На
/// Android до 12 системный значок сам стоит в середине окна, на 15+ окно на
/// весь экран — сдвига нет.
Offset toLaunchIconCenter(BuildContext context) {
  if (!_fullScreenSplash) return Offset.zero;
  final view = View.of(context);
  final screen = view.display.size;
  final window = view.physicalSize;
  return Offset(
        (screen.width - window.width).clamp(0, double.infinity),
        (screen.height - window.height).clamp(0, double.infinity),
      ) /
      (2 * view.devicePixelRatio);
}
