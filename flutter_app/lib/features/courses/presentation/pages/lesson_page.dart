import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';
import 'package:youtube_player_iframe/youtube_player_iframe.dart';

import '../../../../core/localization/l10n.dart';
import '../../domain/course.dart';
import '../../domain/watch_guard.dart';
import '../courses_providers.dart';

/// Видео-урок. Кнопки плеера — YouTube (полный экран, субтитры), но вперёд
/// дальше досмотренного не пускает [WatchGuard]; сервер засчитывает так же.
/// Плеер раз в 10 с, на паузе и в конце сообщает, где он.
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
      if (mounted && r.completed && !_completed) {
        setState(() => _completed = true);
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
