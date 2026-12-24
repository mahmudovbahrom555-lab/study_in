import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../../core/localization/l10n.dart';
import '../../../core/network/error_message.dart';
import '../../../core/router/routes.dart';
import '../../quizzes/presentation/providers/quizzes_provider.dart';
import '../data/courses_api.dart';
import '../domain/course.dart';
import 'courses_providers.dart';

/// Конец курса: итоговый тест (после всех уроков) и сертификат «теория
/// пройдена». Репетитор здесь выбирает итоговый тест и проходной балл.
class FinalSection extends ConsumerStatefulWidget {
  const FinalSection({
    super.key,
    required this.groupId,
    required this.course,
    required this.isOwner,
    required this.onChanged,
  });

  final String groupId;
  final CourseDetail course;
  final bool isOwner;

  /// Перечитать курс: после теста, выбора теста или выдачи сертификата.
  final VoidCallback onChanged;

  @override
  ConsumerState<FinalSection> createState() => _FinalSectionState();
}

class _FinalSectionState extends ConsumerState<FinalSection> {
  bool _busy = false;

  void _show(String text) =>
      ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(text)));

  Future<void> _openTest(FinalTest f) async {
    if (f.locked) {
      _show(context.l10n.finalLocked);
      return;
    }
    await context.push(Routes.quiz(widget.groupId, f.quizId));
    widget.onChanged();
  }

  Future<void> _certificate() async {
    var number = widget.course.certificate;
    if (number == null) {
      setState(() => _busy = true);
      try {
        number = await ref
            .read(coursesApiProvider)
            .issueCertificate(widget.groupId, widget.course.id);
        widget.onChanged();
      } catch (e) {
        if (mounted) _show(userErrorMessage(e));
        return;
      } finally {
        if (mounted) setState(() => _busy = false);
      }
    }
    await launchUrl(
      Uri.parse(certificatePdfUrl(number)),
      mode: LaunchMode.externalApplication,
    );
  }

  Future<void> _publish(FinalTest f) async {
    setState(() => _busy = true);
    try {
      await ref
          .read(quizzesRepositoryProvider(widget.groupId))
          .publishQuiz(f.quizId);
      widget.onChanged();
    } catch (e) {
      if (mounted) _show(userErrorMessage(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _pickFinal() async {
    final changed = await showDialog<bool>(
      context: context,
      builder: (_) =>
          _FinalDialog(groupId: widget.groupId, course: widget.course),
    );
    if (changed ?? false) widget.onChanged();
  }

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final f = widget.course.finalTest;
    if (widget.isOwner) {
      final draft = f != null && !f.published;
      return Card(
        child: ListTile(
          leading: const Icon(LucideIcons.trophy),
          title: Text(f == null ? l10n.finalNone : l10n.finalTitle(f.title)),
          // Неопубликованный тест ученики не увидят — сказать прямо и вести к нему.
          subtitle: f == null
              ? null
              : draft
              // Черновик — кнопка «Опубликовать» прямо здесь, а не «откройте
              // и опубликуйте».
              ? Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      l10n.finalDraft,
                      style: TextStyle(
                        color: Theme.of(context).colorScheme.error,
                      ),
                    ),
                    TextButton.icon(
                      style: TextButton.styleFrom(padding: EdgeInsets.zero),
                      icon: const Icon(LucideIcons.send, size: 16),
                      label: Text(l10n.quizPublish),
                      onPressed: _busy ? null : () => _publish(f),
                    ),
                  ],
                )
              : Text(l10n.finalPassMark(f.passPercent)),
          onTap: f == null
              ? _pickFinal
              : () async {
                  await context.push(Routes.quiz(widget.groupId, f.quizId));
                  widget.onChanged();
                },
          trailing: Semantics(
            container: true,
            identifier: 'course.final',
            child: IconButton(
              tooltip: l10n.finalPick,
              icon: const Icon(LucideIcons.pencil, size: 20),
              onPressed: _pickFinal,
            ),
          ),
        ),
      );
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (f != null)
          Card(
            child: Semantics(
              container: true,
              identifier: 'course.finalTest',
              child: ListTile(
                leading: Icon(
                  f.passed
                      ? LucideIcons.circleCheck
                      : f.locked
                      ? LucideIcons.lock
                      : LucideIcons.trophy,
                  color: f.passed ? Colors.green : null,
                ),
                title: Text(l10n.finalTitle(f.title)),
                subtitle: Text(
                  [
                    l10n.finalPassMark(f.passPercent),
                    if (f.bestPercent != null) l10n.finalBest(f.bestPercent!),
                  ].join(' · '),
                ),
                onTap: () => _openTest(f),
              ),
            ),
          ),
        if (widget.course.completed)
          Card(
            color: Colors.green.withValues(alpha: 0.12),
            child: Padding(
              padding: const EdgeInsets.all(16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Text(
                    l10n.courseDone,
                    style: Theme.of(context).textTheme.titleMedium,
                  ),
                  if (widget.course.certificate case final n?)
                    Text(l10n.certificateNumber(n)),
                  const SizedBox(height: 12),
                  Semantics(
                    container: true,
                    identifier: 'course.certificate',
                    child: FilledButton.icon(
                      icon: const Icon(LucideIcons.award, size: 18),
                      label: Text(
                        widget.course.certificate == null
                            ? l10n.certificateGet
                            : l10n.certificateOpen,
                      ),
                      onPressed: _busy ? null : _certificate,
                    ),
                  ),
                ],
              ),
            ),
          ),
      ],
    );
  }
}

/// Репетитор выбирает итоговый тест (тест группы; черновик помечен) или
/// создаёт новый, и проходной балл.
class _FinalDialog extends ConsumerStatefulWidget {
  const _FinalDialog({required this.groupId, required this.course});

  final String groupId;
  final CourseDetail course;

  @override
  ConsumerState<_FinalDialog> createState() => _FinalDialogState();
}

class _FinalDialogState extends ConsumerState<_FinalDialog> {
  late String _quizId = widget.course.finalTest?.quizId ?? '';
  late final _percent = TextEditingController(
    text: '${widget.course.finalTest?.passPercent ?? 70}',
  );
  late final _quizzes = ref
      .read(quizzesRepositoryProvider(widget.groupId))
      .listGroupQuizzes(widget.groupId);
  bool _busy = false;

  @override
  void dispose() {
    _percent.dispose();
    super.dispose();
  }

  int? get _pass {
    final p = int.tryParse(_percent.text);
    return p != null && p >= 1 && p <= 100 ? p : null;
  }

  /// Новый тест сразу становится итоговым и открывается — вставить
  /// вопросы (или ИИ) и опубликовать там же.
  Future<void> _create() async {
    final router = GoRouter.of(context);
    final navigator = Navigator.of(context);
    final messenger = ScaffoldMessenger.of(context);
    setState(() => _busy = true);
    try {
      final quiz = await ref
          .read(quizzesRepositoryProvider(widget.groupId))
          .createQuiz(
            groupId: widget.groupId,
            title: context.l10n.finalTitle(widget.course.title),
            maxAttempts: 3,
          );
      await ref
          .read(coursesApiProvider)
          .setFinal(
            widget.groupId,
            widget.course.id,
            quizId: quiz.id,
            passPercent: _pass ?? 70,
          );
      navigator.pop(true);
      unawaited(router.push(Routes.quiz(widget.groupId, quiz.id, paste: true)));
    } catch (e) {
      messenger.showSnackBar(SnackBar(content: Text(userErrorMessage(e))));
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _save() async {
    final navigator = Navigator.of(context);
    final messenger = ScaffoldMessenger.of(context);
    setState(() => _busy = true);
    try {
      await ref
          .read(coursesApiProvider)
          .setFinal(
            widget.groupId,
            widget.course.id,
            quizId: _quizId,
            passPercent: _pass!,
          );
      navigator.pop(true);
    } catch (e) {
      messenger.showSnackBar(SnackBar(content: Text(userErrorMessage(e))));
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    return AlertDialog(
      title: Text(l10n.finalPick),
      content: SizedBox(
        width: 360,
        child: FutureBuilder(
          future: _quizzes,
          builder: (context, snap) {
            if (!snap.hasData) {
              return const SizedBox(
                height: 80,
                child: Center(child: CircularProgressIndicator()),
              );
            }
            final quizzes = snap.data!;
            return RadioGroup<String>(
              groupValue: _quizId,
              onChanged: (v) => setState(() => _quizId = v ?? ''),
              child: ListView(
                shrinkWrap: true,
                children: [
                  RadioListTile<String>(value: '', title: Text(l10n.finalNone)),
                  for (final q in quizzes)
                    RadioListTile<String>(
                      value: q.id,
                      title: Text(q.title),
                      subtitle: q.isPublished
                          ? null
                          : Text(l10n.courseDraftShort),
                    ),
                  Align(
                    alignment: Alignment.centerLeft,
                    child: TextButton.icon(
                      icon: const Icon(LucideIcons.plus, size: 18),
                      label: Text(l10n.finalCreate),
                      onPressed: _busy ? null : _create,
                    ),
                  ),
                  const SizedBox(height: 8),
                  TextField(
                    controller: _percent,
                    keyboardType: TextInputType.number,
                    inputFormatters: [FilteringTextInputFormatter.digitsOnly],
                    decoration: InputDecoration(
                      labelText: l10n.finalPassLabel,
                      suffixText: '%',
                    ),
                    onChanged: (_) => setState(() {}),
                  ),
                ],
              ),
            );
          },
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(context),
          child: Text(l10n.cancel),
        ),
        FilledButton(
          onPressed: _busy || _pass == null ? null : _save,
          child: Text(l10n.save),
        ),
      ],
    );
  }
}
