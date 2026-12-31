import 'package:flutter/material.dart';

import '../../../../core/localization/l10n.dart';
import '../../../../core/localization/language_switcher.dart';

/// Нейтральный возрастной экран: без подсказки о пороге и без выбранного
/// заранее года, чтобы не подталкивать ребёнка указать неверный возраст.
class AgeGate extends StatefulWidget {
  const AgeGate({super.key, required this.onSelected});

  final ValueChanged<int> onSelected;

  @override
  State<AgeGate> createState() => _AgeGateState();
}

class _AgeGateState extends State<AgeGate> {
  /// Десятилетие (1990 — 1990–1999) или [_earlier]; год — внутри него.
  int? _decade;
  int? _year;

  static const _earlier = -1;
  static const _oldestDecade = 1960;

  List<int> _years(int thisYear) => _decade == _earlier
      ? [for (var y = _oldestDecade - 1; y >= thisYear - 100; y--) y]
      : [for (var y = _decade!; y < _decade! + 10 && y <= thisYear; y++) y];

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final l10n = context.l10n;
    final thisYear = DateTime.now().year;
    final decades = [
      for (var d = thisYear - thisYear % 10; d >= _oldestDecade; d -= 10) d,
    ];

    // Кнопка закреплена внизу: на маленьком экране список лет уводил её
    // за край, и после выбора года казалось, что ничего не произошло.
    return Column(
      children: [
        Expanded(
          child: SingleChildScrollView(
            padding: const EdgeInsets.fromLTRB(24, 24, 24, 16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const Align(
                  alignment: Alignment.centerRight,
                  child: LanguageSwitcher(),
                ),
                const SizedBox(height: 16),
                Text(
                  l10n.ageGateTitle,
                  style: theme.textTheme.headlineMedium?.copyWith(
                    fontWeight: FontWeight.bold,
                  ),
                ),
                const SizedBox(height: 8),
                Text(
                  l10n.ageGateHint,
                  style: theme.textTheme.bodyMedium?.copyWith(
                    color: Colors.grey,
                  ),
                ),
                const SizedBox(height: 32),
                Text(l10n.ageGateYear, style: theme.textTheme.titleSmall),
                const SizedBox(height: 8),
                // Два касания — десятилетие, потом год — вместо списка на 100 лет:
                // взрослому не листать от текущего года вниз. Ничего не выбрано
                // заранее (правила Play для семей).
                // identifier — метка для сквозных тестов (docs/testing/e2e-plan.md).
                Semantics(
                  container: true,
                  identifier: 'auth.year',
                  child: Wrap(
                    spacing: 8,
                    runSpacing: 8,
                    children: [
                      for (final d in [...decades, _earlier])
                        Semantics(
                          container: true,
                          identifier:
                              'auth.decade.${d == _earlier ? 'earlier' : d}',
                          child: ChoiceChip(
                            label: Text(
                              d == _earlier
                                  ? l10n.ageGateEarlier
                                  : l10n.ageGateDecade(d),
                            ),
                            selected: _decade == d,
                            onSelected: (_) => setState(() {
                              _decade = d;
                              _year = null;
                            }),
                          ),
                        ),
                    ],
                  ),
                ),
                if (_decade != null) ...[
                  const SizedBox(height: 20),
                  Wrap(
                    spacing: 8,
                    runSpacing: 8,
                    children: [
                      for (final y in _years(thisYear))
                        ChoiceChip(
                          label: Text('$y'),
                          selected: _year == y,
                          onSelected: (_) => setState(() => _year = y),
                        ),
                    ],
                  ),
                ],
              ],
            ),
          ),
        ),
        Padding(
          padding: const EdgeInsets.fromLTRB(24, 8, 24, 24),
          child: SizedBox(
            width: double.infinity,
            height: 52,
            child: Semantics(
              container: true,
              identifier: 'auth.yearContinue',
              child: ElevatedButton(
                onPressed: _year == null
                    ? null
                    : () => widget.onSelected(_year!),
                child: Text(l10n.continueAction),
              ),
            ),
          ),
        ),
      ],
    );
  }
}
