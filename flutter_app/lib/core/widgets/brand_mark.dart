import 'dart:async';
import 'dart:math' as math;

import 'package:flutter/material.dart';

import '../localization/l10n.dart';
import '../theme/colors.dart';

/// Знак «Росток» — те же кривые, что в brand/logo/symbol.svg (сетка 64×64).
class BrandMark extends StatelessWidget {
  const BrandMark({super.key, this.size = 24, this.color = AppColors.primary});

  final double size;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return CustomPaint(size: Size.square(size), painter: _SproutPainter(color));
  }
}

class _SproutPainter extends CustomPainter {
  const _SproutPainter(this.color);

  final Color color;

  @override
  void paint(Canvas canvas, Size size) {
    canvas.scale(size.width / 64);
    _paintSprout(canvas, Paint()..color = color);
  }

  @override
  bool shouldRepaint(_SproutPainter old) => old.color != color;
}

/// Два листа ростка в сетке 64×64. [sway] (−1…1) качает листья вокруг их
/// оснований, как от ветра; левый, короткий, качается слабее — на [_lag].
void _paintSprout(Canvas canvas, Paint paint, {double sway = 0}) {
  void leaf(Offset base, double turns, Path path) {
    canvas
      ..save()
      ..translate(base.dx, base.dy)
      ..rotate(turns * _maxTilt)
      ..translate(-base.dx, -base.dy)
      ..drawPath(path, paint)
      ..restore();
  }

  leaf(
    const Offset(30, 56),
    sway,
    Path()
      ..moveTo(30, 56)
      ..cubicTo(30, 34, 40, 14, 58, 8)
      ..cubicTo(60, 30, 50, 50, 30, 56)
      ..close(),
  );
  leaf(
    const Offset(26, 56),
    sway * _lag,
    Path()
      ..moveTo(26, 56)
      ..cubicTo(10, 54, 4, 40, 6, 26)
      ..cubicTo(20, 30, 28, 42, 26, 56)
      ..close(),
  );
}

/// Наклон листа на краю качания: 6°.
const _maxTilt = 6 * math.pi / 180;
const _lag = 0.6;

/// Значок приложения (синий квадрат, белый росток) — тот же, что на
/// системном экране запуска Android/iOS и на сайте до загрузки: пока
/// приложение готовится, он стоит на месте без мигания. Если ждать дольше
/// [calmFor] (медленный интернет), листья начинают качаться — видно, что
/// идёт загрузка, а не зависло. Без анимации, если она выключена в системе.
class LaunchLogo extends StatefulWidget {
  const LaunchLogo({super.key, this.size = 96, this.calmFor = defaultCalm});

  /// Сторона значка; на экранах запуска — те же 96.
  final double size;
  final Duration calmFor;

  static const defaultCalm = Duration(milliseconds: 700);

  @override
  State<LaunchLogo> createState() => _LaunchLogoState();
}

class _LaunchLogoState extends State<LaunchLogo>
    with SingleTickerProviderStateMixin {
  late final _wind = AnimationController(
    vsync: this,
    duration: const Duration(milliseconds: 1600),
  );
  Timer? _calm;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_calm != null) return;
    if (MediaQuery.disableAnimationsOf(context)) return;
    _calm = Timer(widget.calmFor, _wind.repeat);
  }

  @override
  void dispose() {
    _calm?.cancel();
    _wind.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return Semantics(
      label: context.l10n.appName,
      excludeSemantics: true,
      child: AnimatedBuilder(
        animation: _wind,
        builder: (context, _) => CustomPaint(
          size: Size.square(widget.size),
          painter: _IconPainter(math.sin(_wind.value * 2 * math.pi)),
        ),
      ),
    );
  }
}

/// Как brand/app-icon/app-icon.svg (1024×1024), но со скруглёнными углами.
class _IconPainter extends CustomPainter {
  const _IconPainter(this.sway);

  final double sway;

  @override
  void paint(Canvas canvas, Size size) {
    canvas.scale(size.width / 1024);
    final square = RRect.fromRectAndRadius(
      const Rect.fromLTWH(0, 0, 1024, 1024),
      const Radius.circular(224),
    );
    canvas
      ..drawRRect(square, Paint()..color = AppColors.primary)
      ..clipRRect(square)
      ..translate(512, 512)
      ..scale(11.5)
      ..translate(-32.5, -32);
    _paintSprout(canvas, Paint()..color = Colors.white, sway: sway);
  }

  @override
  bool shouldRepaint(_IconPainter old) => old.sway != sway;
}

/// Логотип для шапки: знак + «MaMu Learn».
class BrandTitle extends StatelessWidget {
  const BrandTitle({super.key});

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final base = theme.textTheme.titleLarge;
    return Semantics(
      label: context.l10n.appName,
      header: true,
      excludeSemantics: true,
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          const BrandMark(size: 28),
          const SizedBox(width: 8),
          // На узком экране шапку делят серия ученика и кнопки — надпись
          // уменьшается, а не обрезается до «MaMu Lear».
          Flexible(
            child: FittedBox(
              fit: BoxFit.scaleDown,
              child: Text.rich(
                TextSpan(
                  children: [
                    TextSpan(
                      text: 'MaMu ',
                      style: base?.copyWith(fontWeight: FontWeight.w700),
                    ),
                    TextSpan(
                      text: 'Learn',
                      style: base?.copyWith(
                        fontWeight: FontWeight.w600,
                        color: theme.colorScheme.primary,
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}
