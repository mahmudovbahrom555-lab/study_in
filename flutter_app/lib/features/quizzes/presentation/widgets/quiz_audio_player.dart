import 'package:flutter/material.dart';
import 'package:just_audio/just_audio.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../../core/localization/l10n.dart';

/// Запись к тесту (аудирование): играть / пауза, перемотка, время.
class QuizAudioPlayer extends StatefulWidget {
  const QuizAudioPlayer({super.key, required this.url});

  final String url;

  @override
  State<QuizAudioPlayer> createState() => _QuizAudioPlayerState();
}

class _QuizAudioPlayerState extends State<QuizAudioPlayer> {
  final _player = AudioPlayer();
  String? _error;

  @override
  void initState() {
    super.initState();
    _player.setUrl(widget.url).catchError((Object _) {
      if (mounted) setState(() => _error = 'x');
      return null;
    });
  }

  @override
  void dispose() {
    _player.dispose();
    super.dispose();
  }

  static String _fmt(Duration d) =>
      '${d.inMinutes}:${(d.inSeconds % 60).toString().padLeft(2, '0')}';

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    if (_error != null) {
      return Text(
        context.l10n.quizAudioFailed,
        style: TextStyle(color: theme.colorScheme.error),
      );
    }
    return Card(
      margin: const EdgeInsets.only(bottom: 16),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(8, 4, 16, 4),
        child: StreamBuilder<PlayerState>(
          stream: _player.playerStateStream,
          builder: (context, snap) {
            final playing = snap.data?.playing ?? false;
            final done =
                snap.data?.processingState == ProcessingState.completed;
            return Row(
              children: [
                IconButton(
                  tooltip: playing
                      ? context.l10n.quizAudioPause
                      : context.l10n.quizAudioPlay,
                  icon: Icon(playing ? LucideIcons.pause : LucideIcons.play),
                  onPressed: () async {
                    if (playing) return _player.pause();
                    if (done) await _player.seek(Duration.zero);
                    await _player.play();
                  },
                ),
                Expanded(
                  child: StreamBuilder<Duration>(
                    stream: _player.positionStream,
                    builder: (context, pos) {
                      final total = _player.duration ?? Duration.zero;
                      final at = pos.data ?? Duration.zero;
                      final max = total.inMilliseconds.toDouble();
                      return Row(
                        children: [
                          Expanded(
                            child: Slider(
                              value: max == 0
                                  ? 0
                                  : at.inMilliseconds.clamp(0, max).toDouble(),
                              max: max == 0 ? 1 : max,
                              onChanged: max == 0
                                  ? null
                                  : (v) => _player.seek(
                                      Duration(milliseconds: v.round()),
                                    ),
                            ),
                          ),
                          Text(
                            '${_fmt(at)} / ${_fmt(total)}',
                            style: theme.textTheme.bodySmall,
                          ),
                        ],
                      );
                    },
                  ),
                ),
              ],
            );
          },
        ),
      ),
    );
  }
}
