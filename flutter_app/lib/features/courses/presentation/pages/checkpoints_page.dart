import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../../core/localization/l10n.dart';
import '../../../../core/network/error_message.dart';
import '../../domain/course.dart';
import '../courses_providers.dart';
import 'course_page.dart';

/// Вопросы внутри видео: репетитор пишет их текстом с минутой, проверяет
/// (сервер разбирает и говорит, что не так) и сохраняет — заменяя прежние.
class CheckpointsPage extends ConsumerStatefulWidget {
  const CheckpointsPage({
    super.key,
    required this.groupId,
    required this.courseId,
    required this.lesson,
  });

  final String groupId;
  final String courseId;
  final CourseLesson lesson;

  @override
  ConsumerState<CheckpointsPage> createState() => _CheckpointsPageState();
}

class _CheckpointsPageState extends ConsumerState<CheckpointsPage> {
  final _text = TextEditingController();
  List<ParsedCheckpoint>? _preview; // разбор текущего текста
  bool _loading = true;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    ref
        .read(coursesApiProvider)
        .checkpointsText(widget.groupId, widget.courseId, widget.lesson.id)
        .then(
          (t) {
            if (!mounted) return;
            _text.text = t;
            setState(() => _loading = false);
          },
          onError: (Object e) {
            if (!mounted) return;
            setState(() => _loading = false);
            _show(userErrorMessage(e));
          },
        );
  }

  @override
  void dispose() {
    _text.dispose();
    super.dispose();
  }

  void _show(String message) => ScaffoldMessenger.of(
    context,
  ).showSnackBar(SnackBar(content: Text(message)));

  Future<void> _send({required bool dryRun}) async {
    setState(() => _busy = true);
    try {
      final parsed = await ref
          .read(coursesApiProvider)
          .setCheckpoints(
            widget.groupId,
            widget.courseId,
            widget.lesson.id,
            _text.text,
            dryRun: dryRun,
          );
      if (!mounted) return;
      if (dryRun) {
        setState(() => _preview = parsed);
      } else {
        _show(context.l10n.checkpointsSaved(parsed.length));
        Navigator.of(context).pop();
      }
    } catch (e) {
      if (mounted) _show(userErrorMessage(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  String _problem(String code) {
    final l10n = context.l10n;
    return switch (code) {
      'no_time' => l10n.checkpointNoTime,
      'past_end' => l10n.checkpointPastEnd,
      _ => l10n.checkpointNotOne,
    };
  }

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final theme = Theme.of(context);
    final preview = _preview;
    final clean = preview != null && preview.every((p) => p.problems.isEmpty);
    return Scaffold(
      appBar: AppBar(title: Text(l10n.checkpointsTitle)),
      body: _loading
          ? const Center(child: CircularProgressIndicator())
          : ListView(
              padding: const EdgeInsets.all(16),
              children: [
                Text(widget.lesson.title, style: theme.textTheme.titleMedium),
                const SizedBox(height: 4),
                // Формат — для тех, кто пишет вопросы текстом; проще — кнопкой
                // «Вопрос на этой минуте» под видео. Свёрнут, как в окне вставки.
                ExpansionTile(
                  tilePadding: EdgeInsets.zero,
                  childrenPadding: const EdgeInsets.only(bottom: 8),
                  expandedCrossAxisAlignment: CrossAxisAlignment.start,
                  title: Text(
                    l10n.checkpointsFormat,
                    style: theme.textTheme.bodySmall,
                  ),
                  children: [
                    Text(
                      l10n.checkpointsHint,
                      style: theme.textTheme.bodySmall,
                    ),
                  ],
                ),
                const SizedBox(height: 12),
                Semantics(
                  container: true,
                  identifier: 'checkpoints.text',
                  child: TextField(
                    controller: _text,
                    minLines: 6,
                    maxLines: 16,
                    decoration: const InputDecoration(
                      hintText: '02:15 …?\na) *…\nb) …',
                      border: OutlineInputBorder(),
                    ),
                    // Текст поменялся — прежний разбор к нему не относится.
                    onChanged: (_) => setState(() => _preview = null),
                  ),
                ),
                const SizedBox(height: 12),
                if (preview != null) ...[
                  for (final p in preview)
                    Card(
                      child: Padding(
                        padding: const EdgeInsets.all(12),
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Text(
                              '${formatClock(p.atSec)}  ${p.body}',
                              style: theme.textTheme.titleSmall,
                            ),
                            for (final o in p.options)
                              Row(
                                children: [
                                  Icon(
                                    o.correct
                                        ? LucideIcons.circleCheck
                                        : LucideIcons.circle,
                                    size: 16,
                                    color: o.correct ? Colors.green : null,
                                  ),
                                  const SizedBox(width: 6),
                                  Expanded(child: Text(o.body)),
                                ],
                              ),
                            for (final code in p.problems)
                              Text(
                                '⚠ ${_problem(code)}',
                                style: TextStyle(
                                  color: theme.colorScheme.error,
                                ),
                              ),
                          ],
                        ),
                      ),
                    ),
                  const SizedBox(height: 8),
                ],
                if (!clean)
                  Semantics(
                    container: true,
                    identifier: 'checkpoints.check',
                    child: OutlinedButton(
                      onPressed: _busy ? null : () => _send(dryRun: true),
                      child: Text(l10n.quizImportCheck),
                    ),
                  )
                else
                  Semantics(
                    container: true,
                    identifier: 'checkpoints.save',
                    child: FilledButton(
                      onPressed: _busy ? null : () => _send(dryRun: false),
                      child: Text(l10n.save),
                    ),
                  ),
              ],
            ),
    );
  }
}
