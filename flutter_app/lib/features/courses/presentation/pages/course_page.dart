import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../../core/localization/l10n.dart';
import '../../../../core/network/error_message.dart';
import '../../../../core/widgets/error_view.dart';
import '../../domain/course.dart';
import '../courses_providers.dart';
import '../final_section.dart';
import '../text_dialog.dart';
import 'checkpoints_page.dart';
import 'course_progress_page.dart';
import 'lesson_page.dart';

/// Оглавление курса (как «Mundarija»): модули по порядку, уроки с отметкой
/// «пройден» или замком. Репетитор здесь же добавляет модули и уроки.
class CoursePage extends ConsumerWidget {
  const CoursePage({
    super.key,
    required this.groupId,
    required this.courseId,
    required this.isOwner,
  });

  final String groupId;
  final String courseId;
  final bool isOwner;

  ({String groupId, String courseId}) get _key =>
      (groupId: groupId, courseId: courseId);

  /// Действие репетитора и обновление оглавления; ошибка — в подсказке.
  Future<void> _edit(
    BuildContext context,
    WidgetRef ref,
    Future<void> Function() action,
  ) async {
    final messenger = ScaffoldMessenger.of(context);
    try {
      await action();
    } catch (e) {
      messenger.showSnackBar(SnackBar(content: Text(userErrorMessage(e))));
    }
    ref.invalidate(courseProvider(_key));
  }

  Future<void> _addModule(BuildContext context, WidgetRef ref) async {
    final l10n = context.l10n;
    final v = await askText(
      context,
      title: l10n.courseAddModule,
      fields: [l10n.courseModuleTitle],
    );
    if (v == null || !context.mounted) return;
    await _edit(
      context,
      ref,
      () => ref.read(coursesApiProvider).addModule(groupId, courseId, v[0]),
    );
  }

  Future<void> _openLesson(
    BuildContext context,
    WidgetRef ref,
    CourseDetail course,
    CourseLesson lesson,
  ) async {
    if (lesson.locked) {
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text(context.l10n.lessonLocked)));
      return;
    }
    await Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => LessonPage(
          groupId: groupId,
          courseId: courseId,
          course: course,
          lesson: lesson,
          isOwner: isOwner,
        ),
      ),
    );
    ref.invalidate(courseProvider(_key));
  }

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = context.l10n;
    final async = ref.watch(courseProvider(_key));
    final api = ref.read(coursesApiProvider);
    final course = async.valueOrNull;
    return Scaffold(
      appBar: AppBar(
        title: Text(course?.title ?? l10n.coursesTitle),
        actions: [
          if (isOwner && course != null)
            PopupMenuButton<String>(
              onSelected: (v) async {
                if (v == 'progress') {
                  await Navigator.of(context).push(
                    MaterialPageRoute<void>(
                      builder: (_) => CourseProgressPage(
                        groupId: groupId,
                        courseId: courseId,
                        title: course.title,
                      ),
                    ),
                  );
                  return;
                }
                if (v == 'delete') {
                  if (!await confirmDelete(context, course.title)) return;
                  await api.delete(groupId, courseId);
                  if (context.mounted) Navigator.of(context).pop();
                  return;
                }
                if (!context.mounted) return;
                await _edit(
                  context,
                  ref,
                  () => api.setPublished(groupId, courseId, !course.published),
                );
              },
              itemBuilder: (_) => [
                PopupMenuItem(
                  value: 'progress',
                  child: Text(l10n.progressTitle),
                ),
                PopupMenuItem(
                  value: 'publish',
                  child: Text(
                    course.published ? l10n.quizUnpublish : l10n.quizPublish,
                  ),
                ),
                PopupMenuItem(value: 'delete', child: Text(l10n.delete)),
              ],
            ),
        ],
      ),
      body: async.when(
        loading: () => const Center(child: CircularProgressIndicator()),
        error: (e, _) => ErrorView(
          error: e,
          onRetry: () => ref.invalidate(courseProvider(_key)),
        ),
        data: (c) => ListView(
          padding: const EdgeInsets.all(16),
          children: [
            if (c.description.isNotEmpty) ...[
              Text(c.description),
              const SizedBox(height: 12),
            ],
            if (isOwner && c.published)
              Text(
                l10n.courseLessons(c.total),
                style: Theme.of(context).textTheme.labelLarge,
              )
            else if (isOwner)
              // Без опубликования ученики курса не видят — главное действие на виду.
              Card(
                color: Colors.amber.withValues(alpha: 0.15),
                child: Padding(
                  padding: const EdgeInsets.all(12),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      Text(l10n.courseDraft),
                      if (c.total == 0) Text(l10n.courseNeedLesson),
                      const SizedBox(height: 8),
                      Semantics(
                        container: true,
                        identifier: 'course.publish',
                        child: FilledButton(
                          onPressed: c.total == 0
                              ? null
                              : () => _edit(
                                  context,
                                  ref,
                                  () =>
                                      api.setPublished(groupId, courseId, true),
                                ),
                          child: Text(l10n.quizPublish),
                        ),
                      ),
                    ],
                  ),
                ),
              )
            else ...[
              Text(l10n.courseProgress(c.done, c.total)),
              const SizedBox(height: 6),
              LinearProgressIndicator(
                value: c.total == 0 ? 0 : c.done / c.total,
              ),
            ],
            if (isOwner && c.modules.isEmpty) ...[
              Padding(
                padding: const EdgeInsets.symmetric(vertical: 16),
                child: Text(l10n.courseEmptyTeacher),
              ),
              FilledButton.icon(
                icon: const Icon(LucideIcons.plus),
                label: Text(l10n.courseAddModule),
                onPressed: () => _addModule(context, ref),
              ),
            ],
            const SizedBox(height: 12),
            for (final (i, m) in c.modules.indexed)
              _ModuleCard(
                index: i + 1,
                module: m,
                isOwner: isOwner,
                onOpen: (l) => _openLesson(context, ref, c, l),
                onAddLesson: () async {
                  // Ссылку обычно только что скопировали в YouTube.
                  final copied = await _copiedYoutubeLink();
                  if (!context.mounted) return;
                  final v = await askText(
                    context,
                    title: l10n.courseAddLesson,
                    fields: [l10n.courseLessonTitle, l10n.courseYoutubeLink],
                    initial: [null, copied],
                    helpers: [null, l10n.courseYoutubeHelp],
                  );
                  if (v == null || !context.mounted) return;
                  await _edit(
                    context,
                    ref,
                    () => api.addLesson(
                      groupId,
                      courseId,
                      m.id,
                      title: v[0],
                      youtubeUrl: v[1],
                    ),
                  );
                },
                onDeleteModule: () async {
                  if (!await confirmDelete(context, m.title)) return;
                  if (!context.mounted) return;
                  await _edit(
                    context,
                    ref,
                    () => api.deleteModule(groupId, courseId, m.id),
                  );
                },
                onQuestions: (l) async {
                  await Navigator.of(context).push(
                    MaterialPageRoute<void>(
                      builder: (_) => CheckpointsPage(
                        groupId: groupId,
                        courseId: courseId,
                        lesson: l,
                      ),
                    ),
                  );
                  ref.invalidate(courseProvider(_key));
                },
                onDeleteLesson: (l) async {
                  if (!await confirmDelete(context, l.title)) return;
                  if (!context.mounted) return;
                  await _edit(
                    context,
                    ref,
                    () => api.deleteLesson(groupId, courseId, l.id),
                  );
                },
              ),
            FinalSection(
              groupId: groupId,
              course: c,
              isOwner: isOwner,
              onChanged: () => ref.invalidate(courseProvider(_key)),
            ),
            if (isOwner && c.modules.isNotEmpty) ...[
              const SizedBox(height: 8),
              Semantics(
                container: true,
                identifier: 'course.addModule',
                child: OutlinedButton.icon(
                  icon: const Icon(LucideIcons.plus),
                  label: Text(l10n.courseAddModule),
                  onPressed: () => _addModule(context, ref),
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }
}

class _ModuleCard extends StatelessWidget {
  const _ModuleCard({
    required this.index,
    required this.module,
    required this.isOwner,
    required this.onOpen,
    required this.onAddLesson,
    required this.onDeleteModule,
    required this.onQuestions,
    required this.onDeleteLesson,
  });

  final int index;
  final CourseModule module;
  final bool isOwner;
  final void Function(CourseLesson) onOpen;
  final VoidCallback onAddLesson;
  final VoidCallback onDeleteModule;
  final void Function(CourseLesson) onQuestions;
  final void Function(CourseLesson) onDeleteLesson;

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    return Card(
      margin: const EdgeInsets.only(bottom: 12),
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 8),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            ListTile(
              title: Text(
                l10n.courseModuleN(index, module.title),
                style: Theme.of(context).textTheme.titleMedium,
              ),
              trailing: isOwner
                  ? IconButton(
                      tooltip: l10n.delete,
                      icon: const Icon(LucideIcons.trash2, size: 20),
                      onPressed: onDeleteModule,
                    )
                  : module.completed
                  ? const Icon(LucideIcons.circleCheck, color: Colors.green)
                  : null,
            ),
            for (final l in module.lessons)
              Semantics(
                container: true,
                identifier: 'course.lesson',
                child: ListTile(
                  leading: Icon(
                    l.completed
                        ? LucideIcons.circleCheck
                        : l.locked
                        ? LucideIcons.lock
                        : LucideIcons.circlePlay,
                    color: l.completed ? Colors.green : null,
                  ),
                  title: Text(l.title),
                  subtitle: _lessonInfo(l10n, l),
                  trailing: isOwner
                      ? Row(
                          mainAxisSize: MainAxisSize.min,
                          children: [
                            Semantics(
                              container: true,
                              identifier: 'course.questions',
                              child: IconButton(
                                tooltip: l10n.checkpointsTitle,
                                icon: const Icon(
                                  LucideIcons.messageCircleQuestion,
                                  size: 20,
                                ),
                                onPressed: () => onQuestions(l),
                              ),
                            ),
                            IconButton(
                              tooltip: l10n.delete,
                              icon: const Icon(LucideIcons.x, size: 20),
                              onPressed: () => onDeleteLesson(l),
                            ),
                          ],
                        )
                      : null,
                  onTap: () => onOpen(l),
                ),
              ),
            if (isOwner)
              Align(
                alignment: Alignment.centerLeft,
                child: Semantics(
                  container: true,
                  identifier: 'course.addLesson',
                  child: TextButton.icon(
                    icon: const Icon(LucideIcons.plus, size: 18),
                    label: Text(l10n.courseAddLesson),
                    onPressed: onAddLesson,
                  ),
                ),
              ),
          ],
        ),
      ),
    );
  }
}

/// «2:05 · 3 вопроса»: длина видео (если известна) и вопросы в нём.
Widget? _lessonInfo(AppLocalizations l10n, CourseLesson l) {
  final parts = [
    if (l.durationSec > 0) formatClock(l.durationSec),
    if (l.checkpoints.isNotEmpty) l10n.checkpointCount(l.checkpoints.length),
  ];
  return parts.isEmpty ? null : Text(parts.join(' · '));
}

/// 125 → «2:05»; час и больше — «1:02:05».
String formatClock(int seconds) {
  final h = seconds ~/ 3600;
  final m = (seconds % 3600) ~/ 60;
  final s = (seconds % 60).toString().padLeft(2, '0');
  return h > 0 ? '$h:${m.toString().padLeft(2, '0')}:$s' : '$m:$s';
}

/// Ссылка на YouTube из буфера обмена, если её только что скопировали.
/// В браузере буфер не читаем: Safari спрашивает разрешение — это путает.
Future<String?> _copiedYoutubeLink() async {
  if (kIsWeb) return null;
  final text = (await Clipboard.getData(Clipboard.kTextPlain))?.text?.trim();
  return text != null && RegExp(r'youtu\.?be').hasMatch(text) ? text : null;
}
