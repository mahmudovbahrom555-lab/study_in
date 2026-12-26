import 'package:flutter/foundation.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/core/config/client_info.dart';
import 'package:package_info_plus/package_info_plus.dart';

PackageInfo _info(String? installer) => PackageInfo(
  appName: 'MaMu Learn',
  packageName: 'uz.mamulearn.app',
  version: '1.0.9',
  buildNumber: '13',
  installerStore: installer,
);

void main() {
  test('where the app came from', () {
    expect(installSource('com.android.vending'), 'play');
    expect(installSource(null), 'site'); // APK из браузера или adb
    expect(installSource('com.google.android.packageinstaller'), 'site');
    expect(installSource('com.huawei.appmarket'), 'com.huawei.appmarket');
  });

  test('one line: version, platform, source', () {
    expect(
      clientInfoFrom(
        _info('com.android.vending'),
        isWeb: false,
        platform: TargetPlatform.android,
      ),
      'MaMuLearn/1.0.9+13 android play',
    );
    expect(
      clientInfoFrom(
        _info(null),
        isWeb: true,
        platform: TargetPlatform.android,
      ),
      'MaMuLearn/1.0.9+13 web',
    );
  });
}
