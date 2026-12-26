import 'package:flutter/foundation.dart';
import 'package:package_info_plus/package_info_plus.dart';

/// Что за приложение пришло на сервер: версия и откуда установлено —
/// «MaMuLearn/1.0.9+13 android play». Уходит при входе и при обновлении
/// сессии (device_info): так видно, сколько людей на какой версии и сколько
/// поставили APK с сайта, а не из Play. Ничего личного в строке нет.
String appClientInfo = 'MaMuLearn';

String clientInfoFrom(
  PackageInfo info, {
  required bool isWeb,
  required TargetPlatform platform,
}) {
  final version = 'MaMuLearn/${info.version}+${info.buildNumber}';
  if (isWeb) return '$version web';
  return '$version ${platform.name} ${installSource(info.installerStore)}';
}

/// play — Google Play; site — APK из браузера (или adb); иначе — магазин как есть.
String installSource(String? installer) => switch (installer) {
  'com.android.vending' => 'play',
  null ||
  '' ||
  'com.google.android.packageinstaller' ||
  'com.android.packageinstaller' => 'site',
  final other => other.length > 40 ? other.substring(0, 40) : other,
};
