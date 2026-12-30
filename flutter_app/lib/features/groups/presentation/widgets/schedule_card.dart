import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:intl/intl.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../../../core/localization/l10n.dart';
import '../../../../core/network/error_message.dart';
import '../../domain/entities/group.dart';
import '../../domain/entities/schedule_slot.dart';
import '../../domain/next_lesson.dart';
import '../providers/groups_provider.dart';

/// Короткое имя дня недели на языке интерфейса (1 — понедельник).
String weekdayShort(String locale, int weekday) =>
    DateFormat.E(locale).format(DateTime(2024, 1, weekday)); // 1.01.2024 — Пн

/// Расписание группы и «Войти на урок». Репетитор правит расписание,
/// остальные видят. Пустое расписание у ученика не занимает места.
class ScheduleCard extends ConsumerWidget {
  const ScheduleCard({super.key, required this.group, required this.isOwner});

  final Group group;
  final bool isOwner;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = context.l10n;
    final slots = ref.watch(scheduleProvider(group.id)).valueOrNull;
    final url = group.onlineUrl;
    final hasSlots = slots != null && slots.isNotEmpty;
    if (!isOwner && !hasSlots && url == null) return const SizedBox.shrink();

    return Padding(
      padding: const EdgeInsets.fromLTRB(16, 0, 16, 12),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ListTile(
            contentPadding: EdgeInsets.zero,
            leading: const Icon(LucideIcons.calendarClock),
            title: Text(l10n.scheduleTitle),
            subtitle: Text(
              hasSlots
                  ? scheduleText(l10n.localeName, slots, l10n.minutesShort)
                  : l10n.scheduleEmpty,
            ),
            trailing: isOwner ? const Icon(LucideIcons.pencil, size: 18) : null,
            onTap: isOwner
                ? () => showModalBottomSheet<void>(
                    context: context,
                    isScrollControlled: true,
                    useSafeArea: true,
                    builder: (_) =>
                        ScheduleEditor(groupId: group.id, initial: slots ?? []),
                  )
                : null,
          ),
          // Урок сегодня — ученик может предупредить репетитора (идея Асили №5).
          if (!isOwner && hasSlots && _lessonToday(slots)) ...[
            Row(
              children: [
                Expanded(
                  child: OutlinedButton.icon(
                    icon: const Icon(LucideIcons.clock, size: 18),
                    label: Text(l10n.noticeLate),
                    onPressed: () => _notice(context, ref, group.id, 'late'),
                  ),
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: OutlinedButton.icon(
                    icon: const Icon(LucideIcons.calendarX, size: 18),
                    label: Text(l10n.noticeAbsent),
                    onPressed: () => _notice(context, ref, group.id, 'absent'),
                  ),
                ),
              ],
            ),
            const SizedBox(height: 8),
          ],
          // Репетитор: ссылка этого урока (Zoom меняет её каждый раз) — сразу
          // всем ученикам, в MaMu и в Telegram.
          if (isOwner)
            Semantics(
              container: true,
              identifier: 'group.startOnline',
              child: FilledButton.icon(
                icon: const Icon(LucideIcons.video),
                label: Text(l10n.startOnlineLesson),
                onPressed: () => showDialog<void>(
                  context: context,
                  builder: (_) => StartOnlineDialog(group: group),
                ),
              ),
            )
          else if (url != null)
            FilledButton.icon(
              icon: const Icon(LucideIcons.video),
              label: Text(l10n.joinOnlineLesson),
              onPressed: () => launchUrl(
                Uri.parse(url),
                mode: LaunchMode.externalApplication,
              ),
            ),
        ],
      ),
    );
  }
}

/// Есть ли занятие сегодня по Ташкенту (расписание хранится в его времени).
/// Урок сегодня ещё впереди или идёт (время — ташкентское): после конца
/// урока «Опаздываю / Не приду» уже ни к чему.
bool _lessonToday(List<ScheduleSlot> slots) {
  final t = DateTime.now().toUtc().add(const Duration(hours: 5));
  final now = DateTime(t.year, t.month, t.day, t.hour, t.minute);
  final next = nextLesson(slots, now);
  return next != null &&
      next.year == now.year &&
      next.month == now.month &&
      next.day == now.day;
}

Future<void> _notice(
  BuildContext context,
  WidgetRef ref,
  String groupId,
  String kind,
) async {
  final messenger = ScaffoldMessenger.of(context);
  final sent = context.l10n.noticeSent;
  try {
    await ref.read(groupsRepositoryProvider).lessonNotice(groupId, kind);
    messenger.showSnackBar(SnackBar(content: Text(sent)));
  } catch (e) {
    messenger.showSnackBar(SnackBar(content: Text(userErrorMessage(e))));
  }
}

/// «Пн, Чт 17:00 (60 мин) · Сб 10:00 (90 мин)»: одинаковое время и
/// длительность в разные дни склеиваются.
String scheduleText(
  String locale,
  List<ScheduleSlot> slots,
  String Function(int) minutes,
) {
  final groups = <String, List<int>>{};
  for (final s in slots) {
    final key = '${s.startTime} (${minutes(s.durationMin)})';
    groups.putIfAbsent(key, () => []).add(s.weekday);
  }
  return groups.entries
      .map((e) {
        final days = e.value.map((d) => weekdayShort(locale, d)).join(', ');
        return '$days ${e.key}';
      })
      .join(' · ');
}

/// Редактор расписания: строки «день — время — длительность».
class ScheduleEditor extends ConsumerStatefulWidget {
  const ScheduleEditor({
    super.key,
    required this.groupId,
    required this.initial,
  });

  final String groupId;
  final List<ScheduleSlot> initial;

  @override
  ConsumerState<ScheduleEditor> createState() => _ScheduleEditorState();
}

class _ScheduleEditorState extends ConsumerState<ScheduleEditor> {
  late final List<ScheduleSlot> _slots = [...widget.initial];
  bool _saving = false;

  static const _durations = [30, 45, 60, 90, 120];

  Future<void> _pickTime(int i) async {
    final parts = _slots[i].startTime.split(':');
    final picked = await showTimePicker(
      context: context,
      initialTime: TimeOfDay(
        hour: int.parse(parts[0]),
        minute: int.parse(parts[1]),
      ),
    );
    if (picked == null) return;
    final hh = picked.hour.toString().padLeft(2, '0');
    final mm = picked.minute.toString().padLeft(2, '0');
    setState(() => _slots[i] = _slots[i].copyWith(startTime: '$hh:$mm'));
  }

  Future<void> _save() async {
    final messenger = ScaffoldMessenger.of(context);
    setState(() => _saving = true);
    try {
      final repo = ref.read(groupsRepositoryProvider);
      await repo.setSchedule(widget.groupId, _slots);
      ref.invalidate(scheduleProvider(widget.groupId));
      if (mounted) Navigator.of(context).pop();
    } catch (e) {
      messenger.showSnackBar(SnackBar(content: Text(userErrorMessage(e))));
      if (mounted) setState(() => _saving = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final locale = l10n.localeName;
    return SingleChildScrollView(
      padding: EdgeInsets.only(
        left: 16,
        right: 16,
        top: 16,
        bottom: MediaQuery.of(context).viewInsets.bottom + 16,
      ),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            l10n.scheduleTitle,
            style: Theme.of(context).textTheme.titleLarge,
          ),
          const SizedBox(height: 8),
          for (var i = 0; i < _slots.length; i++)
            Row(
              children: [
                DropdownButton<int>(
                  value: _slots[i].weekday,
                  items: [
                    for (var d = 1; d <= 7; d++)
                      DropdownMenuItem(
                        value: d,
                        child: Text(weekdayShort(locale, d)),
                      ),
                  ],
                  onChanged: (d) => setState(
                    () => _slots[i] = _slots[i].copyWith(weekday: d),
                  ),
                ),
                const SizedBox(width: 8),
                TextButton(
                  onPressed: () => _pickTime(i),
                  child: Text(_slots[i].startTime),
                ),
                const SizedBox(width: 8),
                DropdownButton<int>(
                  value: _durations.contains(_slots[i].durationMin)
                      ? _slots[i].durationMin
                      : 60,
                  items: [
                    for (final m in _durations)
                      DropdownMenuItem(
                        value: m,
                        child: Text(l10n.minutesShort(m)),
                      ),
                  ],
                  onChanged: (m) => setState(
                    () => _slots[i] = _slots[i].copyWith(durationMin: m),
                  ),
                ),
                const Spacer(),
                IconButton(
                  tooltip: l10n.delete,
                  icon: const Icon(LucideIcons.trash2, size: 18),
                  onPressed: () => setState(() => _slots.removeAt(i)),
                ),
              ],
            ),
          TextButton.icon(
            icon: const Icon(LucideIcons.plus, size: 18),
            label: Text(l10n.addLesson),
            onPressed: () => setState(
              () => _slots.add(
                const ScheduleSlot(
                  weekday: 1,
                  startTime: '17:00',
                  durationMin: 60,
                ),
              ),
            ),
          ),
          const SizedBox(height: 8),
          FilledButton(
            onPressed: _saving ? null : _save,
            child: Text(l10n.save),
          ),
        ],
      ),
    );
  }
}

/// Ссылка онлайн-урока: последняя ссылка группы или свежая из буфера обмена
/// (репетитор скопировал её в Zoom/Meet) — остаётся нажать «Отправить».
class StartOnlineDialog extends ConsumerStatefulWidget {
  const StartOnlineDialog({super.key, required this.group});

  final Group group;

  @override
  ConsumerState<StartOnlineDialog> createState() => _StartOnlineDialogState();
}

class _StartOnlineDialogState extends ConsumerState<StartOnlineDialog> {
  late final _url = TextEditingController(text: widget.group.onlineUrl);
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    Clipboard.getData(Clipboard.kTextPlain).then((data) {
      final text = data?.text?.trim() ?? '';
      if (mounted && text.startsWith('https://') && !text.contains(' ')) {
        setState(() => _url.text = text);
      }
    });
  }

  @override
  void dispose() {
    _url.dispose();
    super.dispose();
  }

  Future<void> _send() async {
    final navigator = Navigator.of(context);
    final messenger = ScaffoldMessenger.of(context);
    final l10n = context.l10n;
    setState(() => _busy = true);
    final r = await ref
        .read(groupsProvider.notifier)
        .startOnlineLesson(widget.group.id, _url.text.trim());
    if (r.error case final err?) {
      messenger.showSnackBar(SnackBar(content: Text(err)));
      if (mounted) setState(() => _busy = false);
      return;
    }
    navigator.pop();
    messenger.showSnackBar(
      SnackBar(content: Text(l10n.onlineLessonSent(r.sent))),
    );
  }

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    return AlertDialog(
      title: Text(l10n.startOnlineLesson),
      content: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            l10n.startOnlineLessonHint,
            style: Theme.of(context).textTheme.bodySmall,
          ),
          const SizedBox(height: 12),
          Semantics(
            container: true,
            identifier: 'group.onlineUrl',
            child: TextField(
              controller: _url,
              keyboardType: TextInputType.url,
              decoration: const InputDecoration(
                hintText: 'https://',
                border: OutlineInputBorder(),
              ),
              onChanged: (_) => setState(() {}),
            ),
          ),
        ],
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(context),
          child: Text(l10n.cancel),
        ),
        FilledButton(
          onPressed: _busy || _url.text.trim().isEmpty ? null : _send,
          child: Text(l10n.sendToStudents),
        ),
      ],
    );
  }
}
