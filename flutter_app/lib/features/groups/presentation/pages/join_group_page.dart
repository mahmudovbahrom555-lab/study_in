import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../../core/localization/l10n.dart';
import '../../../../core/network/error_message.dart';
import '../../../../core/router/routes.dart';
import '../../../../core/widgets/user_avatar.dart';
import '../../../auth/presentation/providers/auth_provider.dart';
import '../../../parents/presentation/pages/parents_page.dart';
import '../../../parents/presentation/parent_code_card.dart';
import '../../../parents/presentation/providers/parents_provider.dart';
import '../../domain/entities/join_request.dart';
import '../providers/groups_provider.dart';
import '../../../complaints/report_sheet.dart';

/// Карточка группы по ссылке-приглашению: ученик отправляет заявку,
/// в группу он попадёт, когда репетитор её примет.
class JoinGroupPage extends ConsumerStatefulWidget {
  const JoinGroupPage({super.key, required this.code, this.fromSearch = false});

  final String code;

  /// Нашли поиском — заявка репетитору; иначе код от репетитора — сразу в группу.
  final bool fromSearch;

  @override
  ConsumerState<JoinGroupPage> createState() => _JoinGroupPageState();
}

class _JoinGroupPageState extends ConsumerState<JoinGroupPage> {
  bool _sending = false;
  JoinRequest? _sent;

  @override
  Widget build(BuildContext context) {
    final code = widget.code.trim().toUpperCase();
    final preview = ref.watch(groupPreviewProvider(code));
    final role = ref.watch(authProvider).user?.role;

    return Scaffold(
      appBar: AppBar(title: Text(context.l10n.joinGroupTitle)),
      body: preview.when(
        loading: () => const Center(child: CircularProgressIndicator()),
        error: (_, __) => _Message(text: context.l10n.joinLinkInvalid),
        data: (g) => ListView(
          padding: const EdgeInsets.all(24),
          children: [
            _PreviewCard(group: g),
            const SizedBox(height: 24),
            if (role == 'parent')
              _ParentEnroll(code: code, viaLink: !widget.fromSearch)
            else if (role != 'student')
              Text(context.l10n.joinOnlyStudents, textAlign: TextAlign.center)
            else if (_sent case final sent?) ...[
              Text(
                joinRequestSentText(context, sent),
                textAlign: TextAlign.center,
              ),
              // Ребёнку без привязанного родителя — код для родителя прямо
              // здесь (и ссылка), а не путь через настройки.
              if (sent.waitsForParent && !sent.hasParent) ...[
                const SizedBox(height: 16),
                const Card(
                  child: Padding(
                    padding: EdgeInsets.symmetric(vertical: 16),
                    child: ParentCodeCard(autoGenerate: true),
                  ),
                ),
              ],
            ] else
              FilledButton(
                onPressed: _sending ? null : () => _send(code),
                child: Text(
                  widget.fromSearch
                      ? context.l10n.sendJoinRequest
                      : context.l10n.joinGroupNow,
                ),
              ),
            const SizedBox(height: 12),
            TextButton(
              onPressed: () => context.go(Routes.home),
              child: Text(context.l10n.toMyGroups),
            ),
            TextButton.icon(
              icon: const Icon(LucideIcons.flag, size: 18),
              label: Text(context.l10n.reportGroup),
              onPressed: () => showReportSheet(
                context,
                ref,
                target: ReportTarget.group,
                targetId: g.id,
              ),
            ),
          ],
        ),
      ),
    );
  }

  Future<void> _send(String code) async {
    final messenger = ScaffoldMessenger.of(context);
    setState(() => _sending = true);
    try {
      final sent = await ref
          .read(groupsRepositoryProvider)
          .joinGroup(code, viaLink: !widget.fromSearch);
      ref.invalidate(myJoinRequestsProvider);
      if (!mounted) return;
      if (sent.joined) {
        // Вступил сразу (ссылка репетитора) — в группу, без ожидания.
        await ref.read(groupsProvider.notifier).load();
        if (!mounted) return;
        messenger.showSnackBar(
          SnackBar(content: Text(joinRequestSentText(context, sent))),
        );
        context.pushReplacement(Routes.group(sent.groupId));
        return;
      }
      setState(() => _sent = sent);
    } catch (e) {
      messenger.showSnackBar(SnackBar(content: Text(userErrorMessage(e))));
    } finally {
      if (mounted) setState(() => _sending = false);
    }
  }
}

/// Родитель записывает своих привязанных детей: заявка сразу у репетитора,
/// согласие родителя уже есть.
class _ParentEnroll extends ConsumerStatefulWidget {
  const _ParentEnroll({required this.code, required this.viaLink});

  final String code;
  final bool viaLink;

  @override
  ConsumerState<_ParentEnroll> createState() => _ParentEnrollState();
}

class _ParentEnrollState extends ConsumerState<_ParentEnroll> {
  final _sent = <String>{};
  final _joined = <String>{};
  String? _sending;

  @override
  void initState() {
    super.initState();
    Future.microtask(() => ref.read(childrenProvider.notifier).load());
  }

  Future<void> _enroll(String studentId) async {
    final messenger = ScaffoldMessenger.of(context);
    setState(() => _sending = studentId);
    try {
      final repo = ref.read(groupsRepositoryProvider);
      final r = await repo.enrollChild(
        widget.code,
        studentId,
        viaLink: widget.viaLink,
      );
      if (mounted) {
        setState(() => (r.joined ? _joined : _sent).add(studentId));
      }
    } catch (e) {
      messenger.showSnackBar(SnackBar(content: Text(userErrorMessage(e))));
    } finally {
      if (mounted) setState(() => _sending = null);
    }
  }

  @override
  Widget build(BuildContext context) {
    final state = ref.watch(childrenProvider);
    if (state.isLoading && state.children.isEmpty) {
      return const Center(child: CircularProgressIndicator());
    }
    // Детей ещё нет — сразу привязать, а не объяснять путь по меню.
    if (state.children.isEmpty) {
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(context.l10n.enrollNoChildren, textAlign: TextAlign.center),
          const SizedBox(height: 12),
          FilledButton.icon(
            icon: const Icon(LucideIcons.link, size: 18),
            label: Text(context.l10n.linkChild),
            onPressed: () => showLinkChildDialog(context, ref),
          ),
        ],
      );
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final c in state.children)
          Padding(
            padding: const EdgeInsets.only(bottom: 8),
            child: _joined.contains(c.studentId)
                ? Text(
                    context.l10n.enrollJoined(c.studentName),
                    textAlign: TextAlign.center,
                  )
                : _sent.contains(c.studentId)
                ? Text(
                    context.l10n.enrollSent(c.studentName),
                    textAlign: TextAlign.center,
                  )
                : FilledButton(
                    onPressed: _sending == null
                        ? () => _enroll(c.studentId)
                        : null,
                    child: Text(context.l10n.enrollChild(c.studentName)),
                  ),
          ),
      ],
    );
  }
}

class _PreviewCard extends StatelessWidget {
  const _PreviewCard({required this.group});

  final GroupPreview group;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(group.name, style: theme.textTheme.titleLarge),
            if (group.subject != null) ...[
              const SizedBox(height: 4),
              Text(
                group.subject!,
                style: TextStyle(color: theme.colorScheme.primary),
              ),
            ],
            if (group.description != null) ...[
              const SizedBox(height: 8),
              Text(group.description!),
            ],
            const SizedBox(height: 16),
            Row(
              children: [
                UserAvatar(
                  name: group.teacherName,
                  avatarUrl: group.teacherAvatarUrl,
                  avatarPreset: group.teacherAvatarPreset,
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: Text(context.l10n.groupTutor(group.teacherName)),
                ),
              ],
            ),
            const SizedBox(height: 8),
            Text(context.l10n.groupStudentsCount(group.memberCount)),
          ],
        ),
      ),
    );
  }
}

class _Message extends StatelessWidget {
  const _Message({required this.text});

  final String text;

  @override
  Widget build(BuildContext context) {
    return Center(
      child: Padding(
        padding: const EdgeInsets.all(32),
        child: Text(text, textAlign: TextAlign.center),
      ),
    );
  }
}

/// Что сказать ученику после заявки: ребёнку младше 13 — что ждём родителя,
/// а если родитель не привязан — как его позвать.
String joinRequestSentText(BuildContext context, JoinRequest r) {
  final l10n = context.l10n;
  if (r.joined) return l10n.joinedGroup(r.groupName);
  if (!r.waitsForParent) return l10n.joinRequestSent;
  return r.hasParent ? l10n.joinWaitsParent : l10n.joinNeedsParent;
}
