import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../core/localization/l10n.dart';
import '../../../core/realtime/realtime_client.dart';
import '../data/live_api.dart';
import 'live_play_page.dart';

/// Плашка «Идёт живой тест — войти» на странице группы у ученика. Появляется
/// по событию о начале игры, а если оно пропущено — при открытии группы.
class LiveBanner extends ConsumerWidget {
  const LiveBanner({super.key, required this.groupId});

  final String groupId;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    ref.listen(realtimeEventsProvider, (_, next) {
      final e = next.valueOrNull;
      if (e != null &&
          e.groupId == groupId &&
          (e.type == 'live.started' || e.type == 'live.ended')) {
        ref.invalidate(liveActiveProvider(groupId));
      }
    });
    final active = ref.watch(liveActiveProvider(groupId)).valueOrNull;
    if (active == null) return const SizedBox.shrink();
    final theme = Theme.of(context);
    return Card(
      color: theme.colorScheme.primaryContainer,
      child: ListTile(
        leading: const Icon(LucideIcons.zap),
        title: Text(context.l10n.liveRunning),
        trailing: Semantics(
          container: true,
          identifier: 'live.join',
          child: FilledButton(
            onPressed: () => Navigator.of(context).push(
              MaterialPageRoute<void>(
                builder: (_) => LivePlayPage(sessionId: active.id),
              ),
            ),
            child: Text(context.l10n.liveJoin),
          ),
        ),
      ),
    );
  }
}
