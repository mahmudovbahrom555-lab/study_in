import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../../core/localization/l10n.dart';
import '../../domain/entities/class_insights.dart';
import '../providers/ai_insights_provider.dart';

/// Очки и серия дней ученика: всего опыта, серия, рекорд.
class GamificationCard extends StatelessWidget {
  const GamificationCard({super.key, required this.gamification});

  final Gamification gamification;

  @override
  Widget build(BuildContext context) {
    return Card(
      elevation: 0,
      color: Colors.deepPurple.withValues(alpha: 0.07),
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(12),
        side: BorderSide(color: Colors.deepPurple.withValues(alpha: 0.2)),
      ),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
        child: Row(
          mainAxisAlignment: MainAxisAlignment.spaceEvenly,
          children: [
            _Stat(
              icon: LucideIcons.zap,
              iconColor: Colors.amber,
              value: '${gamification.xpTotal} XP',
              label: context.l10n.totalXp,
            ),
            Container(
              width: 1,
              height: 36,
              color: Colors.deepPurple.withValues(alpha: 0.15),
            ),
            _Stat(
              icon: LucideIcons.flame,
              iconColor: Colors.orange,
              value: context.l10n.daysShort(gamification.streakDays),
              label: context.l10n.streak,
            ),
            Container(
              width: 1,
              height: 36,
              color: Colors.deepPurple.withValues(alpha: 0.15),
            ),
            _Stat(
              icon: LucideIcons.trophy,
              iconColor: Colors.deepPurple,
              value: context.l10n.daysShort(gamification.longestStreak),
              label: context.l10n.record,
            ),
          ],
        ),
      ),
    );
  }
}

class _Stat extends StatelessWidget {
  const _Stat({
    required this.icon,
    required this.iconColor,
    required this.value,
    required this.label,
  });

  final IconData icon;
  final Color iconColor;
  final String value;
  final String label;

  @override
  Widget build(BuildContext context) {
    return Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        Icon(icon, color: iconColor, size: 20),
        const SizedBox(height: 4),
        Text(
          value,
          style: const TextStyle(fontWeight: FontWeight.bold, fontSize: 13),
        ),
        Text(
          label,
          style: TextStyle(fontSize: 11, color: Colors.grey.shade600),
        ),
      ],
    );
  }
}

/// Серия дней в верхней панели ученика: 🔥 и число дней подряд; нажатие —
/// очки и рекорд.
class StreakChip extends ConsumerWidget {
  const StreakChip({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final g = ref.watch(gamificationProvider).valueOrNull;
    if (g == null) return const SizedBox.shrink();
    final active = g.xpToday > 0;
    return Semantics(
      container: true,
      identifier: 'streak.chip',
      child: Tooltip(
        message: context.l10n.streakTooltip,
        child: TextButton.icon(
          onPressed: () => _showDetails(context, g),
          icon: Icon(
            LucideIcons.flame,
            color: active ? Colors.orange : Colors.grey,
          ),
          label: Text('${g.streakDays}'),
          style: TextButton.styleFrom(minimumSize: const Size(48, 48)),
        ),
      ),
    );
  }

  void _showDetails(BuildContext context, Gamification g) {
    showModalBottomSheet<void>(
      context: context,
      showDragHandle: true,
      builder: (ctx) => SafeArea(
        child: Padding(
          padding: const EdgeInsets.fromLTRB(16, 0, 16, 16),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              GamificationCard(gamification: g),
              const SizedBox(height: 12),
              Text(
                g.xpToday > 0
                    ? ctx.l10n.xpToday(g.xpToday)
                    : ctx.l10n.streakHint,
                textAlign: TextAlign.center,
              ),
            ],
          ),
        ),
      ),
    );
  }
}
