// Адаптер HTTP под платформу: в приложении — свой (держит соединение дольше),
// в браузере — стандартный (соединениями управляет сам браузер).
export 'http_adapter_io.dart'
    if (dart.library.js_interop) 'http_adapter_web.dart';
