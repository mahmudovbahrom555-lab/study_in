package uz.mamulearn.app

import android.app.NotificationChannel
import android.app.NotificationManager
import android.os.Build
import android.os.Bundle
import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodChannel

class MainActivity : FlutterActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        // Канал push (fcm/pusher.go шлёт в него): обычная важность — со звуком
        // телефона; громкость и выключение — в настройках у каждого.
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            getSystemService(NotificationManager::class.java)?.createNotificationChannel(
                NotificationChannel("mamu_default", "MaMu", NotificationManager.IMPORTANCE_DEFAULT),
            )
        }
    }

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
