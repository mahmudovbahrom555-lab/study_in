/// Запрет перемотки вперёд в плеере урока: смотреть можно до того места,
/// куда ученик уже дошёл (с запасом в пару секунд на неточность плеера),
/// назад — как угодно. То же правило проверяет сервер.
class WatchGuard {
  WatchGuard({required int watchedSec}) : _reached = watchedSec.toDouble();

  /// Запас: плеер сообщает позицию с задержкой и скачками.
  static const slack = 2.0;

  double _reached;

  /// Дальше этой секунды ученик уже дошёл.
  int get reachedSec => _reached.floor();

  /// Позиция плеера: продвигает «дошёл до» при обычном просмотре; при
  /// скачке вперёд возвращает, куда вернуть плеер.
  double? onPosition(double sec) {
    if (sec > _reached + slack) return _reached;
    if (sec > _reached) _reached = sec;
    return null;
  }

  /// Сервер засчитал больше (например, с другого устройства).
  void serverWatched(int sec) {
    if (sec > _reached) _reached = sec.toDouble();
  }
}
