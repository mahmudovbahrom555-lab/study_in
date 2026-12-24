import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../../auth/presentation/providers/auth_provider.dart';
import '../../domain/entities/notification.dart';
import '../notification_target.dart';
import '../providers/notifications_provider.dart';
import '../../../../core/localization/l10n.dart';

class NotificationsPage extends ConsumerStatefulWidget {
  const NotificationsPage({super.key});

  @override
  ConsumerState<NotificationsPage> createState() => _NotificationsPageState();
}

class _NotificationsPageState extends ConsumerState<NotificationsPage> {
  @override
  void initState() {
    super.initState();
    Future.microtask(() => ref.read(notificationsProvider.notifier).load());
  }

  @override
  Widget build(BuildContext context) {
    final state = ref.watch(notificationsProvider);

    return Scaffold(
      appBar: AppBar(
        title: Text(context.l10n.notifications),
        actions: [
          if (state.unreadCount > 0)
            TextButton(
              onPressed: () =>
                  ref.read(notificationsProvider.notifier).markAllRead(),
              child: Text(context.l10n.readAll),
            ),
        ],
      ),
      body: _buildBody(state),
    );
  }

  Widget _buildBody(NotificationsState state) {
    if (state.isLoading && state.notifications.isEmpty) {
      return const Center(child: CircularProgressIndicator());
    }
    if (state.notifications.isEmpty) {
      return Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            const Icon(LucideIcons.bell, size: 64, color: Colors.grey),
            const SizedBox(height: 12),
            Text(
              context.l10n.noNotifications,
              style: const TextStyle(color: Colors.grey),
            ),
          ],
        ),
      );
    }

    return RefreshIndicator(
      onRefresh: () => ref.read(notificationsProvider.notifier).load(),
      child: ListView.separated(
        itemCount: state.notifications.length,
        separatorBuilder: (_, __) => const Divider(height: 1),
        itemBuilder: (context, i) {
          final n = state.notifications[i];
          return _NotificationTile(
            notification: n,
            onTap: () {
              if (!n.isRead) {
                ref.read(notificationsProvider.notifier).markRead(n.id);
              }
              // Онлайн-урок начался — сразу в Zoom/Meet, без захода в группу.
              final url = n.data['url'];
              if (n.type == 'lesson_started' && url is String) {
                launchUrl(Uri.parse(url), mode: LaunchMode.externalApplication);
                return;
              }
              final target = notificationTarget(
                n,
                role: ref.read(authProvider).user?.role,
              );
              if (target != null) context.push(target);
            },
          );
        },
      ),
    );
  }
}

class _NotificationTile extends StatelessWidget {
  const _NotificationTile({required this.notification, required this.onTap});

  final AppNotification notification;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return ListTile(
      tileColor: notification.isRead
          ? null
          : colorScheme.primaryContainer.withValues(alpha: 0.15),
      leading: CircleAvatar(
        backgroundColor: colorScheme.secondaryContainer,
        child: Icon(_iconForType(notification.type), size: 20),
      ),
      title: Text(
        notification.title,
        style: TextStyle(
          fontWeight: notification.isRead ? FontWeight.normal : FontWeight.bold,
        ),
      ),
      subtitle: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          // Итог недели — несколько цифр подряд: две строки его обрезают.
          Text(
            notification.body,
            maxLines: notification.type == 'weekly_digest' ? 5 : 2,
            overflow: TextOverflow.ellipsis,
          ),
          const SizedBox(height: 2),
          Text(
            _formatAge(context.l10n, notification.createdAt),
            style: const TextStyle(fontSize: 11, color: Colors.grey),
          ),
        ],
      ),
      isThreeLine: true,
      onTap: onTap,
    );
  }

  String _formatAge(AppLocalizations l10n, DateTime dt) {
    final diff = DateTime.now().difference(dt);
    if (diff.inMinutes < 1) return l10n.justNow;
    if (diff.inHours < 1) return l10n.minutesAgo(diff.inMinutes);
    if (diff.inDays < 1) return l10n.hoursAgo(diff.inHours);
    if (diff.inDays < 7) return l10n.daysAgo(diff.inDays);
    return '${dt.day}.${dt.month.toString().padLeft(2, '0')}.${dt.year}';
  }

  IconData _iconForType(String? type) => switch (type) {
    'new_assignment' => LucideIcons.fileText,
    'homework_submitted' => LucideIcons.fileCheck,
    'homework_graded' => LucideIcons.chartColumn,
    'join_request' => LucideIcons.userPlus,
    'child_absent' || 'student_absent' => LucideIcons.userX,
    'student_late' => LucideIcons.clock,
    'package_low' => LucideIcons.ticket,
    'lesson_soon' => LucideIcons.alarmClock,
    'lesson_started' => LucideIcons.video,
    'parent_consent' => LucideIcons.shieldCheck,
    'weekly_digest' => LucideIcons.calendarRange,
    _ => LucideIcons.bell,
  };
}
