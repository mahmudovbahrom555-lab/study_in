package uz.mamulearn.app

import android.os.Build
import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodChannel

class MainActivity : FlutterActivity() {
    override fun configureFlutterEngine(flutterEngine: FlutterEngine) {
        super.configureFlutterEngine(flutterEngine)
        // Android 12+ рисует экран запуска на весь экран, старые — в окне над
        // панелью навигации: SplashPage ставит свой значок туда же
        // (lib/core/launch_screen.dart).
        MethodChannel(flutterEngine.dartExecutor.binaryMessenger, "mamu/launch")
            .setMethodCallHandler { call, result ->
                if (call.method == "fullScreenSplash") {
                    result.success(Build.VERSION.SDK_INT >= Build.VERSION_CODES.S)
                } else {
                    result.notImplemented()
                }
            }
    }
}
