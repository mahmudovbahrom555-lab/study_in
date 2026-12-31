import 'dart:async';

import 'package:file_picker/file_picker.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/intl.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../../core/remote_config/remote_config.dart';
import '../../../../core/remote_config/remote_config_provider.dart';
import '../../../../core/router/routes.dart';
import '../../../live/presentation/live_start_sheet.dart';
import '../../domain/entities/quiz.dart';
import '../providers/quizzes_provider.dart';
import '../widgets/quiz_audio_player.dart';
import '../widgets/quiz_import_sheet.dart';
import '../../../auth/presentation/providers/auth_provider.dart';
import '../../../../core/network/error_message.dart';
import '../../../../core/widgets/error_view.dart';
import '../../../../core/localization/l10n.dart';

class QuizDetailPage extends ConsumerStatefulWidget {
  const QuizDetailPage({
    super.key,
    required this.groupId,
    required this.quizId,
    this.openAi = false,
    this.openPaste = false,
  });

  final String groupId;
  final String quizId;

  /// Тест создан кнопкой «Создать с ИИ»: окно ИИ открывается само.
  final bool openAi;

  /// Тест только что создан: окно вставки вопросов открывается само.
  final bool openPaste;

  @override
  ConsumerState<QuizDetailPage> createState() => _QuizDetailPageState();
}

class _QuizDetailPageState extends ConsumerState<QuizDetailPage> {
  late bool _sheetPending = widget.openAi || widget.openPaste;

  String get groupId => widget.groupId;
  String get quizId => widget.quizId;

  /// Один раз, когда тест загружен: вставка вопросов, а для «Создать с ИИ» —
  /// сразу окно ИИ с названием теста как темой.
  void _openImport(Quiz quiz) {
    _sheetPending = false;
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted) return;
      showModalBottomSheet<void>(
        context: context,
        isScrollControlled: true,
        useSafeArea: true,
        builder: (_) => QuizImportSheet(
          groupId: groupId,
          quizId: quiz.id,
          aiTopic: widget.openAi ? quiz.title : null,
        ),
      );
    });
  }

  @override
  Widget build(BuildContext context) {
    final state = ref.watch(
      quizDetailProvider((groupId: groupId, quizId: quizId)),
    );

    return Scaffold(
      appBar: AppBar(title: Text(context.l10n.quiz)),
      body: state.when(
        loading: () => const Center(child: CircularProgressIndicator()),
        error: (e, _) => ErrorView(
          error: e,
          onRetry: () => ref.invalidate(
            quizDetailProvider((groupId: groupId, quizId: quizId)),
          ),
        ),
        data: (quiz) {
          final isOwner = ref.watch(authProvider).user?.id == quiz.teacherId;
          if (_sheetPending && isOwner && !quiz.isPublished) {
            _openImport(quiz);
          }
          return _QuizBody(quiz: quiz, groupId: groupId, isOwner: isOwner);
        },
      ),
    );
  }
}

class _QuizBody extends ConsumerWidget {
  const _QuizBody({
    required this.quiz,
    required this.groupId,
    required this.isOwner,
  });

  final Quiz quiz;
  final String groupId;

  /// Репетитор этого теста: вставка вопросов, публикация, результаты.
  final bool isOwner;

  Future<void> _togglePublish(BuildContext context, WidgetRef ref) async {
    final messenger = ScaffoldMessenger.of(context);
    try {
      final repo = ref.read(quizzesRepositoryProvider(groupId));
      if (quiz.isPublished) {
        await repo.unpublishQuiz(quiz.id);
      } else {
        await repo.publishQuiz(quiz.id);
      }
      ref.invalidate(quizDetailProvider((groupId: groupId, quizId: quiz.id)));
      // Общий список заданий тоже показывает «Опубликован / Черновик».
      unawaited(ref.read(quizzesProvider(groupId).notifier).load());
    } catch (e) {
      messenger.showSnackBar(SnackBar(content: Text(userErrorMessage(e))));
    }
  }

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final theme = Theme.of(context);
    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        Text(quiz.title, style: theme.textTheme.headlineSmall),
        if (quiz.description != null) ...[
          const SizedBox(height: 8),
          Text(quiz.description!, style: theme.textTheme.bodyMedium),
        ],
        const SizedBox(height: 12),
        Wrap(
          spacing: 8,
          children: [
            Chip(
              avatar: const Icon(LucideIcons.repeat, size: 16),
              label: Text(context.l10n.attemptsChip(quiz.maxAttempts)),
            ),
            if (quiz.instantFeedback)
              Chip(
                avatar: const Icon(LucideIcons.zap, size: 16),
                label: Text(context.l10n.quizInstantChip),
              ),
            if (quiz.shuffle)
              Chip(
                avatar: const Icon(LucideIcons.shuffle, size: 16),
                label: Text(context.l10n.quizShuffleChip),
              ),
            if (quiz.timeLimit != null)
              Chip(
                avatar: const Icon(LucideIcons.timer, size: 16),
                label: Text(context.l10n.minutesShort(quiz.timeLimit!)),
              ),
            // Опубликован/черновик — забота репетитора.
            if (isOwner)
              Chip(
                avatar: Icon(
                  quiz.isPublished ? LucideIcons.eye : LucideIcons.eyeOff,
                  size: 16,
                  color: quiz.isPublished ? Colors.green : Colors.orange,
                ),
                label: Text(
                  quiz.isPublished
                      ? context.l10n.published
                      : context.l10n.draft,
                ),
              ),
          ],
        ),
        const Divider(height: 32),
        if (quiz.questions.isEmpty)
          Text(context.l10n.noQuestions)
        // Ученику до «Начать тест» — только сколько вопросов: иначе их можно
        // прочитать до таймера, а кружки вариантов выглядят как ответ.
        else if (!isOwner)
          Text(
            context.l10n.questionsCount(quiz.questions.length),
            style: theme.textTheme.titleMedium,
          )
        else ...[
          Text(
            context.l10n.questionsHeader(quiz.questions.length),
            style: theme.textTheme.titleMedium,
          ),
          const SizedBox(height: 12),
          ...quiz.questions.asMap().entries.map(
            (e) => _QuestionTile(index: e.key + 1, question: e.value),
          ),
        ],
        const SizedBox(height: 24),
        if (isOwner) _AudioSection(quiz: quiz, groupId: groupId),
        if (!isOwner && quiz.audioUrl != null)
          Padding(
            padding: const EdgeInsets.only(bottom: 12),
            child: Row(
              children: [
                const Icon(LucideIcons.headphones, size: 18),
                const SizedBox(width: 8),
                Text(context.l10n.quizHasAudio),
              ],
            ),
          ),
        if (isOwner) ...[
          // Опубликованный тест менять нельзя (сервер): вставка — только в черновик.
          if (!quiz.isPublished)
            Semantics(
              container: true,
              identifier: 'quiz.import',
              child: OutlinedButton.icon(
                icon: const Icon(LucideIcons.clipboardPaste),
                label: Text(context.l10n.quizImportTitle),
                onPressed: () => showModalBottomSheet<void>(
                  context: context,
                  isScrollControlled: true,
                  useSafeArea: true,
                  builder: (_) =>
                      QuizImportSheet(groupId: groupId, quizId: quiz.id),
                ),
              ),
            ),
          const SizedBox(height: 8),
          Semantics(
            container: true,
            identifier: 'quiz.publish',
            child: FilledButton.tonalIcon(
              icon: Icon(
                quiz.isPublished ? LucideIcons.eyeOff : LucideIcons.send,
              ),
              label: Text(
                quiz.isPublished
                    ? context.l10n.quizUnpublish
                    : context.l10n.quizPublish,
              ),
              onPressed: quiz.questions.isEmpty && !quiz.isPublished
                  ? null
                  : () => _togglePublish(context, ref),
            ),
          ),
          if (quiz.isPublished &&
              ref.watch(remoteConfigProvider).isEnabled(Feature.liveQuiz)) ...[
            const SizedBox(height: 8),
            Semantics(
              container: true,
              identifier: 'live.host',
              child: FilledButton.icon(
                icon: const Icon(LucideIcons.zap),
                label: Text(context.l10n.liveStartLive),
                onPressed: () => showModalBottomSheet<void>(
                  context: context,
                  builder: (_) =>
                      LiveStartSheet(groupId: groupId, quizId: quiz.id),
                ),
              ),
            ),
          ],
          const SizedBox(height: 8),
          OutlinedButton.icon(
            icon: const Icon(LucideIcons.chartColumn),
            label: Text(context.l10n.quizResults),
            onPressed: () => context.push(Routes.quizStats(groupId, quiz.id)),
          ),
        ] else if (quiz.isPublished) ...[
          if (quiz.myAttempts.isNotEmpty) ...[
            Text(
              context.l10n.quizMyAttempts(
                quiz.myAttempts.length,
                quiz.maxAttempts,
              ),
              style: theme.textTheme.titleMedium,
            ),
            for (final (i, a) in quiz.myAttempts.indexed)
              ListTile(
                contentPadding: EdgeInsets.zero,
                leading: CircleAvatar(child: Text('${i + 1}')),
                title: Text(
                  a.percent == null
                      ? context.l10n.quizAttemptUnfinished
                      : '${a.percent}% · ${a.score} / ${a.maxScore}',
                ),
                subtitle: Text(
                  DateFormat(
                    'dd.MM.yyyy HH:mm',
                  ).format((a.finishedAt ?? a.startedAt).toLocal()),
                ),
              ),
            const SizedBox(height: 12),
          ],
          if (quiz.hasOpenAttempt || quiz.attemptsLeft > 0)
            Semantics(
              container: true,
              identifier: 'quiz.start',
              child: FilledButton.icon(
                icon: const Icon(LucideIcons.play),
                label: Text(
                  quiz.hasOpenAttempt
                      ? context.l10n.quizContinue
                      : quiz.myAttempts.isEmpty
                      ? context.l10n.startQuiz
                      : context.l10n.quizTryAgain(quiz.attemptsLeft),
                ),
                onPressed: () =>
                    context.push(Routes.quizAttempt(groupId, quiz.id)),
              ),
            )
          else
            Text(
              context.l10n.quizNoAttemptsLeft,
              style: theme.textTheme.bodyMedium,
            ),
        ],
      ],
    );
  }
}

class _QuestionTile extends StatelessWidget {
  const _QuestionTile({required this.index, required this.question});

  final int index;
  final Question question;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return Card(
      margin: const EdgeInsets.only(bottom: 12),
      child: Padding(
        padding: const EdgeInsets.all(12),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                CircleAvatar(
                  radius: 12,
                  child: Text('$index', style: const TextStyle(fontSize: 12)),
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        question.displayBody,
                        style: theme.textTheme.bodyLarge,
                      ),
                      if (kindLabel(context.l10n, question.kind)
                          case final label?)
                        Text(label, style: theme.textTheme.labelSmall),
                    ],
                  ),
                ),
                Text(
                  context.l10n.pointsShort(question.points),
                  style: theme.textTheme.labelSmall,
                ),
              ],
            ),
            if (question.options.isNotEmpty) ...[
              const SizedBox(height: 8),
              ...question.options.map(
                (o) => Padding(
                  padding: const EdgeInsets.only(left: 32, top: 4),
                  child: Row(
                    children: [
                      Icon(
                        o.isCorrect == true
                            ? LucideIcons.circleCheck
                            : LucideIcons.circle,
                        size: 16,
                        color: o.isCorrect == true ? Colors.green : Colors.grey,
                      ),
                      const SizedBox(width: 6),
                      Expanded(child: Text(o.tutorText)),
                    ],
                  ),
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }
}

/// Запись к тесту у репетитора: послушать, добавить или убрать (только в
/// черновике — ученики опубликованного теста уже слушают эту запись).
class _AudioSection extends ConsumerStatefulWidget {
  const _AudioSection({required this.quiz, required this.groupId});

  final Quiz quiz;
  final String groupId;

  @override
  ConsumerState<_AudioSection> createState() => _AudioSectionState();
}

class _AudioSectionState extends ConsumerState<_AudioSection> {
  bool _busy = false;

  Future<void> _set({String? path, Uint8List? bytes, String? name}) async {
    final messenger = ScaffoldMessenger.of(context);
    setState(() => _busy = true);
    try {
      await ref
          .read(quizzesRepositoryProvider(widget.groupId))
          .setAudio(widget.quiz.id, path: path, bytes: bytes, name: name);
      ref.invalidate(
        quizDetailProvider((groupId: widget.groupId, quizId: widget.quiz.id)),
      );
    } catch (e) {
      messenger.showSnackBar(SnackBar(content: Text(userErrorMessage(e))));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _pick() async {
    final res = await FilePicker.pickFiles(
      type: FileType.custom,
      allowedExtensions: const ['mp3', 'm4a', 'ogg', 'wav'],
      withData: kIsWeb,
    );
    final f = res?.files.single;
    if (f == null) return;
    await _set(path: kIsWeb ? null : f.path, bytes: f.bytes, name: f.name);
  }

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final audio = widget.quiz.audioUrl;
    final draft = !widget.quiz.isPublished;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (audio != null) QuizAudioPlayer(key: ValueKey(audio), url: audio),
        if (draft)
          Padding(
            padding: const EdgeInsets.only(bottom: 8),
            child: audio == null
                ? OutlinedButton.icon(
                    icon: const Icon(LucideIcons.headphones),
                    label: Text(l10n.quizAddAudio),
                    onPressed: _busy ? null : _pick,
                  )
                : TextButton.icon(
                    icon: const Icon(LucideIcons.trash2, size: 18),
                    label: Text(l10n.quizRemoveAudio),
                    onPressed: _busy ? null : _set,
                  ),
          ),
        if (_busy) const LinearProgressIndicator(),
      ],
    );
  }
}
