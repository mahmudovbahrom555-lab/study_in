import '../../../../core/push/push_service.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../ai/presentation/widgets/gamification_card.dart';
import '../../../dictionary/presentation/pages/dictionary_page.dart';
import '../../../../core/remote_config/remote_config.dart';
import '../../../../core/remote_config/remote_config_provider.dart';
import '../../../../core/router/routes.dart';
import '../../../../core/widgets/brand_mark.dart';
import '../../../../core/widgets/user_avatar.dart';
import '../../../auth/data/birth_year.dart';
import '../../../auth/presentation/privacy_update.dart';
import '../../../auth/presentation/providers/auth_provider.dart';
import '../../../groups/presentation/pages/groups_page.dart';
import '../../../groups/presentation/pending_join.dart';
import '../../../parents/presentation/parent_invite.dart';
import '../../../parents/presentation/providers/parents_provider.dart';
import '../../../notifications/presentation/providers/notifications_provider.dart';
import '../../../parents/presentation/pages/parents_page.dart';
import '../../../../core/localization/l10n.dart';

/// Вкладка главного экрана. Новая вкладка (чат, карта для родителя…) —
/// одна запись в [_tabs] с ролями, которым она видна.
class _HomeTab {
  const _HomeTab({
    required this.icon,
    required this.label,
    required this.page,
    this.roles,
    this.flag,
  });

  final IconData icon;
  final String Function(AppLocalizations) label;
  final Widget page;

  /// null — вкладка видна всем ролям.
  final Set<String>? roles;

  /// Флаг фичи (Feature), без которого вкладки нет; null — всегда.
  final String? flag;

  bool visible(String role, RemoteConfig config) =>
      (roles == null || roles!.contains(role)) &&
      (flag == null || config.isEnabled(flag!));
}

final _tabs = [
  // Родитель в группах не состоит: группы ребёнка он видит в «Детях».
  _HomeTab(
    icon: LucideIcons.users,
    label: (l10n) => l10n.navGroups,
    page: const GroupsPage(),
    roles: {'teacher', 'student'},
  ),
  _HomeTab(
    icon: LucideIcons.heartHandshake,
    label: (l10n) => l10n.navChildren,
    page: const ParentsPage(),
    roles: {'parent'},
  ),
  _HomeTab(
    icon: LucideIcons.bookA,
    label: (l10n) => l10n.navDictionary,
    page: const DictionaryPage(),
    roles: {'student'},
    flag: Feature.dictionary,
  ),
];

class HomeShell extends ConsumerStatefulWidget {
  const HomeShell({super.key});

  @override
  ConsumerState<HomeShell> createState() => _HomeShellState();
}

class _HomeShellState extends ConsumerState<HomeShell> {
  int _tab = 0;

  @override
  void initState() {
    super.initState();
    Future.microtask(() => ref.read(notificationsProvider.notifier).load());
    Future.microtask(() async {
      if (mounted) await askPrivacyUpdate(context, ref);
      // Разрешение на push — после окна о политике, не поверх него.
      if (mounted) await ref.read(pushServiceProvider).start();
    });
    final birthYear = ref.read(birthYearProvider);
    if (birthYear != null && isChildBirthYear(birthYear)) {
      Future.microtask(() => ref.read(authProvider.notifier).markChild());
    }
    final parentCode = pendingParentCode;
    if (parentCode != null) {
      pendingParentCode = null;
      Future.microtask(() => _linkInvitedParent(parentCode));
    }
    final code = pendingJoinCode;
    if (code != null) {
      pendingJoinCode = null;
      Future.microtask(() {
        if (mounted) context.push(Routes.joinGroup(code));
      });
    }
  }

  /// Родитель открыл ссылку ребёнка: привязываем и показываем «Дети» —
  /// там же ждут согласия заявки ребёнка в группы.
  Future<void> _linkInvitedParent(String code) async {
    final messenger = ScaffoldMessenger.of(context);
    final l10n = context.l10n;
    if (ref.read(authProvider).user?.role != 'parent') {
      final text = l10n.parentInviteForParents;
      messenger.showSnackBar(SnackBar(content: Text(text)));
      return;
    }
    final err = await ref.read(childrenProvider.notifier).linkChildByCode(code);
    messenger.showSnackBar(SnackBar(content: Text(err ?? l10n.childLinked)));
  }

  @override
  Widget build(BuildContext context) {
    final user = ref.watch(authProvider).user;
    final role = user?.role ?? 'student';
    final hasAvatar = user?.avatarUrl != null || user?.avatarPreset != null;
    final config = ref.watch(remoteConfigProvider);
    final tabs = [
      for (final t in _tabs)
        if (t.visible(role, config)) t,
    ];
    final index = _tab.clamp(0, tabs.length - 1);
    final unread = ref.watch(unreadCountProvider);

    // «Назад» на второй вкладке возвращает на первую, а не закрывает
    // приложение — как в других приложениях Android.
    return PopScope(
      canPop: index == 0,
      onPopInvokedWithResult: (didPop, _) {
        if (!didPop) setState(() => _tab = 0);
      },
      child: Scaffold(
        appBar: AppBar(
          title: const BrandTitle(),
          actions: [
            if (user?.role == 'student') const StreakChip(),
            IconButton(
              tooltip: unread > 0
                  ? context.l10n.notificationsUnread(unread)
                  : context.l10n.notifications,
              icon: Badge(
                isLabelVisible: unread > 0,
                label: Text('$unread'),
                child: const Icon(LucideIcons.bell),
              ),
              onPressed: () => context.push(Routes.notifications),
            ),
            IconButton(
              tooltip: context.l10n.account,
              // Свой аватар виден на каждом экране; без аватара — значок.
              icon: hasAvatar
                  ? UserAvatar(
                      name: user?.name ?? '',
                      avatarUrl: user?.avatarUrl,
                      avatarPreset: user?.avatarPreset,
                      radius: 14,
                    )
                  : const Icon(LucideIcons.circleUser),
              onPressed: () => context.push(Routes.account),
            ),
            const SizedBox(width: 4),
          ],
        ),
        body: IndexedStack(
          index: index,
          children: [for (final t in tabs) t.page],
        ),
        // Одна вкладка — нижняя панель не нужна.
        bottomNavigationBar: tabs.length > 1
            ? NavigationBar(
                selectedIndex: index,
                onDestinationSelected: (i) => setState(() => _tab = i),
                destinations: [
                  for (final t in tabs)
                    NavigationDestination(
                      icon: Icon(t.icon),
                      label: t.label(context.l10n),
                    ),
                ],
              )
            : null,
      ),
    );
  }
}
