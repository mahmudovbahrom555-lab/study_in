import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';
import 'package:youtube_player_iframe/youtube_player_iframe.dart';

import '../../../../core/localization/l10n.dart';
import '../../../../core/network/error_message.dart';
import '../../domain/course.dart';
import '../../domain/watch_guard.dart';
import '../courses_providers.dart';
import '../materials_section.dart';
import '../question_sheet.dart';
import 'course_page.dart';

/// Видео-урок. Кнопки плеера — YouTube (полный экран, субтитры), но вперёд
/// дальше досмотренного не пускает [WatchGuard]; сервер засчитывает так же.
/// На минуте вопроса видео встаёт, под ним — вопрос; дальше — с верным
/// ответом. Плеер раз в 10 с, на паузе и в конце сообщает, где он.
class LessonPage extends ConsumerStatefulWidget {
  const LessonPage({
    super.key,
    required this.groupId,
    required this.courseId,
    required this.course,
    required this.lesson,
    required this.isOwner,
  });

  final String groupId;
  final String courseId;
  final CourseDetail course; // откуда берётся следующий урок
  final CourseLesson lesson;
  final bool isOwner;

  CourseLesson? get next => course.nextAfter(lesson.id); // null — последний

  @override
  ConsumerState<LessonPage> createState() => _LessonPageState();
}

class _LessonPageState extends ConsumerState<LessonPage> {
  static const _reportEvery = Duration(seconds: 10);

  late final YoutubePlayerController _player;
  late final WatchGuard _guard;
  StreamSubscription<YoutubeVideoState>? _positions;
  StreamSubscription<YoutubePlayerValue>? _states;
  Timer? _timer;
  double _position = 0;
  bool _playing = false;
  late bool _completed = widget.lesson.completed;

  /// Урок с последнего ответа сервера: какие вопросы уже пройдены.
  late CourseLesson _lesson = widget.lesson;

  /// Материалы урока. Отдельно от [_lesson]: ответы на отчёт и на вопрос
  /// файлов не содержат.
  late List<LessonMaterial> _files = widget.lesson.files;

  /// Вопрос, на котором стоит видео; null — смотрим.
  LessonCheckpoint? _asking;
  String? _picked;
  bool _wrong = false;
  bool _checking = false;

  @override
  void initState() {
    super.initState();
    final l = widget.lesson;
    _guard = WatchGuard(watchedSec: l.watchedSec);
    _player = YoutubePlayerController.fromVideoId(
      videoId: l.youtubeId,
      // Продолжить с того места, где остановился; пройденный — сначала.
      startSeconds: l.completed ? null : l.watchedSec.toDouble(),
      params: const YoutubePlayerParams(
        showFullscreenButton: true,
        strictRelatedVideos: true,
        enableKeyboard: false,
      ),
    );
    _positions = _player.videoStateStream.listen((s) {
      final sec = s.position.inMilliseconds / 1000;
      // Репетитор смотрит свободно — проверяет свой курс.
      if (!widget.isOwner && !_completed) {
        final back = _guard.onPosition(sec);
        if (back != null) {
          unawaited(_player.seekTo(seconds: back, allowSeekAhead: true));
          _hint();
          return;
        }
        final gate = _lesson.gate;
        if (gate != null && sec >= gate.atSec) {
          _stopAt(gate, sec);
          return;
        }
      }
      _position = sec;
    });
    _states = _player.listen((v) {
      final playing = v.playerState == PlayerState.playing;
      if (playing != _playing) {
        _playing = playing;
        if (!playing) unawaited(_report()); // пауза или конец
      }
    });
    _timer = Timer.periodic(_reportEvery, (_) {
      if (_playing) unawaited(_report());
    });
  }

  /// Видео дошло до вопроса: встать на его минуте и спросить. Пока вопрос
  /// открыт, видео дальше не пускаем, даже если нажали «играть».
  void _stopAt(LessonCheckpoint gate, double sec) {
    _position = gate.atSec.toDouble();
    if (_asking?.id != gate.id) {
      setState(() {
        _asking = gate;
        _picked = null;
        _wrong = false;
      });
    } else if (sec <= gate.atSec + 1) {
      return;
    }
    unawaited(_player.pauseVideo());
    unawaited(
      _player.seekTo(seconds: gate.atSec.toDouble(), allowSeekAhead: true),
    );
  }

  Future<void> _check() async {
    final cp = _asking, option = _picked;
    if (cp == null || option == null) return;
    setState(() => _checking = true);
    try {
      final r = await ref
          .read(coursesApiProvider)
          .answer(
            widget.groupId,
            widget.courseId,
            widget.lesson.id,
            cp.id,
            option,
          );
      if (!mounted) return;
      setState(() {
        _wrong = !r.correct;
        if (r.lesson case final l?) {
          _lesson = l;
          _completed = l.completed;
        }
        if (r.correct) _asking = null;
      });
      if (r.correct && !_completed) unawaited(_player.playVideo());
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(
          context,
        ).showSnackBar(SnackBar(content: Text(userErrorMessage(e))));
      }
    } finally {
      if (mounted) setState(() => _checking = false);
    }
  }

  /// «Пересмотреть фрагмент»: с предыдущего вопроса (или с начала) до этого.
  void _rewatch() {
    final cp = _asking;
    if (cp == null) return;
    final from = _lesson.checkpoints
        .where((c) => c.atSec < cp.atSec)
        .fold(0, (a, c) => c.atSec > a ? c.atSec : a);
    setState(() => _asking = null);
    unawaited(_player.seekTo(seconds: from.toDouble(), allowSeekAhead: true));
    unawaited(_player.playVideo());
  }

  /// Репетитор: видео на паузу, минута — текущая; после сохранения —
  /// свежие вопросы урока с сервера.
  Future<void> _addQuestion() async {
    final messenger = ScaffoldMessenger.of(context);
    final l10n = context.l10n;
    await _player.pauseVideo();
    final at = (await _player.currentTime).floor();
    if (!mounted) return;
    final saved = await showModalBottomSheet<bool>(
      context: context,
      isScrollControlled: true,
      useSafeArea: true,
      builder: (_) => QuestionSheet(
        groupId: widget.groupId,
        courseId: widget.courseId,
        lessonId: widget.lesson.id,
        atSec: at,
      ),
    );
    if (saved != true) return;
    final course = await ref
        .read(coursesApiProvider)
        .get(widget.groupId, widget.courseId);
    final fresh = [
      for (final m in course.modules) ...m.lessons,
    ].where((l) => l.id == widget.lesson.id).firstOrNull;
    if (!mounted || fresh == null) return;
    setState(() => _lesson = fresh);
    messenger.showSnackBar(SnackBar(content: Text(l10n.questionAdded)));
  }

  DateTime _lastHint = DateTime(2000);

  void _hint() {
    final now = DateTime.now();
    if (now.difference(_lastHint) < const Duration(seconds: 4)) return;
    _lastHint = now;
    ScaffoldMessenger.of(
      context,
    ).showSnackBar(SnackBar(content: Text(context.l10n.lessonNoSkip)));
  }

  Future<void> _report() async {
    final duration = (await _player.duration).round();
    if (duration <= 0) return;
    try {
      final r = await ref
          .read(coursesApiProvider)
          .progress(
            widget.groupId,
            widget.courseId,
            widget.lesson.id,
            positionSec: _position.round(),
            durationSec: duration,
          );
      _guard.serverWatched(r.watchedSec);
      if (mounted) {
        setState(() {
          _lesson = r;
          _completed = r.completed;
        });
      }
    } catch (_) {
      // Сеть пропала — засчитаем со следующим отчётом: сервер принимает
      // «досмотрено» с учётом прошедшего времени.
    }
  }

  @override
  void dispose() {
    _timer?.cancel();
    unawaited(_positions?.cancel());
    unawaited(_states?.cancel());
    unawaited(_player.close());
    super.dispose();
  }

  void _openNext() {
    final next = widget.next!;
    Navigator.of(context).pushReplacement(
      MaterialPageRoute<void>(
        builder: (_) => LessonPage(
          groupId: widget.groupId,
          courseId: widget.courseId,
          course: widget.course,
          // В оглавлении он был под замком; этот пройден — сервер его открыл.
          lesson: CourseLesson(
            id: next.id,
            title: next.title,
            youtubeId: next.youtubeId,
            durationSec: next.durationSec,
            watchedSec: next.watchedSec,
            completed: next.completed,
          ),
          isOwner: widget.isOwner,
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    return Scaffold(
      appBar: AppBar(title: Text(widget.lesson.title)),
      body: ListView(
        children: [
          YoutubePlayer(controller: _player),
          Padding(
            padding: const EdgeInsets.all(16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Text(
                  widget.lesson.title,
                  style: Theme.of(context).textTheme.titleLarge,
                ),
                const SizedBox(height: 8),
                if (_asking case final cp?) ...[
                  _Question(
                    checkpoint: cp,
                    picked: _picked,
                    wrong: _wrong,
                    busy: _checking,
                    onPick: (id) => setState(() {
                      _picked = id;
                      _wrong = false;
                    }),
                    onCheck: _check,
                    onRewatch: _rewatch,
                  ),
                  const SizedBox(height: 12),
                ],
                if (widget.isOwner) ...[
                  for (final cp in _lesson.checkpoints)
                    Text('${formatClock(cp.atSec)}  ${cp.body}'),
                  const SizedBox(height: 8),
                  Semantics(
                    container: true,
                    identifier: 'lesson.addQuestion',
                    child: OutlinedButton.icon(
                      icon: const Icon(
                        LucideIcons.messageCircleQuestion,
                        size: 18,
                      ),
                      label: Text(l10n.questionHere),
                      onPressed: _addQuestion,
                    ),
                  ),
                  const SizedBox(height: 12),
                ],
                MaterialsSection(
                  groupId: widget.groupId,
                  courseId: widget.courseId,
                  lessonId: widget.lesson.id,
                  files: _files,
                  isOwner: widget.isOwner,
                  onChanged: (f) => setState(() => _files = f),
                ),
                const SizedBox(height: 12),
                if (!widget.isOwner && !_completed)
                  Semantics(
                    container: true,
                    identifier: 'lesson.noSkip',
                    child: Text(
                      l10n.lessonNoSkip,
                      style: Theme.of(context).textTheme.bodySmall,
                    ),
                  ),
                if (_completed && !widget.isOwner) ...[
                  Row(
                    children: [
                      const Icon(LucideIcons.circleCheck, color: Colors.green),
                      const SizedBox(width: 8),
                      Text(l10n.lessonDone),
                    ],
                  ),
                  const SizedBox(height: 12),
                  Semantics(
                    container: true,
                    identifier: 'lesson.next',
                    child: FilledButton(
                      onPressed: widget.next == null
                          ? () => Navigator.of(context).pop()
                          : _openNext,
                      child: Text(
                        widget.next == null
                            ? l10n.backToCourse
                            : l10n.lessonNext,
                      ),
                    ),
                  ),
                ],
              ],
            ),
          ),
        ],
      ),
    );
  }
}

/// Вопрос под остановленным видео.
class _Question extends StatelessWidget {
  const _Question({
    required this.checkpoint,
    required this.picked,
    required this.wrong,
    required this.busy,
    required this.onPick,
    required this.onCheck,
    required this.onRewatch,
  });

  final LessonCheckpoint checkpoint;
  final String? picked;
  final bool wrong;
  final bool busy;
  final ValueChanged<String> onPick;
  final VoidCallback onCheck;
  final VoidCallback onRewatch;

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final theme = Theme.of(context);
    return Semantics(
      container: true,
      identifier: 'lesson.question',
      child: Card(
        child: Padding(
          padding: const EdgeInsets.all(16),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text(checkpoint.body, style: theme.textTheme.titleMedium),
              const SizedBox(height: 8),
              for (final o in checkpoint.options)
                Semantics(
                  container: true,
                  identifier: 'lesson.option',
                  child: ListTile(
                    contentPadding: EdgeInsets.zero,
                    leading: Icon(
                      picked == o.id
                          ? LucideIcons.circleCheck
                          : LucideIcons.circle,
                      color: picked == o.id ? theme.colorScheme.primary : null,
                    ),
                    title: Text(o.body),
                    onTap: busy ? null : () => onPick(o.id),
                  ),
                ),
              if (wrong) ...[
                Text(
                  l10n.lessonWrong,
                  style: TextStyle(color: theme.colorScheme.error),
                ),
                const SizedBox(height: 8),
                Semantics(
                  container: true,
                  identifier: 'lesson.rewatch',
                  child: OutlinedButton.icon(
                    icon: const Icon(LucideIcons.rotateCcw, size: 18),
                    label: Text(l10n.lessonRewatch),
                    onPressed: onRewatch,
                  ),
                ),
                const SizedBox(height: 8),
              ],
              Semantics(
                container: true,
                identifier: 'lesson.check',
                child: FilledButton(
                  onPressed: picked == null || busy ? null : onCheck,
                  child: Text(l10n.quizImportCheck),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
