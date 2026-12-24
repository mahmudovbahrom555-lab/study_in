import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../../auth/presentation/providers/auth_provider.dart';
import '../../../auth/presentation/pages/child_picker_page.dart';
import '../../../../core/remote_config/remote_config.dart';
import '../../../../core/remote_config/remote_config_provider.dart';
import '../../../attendance/presentation/pages/attendance_page.dart';
import '../widgets/child_summary_lines.dart';
import 'child_assignments_page.dart';
import '../../../grades/presentation/pages/grades_page.dart';
import '../../../reports/presentation/pages/parent_roi_page.dart';
import '../../domain/entities/parent_link.dart';
import '../../../groups/presentation/providers/groups_provider.dart';
import '../providers/parents_provider.dart';
import '../widgets/parent_consents_section.dart';
import '../../../../core/widgets/error_view.dart';
import '../../../../core/network/error_message.dart';
import '../../../../core/localization/l10n.dart';

class ParentsPage extends ConsumerStatefulWidget {
  const ParentsPage({super.key});

  @override
  ConsumerState<ParentsPage> createState() => _ParentsPageState();
}

class _ParentsPageState extends ConsumerState<ParentsPage> {
  @override
  void initState() {
    super.initState();
    Future.microtask(_reload);
  }

  Future<void> _reload() async {
    ref.invalidate(parentConsentsProvider);
    await ref.read(childrenProvider.notifier).load();
  }

  @override
  Widget build(BuildContext context) {
    final state = ref.watch(childrenProvider);
    return Scaffold(
      appBar: AppBar(title: Text(context.l10n.myChildren)),
      // Два пути: создать аккаунт ребёнку (младше 13, без своего телефона)
      // или привязать готовый аккаунт по коду ребёнка.
      floatingActionButton: FloatingActionButton.extended(
        icon: const Icon(LucideIcons.userPlus),
        label: Text(context.l10n.add),
        onPressed: () => showModalBottomSheet<void>(
          context: context,
          builder: (ctx) => SafeArea(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                ListTile(
                  leading: const Icon(LucideIcons.userPlus),
                  title: Text(context.l10n.createChildAccount),
                  subtitle: Text(context.l10n.createChildAccountHint),
                  onTap: () {
                    Navigator.pop(ctx);
                    _createChild();
                  },
                ),
                ListTile(
                  leading: const Icon(LucideIcons.link),
                  title: Text(context.l10n.linkByChildCode),
                  onTap: () {
                    Navigator.pop(ctx);
                    showLinkChildDialog(context, ref);
                  },
                ),
              ],
            ),
          ),
        ),
      ),
      body: Builder(
        builder: (_) {
          if (state.isLoading && state.children.isEmpty) {
            return const Center(child: CircularProgressIndicator());
          }
          if (state.error != null && state.children.isEmpty) {
            return ErrorView(message: state.error!, onRetry: _reload);
          }
          if (state.children.isEmpty) {
            return Center(child: Text(context.l10n.noChildren));
          }
          return RefreshIndicator(
            onRefresh: _reload,
            child: ListView.builder(
              padding: const EdgeInsets.all(12),
              // Первым — заявки детей, ждущие согласия.
              itemCount: state.children.length + 1,
              itemBuilder: (_, i) => i == 0
                  ? const ParentConsentsSection()
                  : _ChildCard(link: state.children[i - 1]),
            ),
          );
        },
      ),
    );
  }

  Future<void> _createChild() async {
    final name = await showDialog<String>(
      context: context,
      builder: (_) => const ChildNameDialog(),
    );
    if (name == null || !mounted) return;
    final messenger = ScaffoldMessenger.of(context);
    try {
      final child = await ref.read(authRepositoryProvider).createChild(name);
      await _reload();
      if (mounted) await showChildLoginCode(context, ref, child.id);
    } catch (e) {
      messenger.showSnackBar(SnackBar(content: Text(userErrorMessage(e))));
    }
  }
}

// ─── Child card ───────────────────────────────────────────────────────────────

class _ChildCard extends ConsumerWidget {
  const _ChildCard({required this.link});

  final ParentLink link;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    return Card(
      margin: const EdgeInsets.only(bottom: 8),
      child: ExpansionTile(
        leading: CircleAvatar(
          child: link.studentName.isEmpty
              ? const Icon(LucideIcons.user)
              : Text(link.studentName.substring(0, 1).toUpperCase()),
        ),
        title: Text(link.studentName.isEmpty ? '—' : link.studentName),
        // Главное без захода внутрь: урок, абонемент, пропуски, несданное.
        subtitle: ChildSummaryLines(studentId: link.studentId),
        // «Отвязать» — в меню: красная кнопка рядом с остальными нажималась
        // случайно (разбор 2026-12-10).
        trailing: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            PopupMenuButton<String>(
              icon: const Icon(LucideIcons.ellipsisVertical),
              onSelected: (_) => _confirmUnlink(context, ref),
              itemBuilder: (_) => [
                PopupMenuItem(
                  value: 'unlink',
                  child: ListTile(
                    leading: const Icon(LucideIcons.unlink, color: Colors.red),
                    title: Text(
                      context.l10n.unlink,
                      style: const TextStyle(color: Colors.red),
                    ),
                    contentPadding: EdgeInsets.zero,
                  ),
                ),
              ],
            ),
            const Icon(LucideIcons.chevronDown),
          ],
        ),
        children: [
          // Видимой кнопкой, не в «⋮»: на неё ссылается подсказка у ребёнка.
          Align(
            alignment: Alignment.centerLeft,
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 8),
              child: TextButton.icon(
                icon: const Icon(LucideIcons.smartphone, size: 18),
                label: Text(context.l10n.childDeviceSignIn),
                onPressed: () =>
                    showChildLoginCode(context, ref, link.studentId),
              ),
            ),
          ),
          _ChildGroupsSection(
            studentId: link.studentId,
            studentName: link.studentName,
          ),
        ],
      ),
    );
  }

  void _confirmUnlink(BuildContext context, WidgetRef ref) {
    showDialog<void>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(context.l10n.unlinkChildQ),
        content: Text(context.l10n.unlinkChildBody),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: Text(context.l10n.cancel),
          ),
          FilledButton(
            style: FilledButton.styleFrom(backgroundColor: Colors.red),
            onPressed: () {
              ref.read(childrenProvider.notifier).unlinkChild(link.studentId);
              Navigator.pop(ctx);
            },
            child: Text(context.l10n.unlink),
          ),
        ],
      ),
    );
  }
}

// ─── Child groups section ─────────────────────────────────────────────────────

class _ChildGroupsSection extends ConsumerWidget {
  const _ChildGroupsSection({
    required this.studentId,
    required this.studentName,
  });

  final String studentId;
  final String studentName;

  /// «Оценки · Бекзод» — родитель с несколькими детьми видит, чей это экран.
  String _title(String section) =>
      studentName.isEmpty ? section : '$section · $studentName';

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final groupsAsync = ref.watch(childGroupsProvider(studentId));
    // Контакт репетитора — из сводки, которую карточка ребёнка уже грузит.
    final summaries = {
      for (final s
          in ref.watch(childSummaryProvider(studentId)).valueOrNull ?? const [])
        s.groupId: s,
    };

    return groupsAsync.when(
      loading: () => const Padding(
        padding: EdgeInsets.all(16),
        child: Center(child: CircularProgressIndicator()),
      ),
      error: (e, _) => Padding(
        padding: const EdgeInsets.all(16),
        child: Text(context.l10n.groupsLoadFailed(userErrorMessage(e))),
      ),
      data: (groups) {
        if (groups.isEmpty) {
          return Padding(
            padding: const EdgeInsets.all(16),
            child: Text(context.l10n.noGroups),
          );
        }
        return Column(
          children: groups
              .map(
                (g) => ListTile(
                  contentPadding: const EdgeInsets.symmetric(horizontal: 24),
                  title: Text(
                    g.subject == null ? g.name : '${g.name} · ${g.subject}',
                  ),
                  subtitle: Wrap(
                    children: [
                      if (summaries[g.id]?.teacherName case final name?)
                        _TutorContact(
                          name: name,
                          phone: summaries[g.id]?.teacherPhone,
                        ),
                      TextButton.icon(
                        icon: const Icon(LucideIcons.fileText, size: 18),
                        label: Text(context.l10n.tabAssignments),
                        onPressed: () => Navigator.push<void>(
                          context,
                          MaterialPageRoute(
                            builder: (_) => ChildAssignmentsPage(
                              studentId: studentId,
                              groupId: g.id,
                              title: _title(context.l10n.tabAssignments),
                            ),
                          ),
                        ),
                      ),
                      TextButton.icon(
                        icon: const Icon(LucideIcons.chartColumn, size: 18),
                        label: Text(context.l10n.tabGrades),
                        onPressed: () => Navigator.push<void>(
                          context,
                          MaterialPageRoute(
                            // Родитель читает через свои эндпоинты (/parent/children/...).
                            builder: (_) => Consumer(
                              builder: (_, ref, __) {
                                final p = (studentId: studentId, groupId: g.id);
                                return GradeHistoryView(
                                  title: _title(context.l10n.tabGrades),
                                  grades: ref.watch(childGradesProvider(p)),
                                  onRetry: () =>
                                      ref.invalidate(childGradesProvider(p)),
                                );
                              },
                            ),
                          ),
                        ),
                      ),
                      TextButton.icon(
                        icon: const Icon(LucideIcons.calendarCheck, size: 18),
                        label: Text(context.l10n.attendance),
                        onPressed: () => Navigator.push<void>(
                          context,
                          MaterialPageRoute(
                            builder: (_) => Consumer(
                              builder: (_, ref, __) {
                                final p = (studentId: studentId, groupId: g.id);
                                return AttendanceHistoryView(
                                  title: _title(context.l10n.attendance),
                                  records: ref.watch(
                                    childAttendanceProvider(p),
                                  ),
                                  onRetry: () => ref.invalidate(
                                    childAttendanceProvider(p),
                                  ),
                                );
                              },
                            ),
                          ),
                        ),
                      ),
                      if (ref
                          .watch(remoteConfigProvider)
                          .isEnabled(Feature.reports))
                        TextButton.icon(
                          icon: const Icon(LucideIcons.chartColumn, size: 18),
                          label: const Text('ROI'),
                          onPressed: () => Navigator.push<void>(
                            context,
                            MaterialPageRoute(
                              builder: (_) => ParentRoiPage(
                                studentId: studentId,
                                groupId: g.id,
                                studentName: studentName,
                              ),
                            ),
                          ),
                        ),
                    ],
                  ),
                ),
              )
              .toList(),
        );
      },
    );
  }
}

/// Репетитор группы: имя и телефон — нажатие звонит.
class _TutorContact extends StatelessWidget {
  const _TutorContact({required this.name, this.phone});

  final String name;
  final String? phone;

  @override
  Widget build(BuildContext context) {
    final phone = this.phone;
    return SizedBox(
      width: double.infinity,
      child: Wrap(
        crossAxisAlignment: WrapCrossAlignment.center,
        children: [
          Text(context.l10n.tutorName(name)),
          if (phone != null)
            TextButton.icon(
              icon: const Icon(LucideIcons.phone, size: 18),
              label: Text(phone),
              onPressed: () => launchUrl(Uri(scheme: 'tel', path: phone)),
            ),
        ],
      ),
    );
  }
}

/// Код входа для устройства ребёнка: показываем крупно, действует 10 минут.
Future<void> showChildLoginCode(
  BuildContext context,
  WidgetRef ref,
  String childId,
) async {
  final l10n = context.l10n;
  final messenger = ScaffoldMessenger.of(context);
  try {
    final code = await ref.read(authRepositoryProvider).childLoginCode(childId);
    if (!context.mounted) return;
    final shown = '${code.code.substring(0, 4)}-${code.code.substring(4)}';
    await showDialog<void>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(l10n.childDeviceSignIn),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(l10n.childDeviceSignInHint),
            const SizedBox(height: 16),
            SelectableText(
              shown,
              style: Theme.of(ctx).textTheme.headlineMedium?.copyWith(
                fontWeight: FontWeight.bold,
                letterSpacing: 4,
              ),
            ),
          ],
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: Text(l10n.close),
          ),
        ],
      ),
    );
  } catch (e) {
    messenger.showSnackBar(SnackBar(content: Text(userErrorMessage(e))));
  }
}

/// «Привязать ребёнка» по его коду — со страницы «Дети» и со страницы записи
/// в группу, когда детей ещё нет.
void showLinkChildDialog(BuildContext context, WidgetRef ref) {
  final ctrl = TextEditingController();
  final l10n = context.l10n;
  String? error;
  var busy = false;

  showDialog<void>(
    context: context,
    builder: (ctx) => StatefulBuilder(
      builder: (ctx, setDialogState) {
        Future<void> submit() async {
          final code = ctrl.text.trim();
          if (code.isEmpty || busy) return;
          setDialogState(() {
            busy = true;
            error = null;
          });
          final err = await ref
              .read(childrenProvider.notifier)
              .linkChildByCode(code);
          if (!ctx.mounted) return;
          if (err != null) {
            setDialogState(() {
              busy = false;
              error = err;
            });
            return;
          }
          Navigator.pop(ctx);
          ScaffoldMessenger.of(
            context,
          ).showSnackBar(SnackBar(content: Text(l10n.childLinked)));
        }

        return AlertDialog(
          title: Text(l10n.linkChild),
          content: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(l10n.childCodeHelp),
              const SizedBox(height: 12),
              TextField(
                controller: ctrl,
                autofocus: true,
                textCapitalization: TextCapitalization.characters,
                decoration: InputDecoration(
                  labelText: l10n.childCodeLabel,
                  hintText: l10n.childCodeHint,
                  errorText: error,
                ),
                onSubmitted: (_) => submit(),
              ),
            ],
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(ctx),
              child: Text(l10n.cancel),
            ),
            FilledButton(
              onPressed: busy ? null : submit,
              child: Text(l10n.linkAction),
            ),
          ],
        );
      },
    ),
  );
}
