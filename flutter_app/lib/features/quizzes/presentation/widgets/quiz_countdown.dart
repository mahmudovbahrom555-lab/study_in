import 'dart:async';

import 'package:flutter/material.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../../core/localization/l10n.dart';

/// Обратный отсчёт попытки в верхней панели. Отсчитывает от остатка, который
/// прислал сервер, по монотонным часам (Stopwatch): перевод часов на телефоне
/// и сворачивание приложения на него не влияют. В последнюю минуту — красный;
/// на нуле один раз вызывает [onTimeUp].
class QuizCountdown extends StatefulWidget {
  const QuizCountdown({
    super.key,
    required this.seconds,
    required this.onTimeUp,
    @visibleForTesting this.elapsed,
  });

  final int seconds;
  final VoidCallback onTimeUp;

  /// Сколько прошло с открытия; null — монотонные часы. Подменяется в тестах:
  /// виртуальное время теста Stopwatch не двигает.
  final Duration Function()? elapsed;

  @override
  State<QuizCountdown> createState() => _QuizCountdownState();
}

class _QuizCountdownState extends State<QuizCountdown> {
  final _clock = Stopwatch()..start();
  Timer? _tick;
  bool _fired = false;

  int get _left =>
      widget.seconds - (widget.elapsed?.call() ?? _clock.elapsed).inSeconds;

  @override
  void initState() {
    super.initState();
    _tick = Timer.periodic(const Duration(seconds: 1), (_) {
      if (!mounted) return;
      setState(() {});
      if (_left <= 0) _timeUp();
    });
    // Попытка открыта, когда времени уже нет (сервер прислал 0).
    if (_left <= 0) {
      WidgetsBinding.instance.addPostFrameCallback((_) => _timeUp());
    }
  }

  void _timeUp() {
    if (_fired) return;
    _fired = true;
    _tick?.cancel();
    widget.onTimeUp();
  }

  @override
  void dispose() {
    _tick?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final left = _left.clamp(0, widget.seconds);
    final urgent = left <= 60;
    final color = urgent ? Theme.of(context).colorScheme.error : null;
    final text = '${left ~/ 60}:${(left % 60).toString().padLeft(2, '0')}';
    return Semantics(
      label: context.l10n.quizTimeLeft(text),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 12),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(LucideIcons.timer, size: 18, color: color),
            const SizedBox(width: 4),
            Text(
              text,
              style: TextStyle(
                color: color,
                fontWeight: urgent ? FontWeight.bold : FontWeight.w500,
                fontFeatures: const [FontFeature.tabularFigures()],
              ),
            ),
          ],
        ),
      ),
    );
  }
}
