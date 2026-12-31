import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';
import 'package:share_plus/share_plus.dart';

import '../../../live/presentation/live_banner.dart';
import '../../../../core/config/app_config.dart';
import '../../../../core/remote_config/remote_config.dart';
import '../../../../core/remote_config/remote_config_provider.dart';
import '../../../../core/router/routes.dart';
import '../../../courses/presentation/pages/courses_page.dart';
import '../../../dictionary/presentation/pages/dictionary_report_page.dart';
import '../../../flashcards/presentation/pages/decks_page.dart';
import '../../../auth/presentation/providers/auth_provider.dart';
import '../../domain/entities/group.dart';
import '../providers/groups_provider.dart';
import '../widgets/group_form_sheet.dart';
import '../widgets/group_qr_dialog.dart';
import '../widgets/join_requests_section.dart';
import '../widgets/schedule_card.dart';
import '../widgets/member_tile.dart';
import '../../../../core/widgets/error_view.dart';
import '../../../../core/localization/l10n.dart';
import '../../../complaints/report_sheet.dart';

class GroupDetailPage extends ConsumerStatefulWidget {
  const GroupDetailPage({super.key, required this.groupId});

  final String groupId;

  @override
  ConsumerState<GroupDetailPage> createState() => _GroupDetailPageState();
}

class _GroupDetailPageState extends ConsumerState<GroupDetailPage> {
  /// Список групп проверен после открытия: группы в нём нет — удалили из
  /// неё или её больше нет, а не «ещё грузится».
  bool _checked = false;

  @override
  void initState() {
    super.initState();
    // По уведомлению или ссылке — группы может не быть в загруженном списке
    // (вступил с другого устройства, удалили из группы): был вечный индикатор.
    final known = ref
        .read(groupsProvider)
        .groups
        .any((g) => g.id == widget.groupId);
    if (known) {
      _checked = true;
    } else {
      Future.microtask(() async {
        await ref.read(groupsProvider.notifier).load();
        if (mounted) setState(() => _checked = true);
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final groupsState = ref.watch(groupsProvider);
    final group = groupsState.groups
        .where((g) => g.id == widget.groupId)
        .firstOrNull;
    final membersAsync = ref.watch(membersProvider(widget.groupId));
    final authState = ref.watch(authProvider);
    final isOwner = ref.watch(isGroupOwnerProvider(widget.groupId));

    if (group == null) {
      return Scaffold(
        appBar: AppBar(),
        body: Center(
          child: _checked && !groupsState.isLoading
              ? Padding(
                  padding: const EdgeInsets.all(24),
                  child: Text(
                    groupsState.error ?? context.l10n.errNotFound,
                    textAlign: TextAlign.center,
                  ),
                )
              : const CircularProgressIndicator(),
        ),
      );
    }

    return Scaffold(
      appBar: AppBar(
        title: Text(group.name),
        actions: [
          if (isOwner)
            PopupMenuButton<String>(
              icon: const Icon(LucideIcons.ellipsisVertical),
              onSelected: (v) => _onMenuSelected(context, v, group),
              itemBuilder: (_) => [
                PopupMenuItem(value: 'edit', child: Text(context.l10n.edit)),
                PopupMenuItem(
                  value: 'archive',
                  child: Text(
                    group.isArchived
                        ? context.l10n.unarchive
                        : context.l10n.archive,
                  ),
                ),
                PopupMenuItem(
                  value: 'delete',
                  child: Text(
                    context.l10n.delete,
                    style: TextStyle(
                      color: Theme.of(context).colorScheme.error,
                    ),
                  ),
                ),
              ],
            ),
          // Не владельцу — привычное меню ⋮: значок-флажок без подписи
          // не находили (владельцы, 2026-12-01).
          if (!isOwner)
            PopupMenuButton<String>(
              icon: const Icon(LucideIcons.ellipsisVertical),
              onSelected: (v) {
                if (v == 'report') {
                  showReportSheet(
                    context,
                    ref,
                    target: ReportTarget.group,
                    targetId: group.id,
                  );
                }
                if (v == 'leave') _confirmLeave(context, group);
              },
              itemBuilder: (_) => [
                PopupMenuItem(
                  value: 'report',
                  child: Text(context.l10n.reportGroup),
                ),
                PopupMenuItem(
                  value: 'leave',
                  child: Text(
                    context.l10n.leave,
                    style: TextStyle(
                      color: Theme.of(context).colorScheme.error,
                    ),
                  ),
                ),
              ],
            ),
        ],
      ),
      // Вся страница прокручивается: шапка группы (описание, расписание,
      // плитки) на узком экране выше самого экрана — раньше прокручивался
      // только список участников, и шапка обрезалась (Redmi, 2026-12-09).
      body: ListView(
        children: [
          // Живой тест на уроке: ученику — «войти», когда репетитор начал.
          if (!isOwner &&
              ref.watch(remoteConfigProvider).isEnabled(Feature.liveQuiz))
            LiveBanner(groupId: widget.groupId),
          _GroupInfoCard(group: group, isOwner: isOwner),
          ScheduleCard(group: group, isOwner: isOwner),
          const Divider(height: 1),
          _QuickActions(groupId: widget.groupId, isOwner: isOwner),
          const Divider(height: 1),
          if (isOwner) JoinRequestsSection(groupId: widget.groupId),
          Padding(
            padding: const EdgeInsets.fromLTRB(16, 12, 16, 4),
            child: Text(
              context.l10n.members,
              style: Theme.of(context).textTheme.titleMedium,
            ),
          ),
          ...membersAsync.when(
            loading: () => const [
              Padding(
                padding: EdgeInsets.all(24),
                child: Center(child: CircularProgressIndicator()),
              ),
            ],
            error: (e, _) => [
              ErrorView(
                error: e,
                onRetry: () => ref.invalidate(membersProvider(widget.groupId)),
              ),
            ],
            data: (members) => members.isEmpty
                ? [
                    Padding(
                      padding: const EdgeInsets.all(24),
                      child: Center(child: Text(context.l10n.noMembers)),
                    ),
                  ]
                : [
                    for (final m in members)
                      MemberTile(
                        member: m,
                        isOwner: isOwner,
                        onRemove: isOwner
                            ? () => _confirmRemove(context, m)
                            : null,
                        onReport: isOwner || m.studentId == authState.user?.id
                            ? null
                            : () => showReportSheet(
                                context,
                                ref,
                                target: ReportTarget.user,
                                targetId: m.studentId,
                              ),
                        onPaymentTap: isOwner
                            ? (status) => ref
                                  .read(
                                    membersProvider(widget.groupId).notifier,
                                  )
                                  .updatePayment(m.studentId, status)
                            : null,
                        onPackage: isOwner
                            ? (n) => ref
                                  .read(
                                    membersProvider(widget.groupId).notifier,
                                  )
                                  .setPackage(m.studentId, n)
                            : null,
                      ),
                  ],
          ),
          const SizedBox(height: 24),
        ],
      ),
    );
  }

  void _onMenuSelected(BuildContext context, String value, Group group) {
    switch (value) {
      case 'edit':
        showModalBottomSheet<void>(
          context: context,
          isScrollControlled: true,
          useSafeArea: true,
          builder: (_) => GroupFormSheet(group: group),
        );
      case 'archive':
        ref.read(groupsProvider.notifier).archiveGroup(group.id);
      case 'delete':
        _confirmDelete(context, group);
    }
  }

  Future<void> _confirmDelete(BuildContext context, Group group) async {
    final ok = await showDialog<bool>(
      context: context,
      builder: (_) => AlertDialog(
        title: Text(context.l10n.deleteGroupQ),
        content: Text(context.l10n.groupWillBeDeleted(group.name)),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context, false),
            child: Text(context.l10n.cancel),
          ),
          TextButton(
            onPressed: () => Navigator.pop(context, true),
            child: Text(
              context.l10n.delete,
              style: const TextStyle(color: Colors.red),
            ),
          ),
        ],
      ),
    );
    if (ok == true && context.mounted) {
      await ref.read(groupsProvider.notifier).deleteGroup(group.id);
      if (context.mounted) Navigator.of(context).pop();
    }
  }

  Future<void> _confirmLeave(BuildContext context, Group group) async {
    final ok = await showDialog<bool>(
      context: context,
      builder: (_) => AlertDialog(
        title: Text(context.l10n.leaveGroupQ),
        content: Text(context.l10n.youWillLeave(group.name)),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context, false),
            child: Text(context.l10n.cancel),
          ),
          TextButton(
            onPressed: () => Navigator.pop(context, true),
            child: Text(context.l10n.leave),
          ),
        ],
      ),
    );
    if (ok == true && context.mounted) {
      final groups = ref.read(groupsProvider.notifier);
      await ref.read(groupsRepositoryProvider).leaveGroup(group.id);
      if (!context.mounted) return;
      await groups.load();
      if (context.mounted) Navigator.of(context).pop();
    }
  }

  Future<void> _confirmRemove(BuildContext context, GroupMember member) async {
    final ok = await showDialog<bool>(
      context: context,
      builder: (_) => AlertDialog(
        title: Text(context.l10n.removeMemberQ),
        content: Text(context.l10n.memberWillBeRemoved(member.name)),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context, false),
            child: Text(context.l10n.cancel),
          ),
          TextButton(
            onPressed: () => Navigator.pop(context, true),
            child: Text(
              context.l10n.delete,
              style: const TextStyle(color: Colors.red),
            ),
          ),
        ],
      ),
    );
    if (ok == true) {
      await ref
          .read(membersProvider(widget.groupId).notifier)
          .removeMember(member.studentId);
    }
  }
}

// ─── Quick action buttons ─────────────────────────────────────────────────────

class _QuickActions extends ConsumerWidget {
  const _QuickActions({required this.groupId, required this.isOwner});

  final String groupId;
  final bool isOwner;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final config = ref.watch(remoteConfigProvider);
    final role = isOwner ? 'teacher' : 'student';
    // Порядок — по частоте: посещаемость и ДЗ отмечают каждое занятие.
    final tiles = [
      _ActionTile(
        icon: LucideIcons.calendarCheck,
        label: context.l10n.attendance,
        onTap: () =>
            context.push('${Routes.groupAttendance(groupId)}?role=$role'),
      ),
      _ActionTile(
        icon: LucideIcons.fileCheck,
        id: 'group.assignments',
        label: context.l10n.tabAssignments,
        onTap: () => context.push(Routes.groupAssignments(groupId)),
      ),
      if (config.isEnabled(Feature.flashcards))
        _ActionTile(
          icon: LucideIcons.layers,
          id: 'group.decks',
          label: context.l10n.decksTitle,
          onTap: () => Navigator.of(context).push(
            MaterialPageRoute<void>(
              builder: (_) => DecksPage(groupId: groupId),
            ),
          ),
        ),
      if (isOwner && config.isEnabled(Feature.dictionary))
        _ActionTile(
          icon: LucideIcons.bookA,
          id: 'group.dictionary',
          label: context.l10n.dictionaryReportTitle,
          onTap: () => Navigator.of(context).push(
            MaterialPageRoute<void>(
              builder: (_) => DictionaryReportPage(groupId: groupId),
            ),
          ),
        ),
      if (config.isEnabled(Feature.courses))
        _ActionTile(
          icon: LucideIcons.graduationCap,
          id: 'group.courses',
          label: context.l10n.coursesTitle,
          onTap: () => Navigator.of(context).push(
            MaterialPageRoute<void>(
              builder: (_) => CoursesPage(groupId: groupId, isOwner: isOwner),
            ),
          ),
        ),
      _ActionTile(
        icon: LucideIcons.chartColumn,
        label: context.l10n.tabGrades,
        onTap: () => context.push('${Routes.groupGrades(groupId)}?role=$role'),
      ),
      _ActionTile(
        icon: LucideIcons.messageCircle,
        label: context.l10n.tabFeed,
        onTap: () => context.push(Routes.groupFeed(groupId)),
      ),
      if (isOwner && config.isEnabled(Feature.reports))
        _ActionTile(
          icon: LucideIcons.triangleAlert,
          label: context.l10n.tabRisks,
          onTap: () => context.push(Routes.ownerRisk),
        ),
    ];
    return Padding(
      padding: const EdgeInsets.all(16),
      child: LayoutBuilder(
        builder: (context, c) {
          const gap = 8.0;
          final width = (c.maxWidth - gap) / 2;
          return Wrap(
            spacing: gap,
            runSpacing: gap,
            children: [for (final t in tiles) SizedBox(width: width, child: t)],
          );
        },
      ),
    );
  }
}

class _ActionTile extends StatelessWidget {
  const _ActionTile({
    required this.icon,
    required this.label,
    required this.onTap,
    this.id,
  });

  final IconData icon;
  final String label;
  final VoidCallback onTap;

  /// Метка для сквозных тестов (docs/testing/e2e-plan.md).
  final String? id;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    // container: своя точка в дереве доступности, иначе метка сливается
    // с сеткой плиток и тест нажимает в её центр, мимо плитки.
    return Semantics(
      container: true,
      identifier: id,
      child: Card(
        margin: EdgeInsets.zero,
        clipBehavior: Clip.antiAlias,
        child: InkWell(
          onTap: onTap,
          child: Padding(
            padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 16),
            child: Row(
              children: [
                Icon(icon, size: 22, color: theme.colorScheme.primary),
                const SizedBox(width: 12),
                // Узкий экран (720 px): длинное слово «Посещаемость» не
                // обрезаем, а чуть уменьшаем.
                Expanded(
                  child: FittedBox(
                    fit: BoxFit.scaleDown,
                    alignment: Alignment.centerLeft,
                    child: Text(label, style: theme.textTheme.titleSmall),
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

// ─── Group info card ──────────────────────────────────────────────────────────

class _GroupInfoCard extends ConsumerWidget {
  const _GroupInfoCard({required this.group, required this.isOwner});

  final Group group;
  final bool isOwner;

  /// Открыть или закрыть группу прямо здесь: раньше переключатель был только
  /// в «Редактировать», и репетиторы не знали, почему поиск их не находит.
  void _setPublic(WidgetRef ref, bool isPublic) {
    final notifier = ref.read(groupsProvider.notifier);
    notifier.updateGroup(
      group.id,
      name: group.name,
      subject: group.subject ?? '',
      description: group.description ?? '',
      isPublic: isPublic,
    );
  }

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    // Ученику без предмета и описания показывать нечего — иначе пустая
    // полоса над разделами.
    if (!isOwner && group.subject == null && group.description == null) {
      return const SizedBox.shrink();
    }
    return Padding(
      padding: const EdgeInsets.all(16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          if (group.subject != null) ...[
            Text(
              group.subject!,
              style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                color: Theme.of(context).colorScheme.primary,
              ),
            ),
            const SizedBox(height: 4),
          ],
          if (group.description != null) ...[
            Text(group.description!),
            const SizedBox(height: 8),
          ],
          // Приглашение нужно редко, а страница открывается каждый день —
          // поэтому оно в одной кнопке, а не на половину экрана.
          if (isOwner)
            OutlinedButton.icon(
              icon: const Icon(LucideIcons.userPlus, size: 18),
              label: Text(context.l10n.inviteStudents),
              onPressed: () => _openInvite(context, ref),
            ),
        ],
      ),
    );
  }

  void _openInvite(BuildContext context, WidgetRef ref) {
    var isPublic = group.isPublic;
    showModalBottomSheet<void>(
      context: context,
      showDragHandle: true,
      // На маленьком телефоне (360×640) окно не помещалось на 124 px и низ
      // обрезался: высота по содержимому, при нехватке — прокрутка.
      isScrollControlled: true,
      useSafeArea: true,
      builder: (context) => SingleChildScrollView(
        padding: const EdgeInsets.fromLTRB(16, 0, 16, 24),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              context.l10n.inviteStudents,
              style: Theme.of(context).textTheme.titleLarge,
            ),
            const SizedBox(height: 12),
            // Главное — переслать ссылку туда, где репетитор общается с
            // учениками: системный выбор (Telegram, WhatsApp, Instagram,
            // WeChat…). Кнопка «в Telegram» не работала у тех, у кого его нет.
            // В браузере выбора обычно нет (компьютер) — ссылка копируется.
            Semantics(
              container: true,
              identifier: 'invite.share',
              child: FilledButton.icon(
                icon: const Icon(
                  kIsWeb ? LucideIcons.link : LucideIcons.share2,
                  size: 18,
                ),
                label: Text(
                  kIsWeb
                      ? context.l10n.inviteCopyLink
                      : context.l10n.inviteShareLink,
                ),
                onPressed: () => kIsWeb ? _copyLink(context) : _share(context),
              ),
            ),
            const SizedBox(height: 8),
            // Wrap, а не Row: на узком экране кнопка ссылки уходит на 2-ю строку.
            Wrap(
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                Text(
                  context.l10n.inviteCode(group.inviteCode),
                  style: const TextStyle(fontWeight: FontWeight.w600),
                ),
                // Подписаны все три: значок «копировать» без подписи путали
                // со ссылкой (владельцы, 2026-12-01).
                TextButton.icon(
                  icon: const Icon(LucideIcons.copy, size: 18),
                  label: Text(context.l10n.inviteCopyCode),
                  onPressed: () async {
                    await Clipboard.setData(
                      ClipboardData(text: group.inviteCode),
                    );
                    if (!context.mounted) return;
                    ScaffoldMessenger.of(context).showSnackBar(
                      SnackBar(content: Text(context.l10n.copied)),
                    );
                  },
                ),
                if (!kIsWeb)
                  TextButton.icon(
                    icon: const Icon(LucideIcons.link, size: 18),
                    label: Text(context.l10n.inviteCopyLink),
                    onPressed: () => _copyLink(context),
                  ),
                TextButton.icon(
                  icon: const Icon(LucideIcons.qrCode, size: 18),
                  label: Text(context.l10n.groupQr),
                  onPressed: () => showDialog<void>(
                    context: context,
                    builder: (_) => GroupQrDialog(group: group),
                  ),
                ),
              ],
            ),
            // Настройка, а не действие — внизу, после «отправить».
            const Divider(height: 24),
            StatefulBuilder(
              builder: (context, setLocal) => SwitchListTile(
                contentPadding: EdgeInsets.zero,
                title: Text(context.l10n.groupPublic),
                subtitle: Text(
                  isPublic
                      ? context.l10n.groupVisibleInSearch
                      : context.l10n.groupHiddenFromSearch,
                ),
                value: isPublic,
                onChanged: (v) {
                  setLocal(() => isPublic = v);
                  _setPublic(ref, v);
                },
              ),
            ),
          ],
        ),
      ),
    );
  }

  Future<void> _share(BuildContext context) => SharePlus.instance.share(
    ShareParams(
      text:
          '${context.l10n.inviteShareText(group.name)}\n'
          '${AppConfig.joinLink(group.inviteCode)}',
      subject: context.l10n.inviteShareText(group.name),
    ),
  );

  Future<void> _copyLink(BuildContext context) async {
    final link = AppConfig.joinLink(group.inviteCode);
    await Clipboard.setData(ClipboardData(text: link));
    if (!context.mounted) return;
    final text = context.l10n.joinLinkCopied;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(text)));
  }
}
