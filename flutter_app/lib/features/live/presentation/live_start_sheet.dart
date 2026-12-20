import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/localization/l10n.dart';
import '../../../core/network/error_message.dart';
import '../data/live_api.dart';
import 'live_host_page.dart';

/// Репетитор запускает живой тест: время на вопрос и показ лидеров.
class LiveStartSheet extends ConsumerStatefulWidget {
  const LiveStartSheet({
    super.key,
    required this.groupId,
    required this.quizId,
  });

  final String groupId;
  final String quizId;

  @override
  ConsumerState<LiveStartSheet> createState() => _LiveStartSheetState();
}

class _LiveStartSheetState extends ConsumerState<LiveStartSheet> {
  int _seconds = 20; // сервер принимает только 10/20/30/60
  bool _ranking = true;
  bool _busy = false;

  Future<void> _start() async {
    setState(() => _busy = true);
    final navigator = Navigator.of(context);
    final messenger = ScaffoldMessenger.of(context);
    try {
      final id = await ref
          .read(liveApiProvider)
          .create(
            widget.groupId,
            widget.quizId,
            seconds: _seconds,
            showRanking: _ranking,
          );
      navigator.pop();
      await navigator.push(
        MaterialPageRoute<void>(builder: (_) => LiveHostPage(sessionId: id)),
      );
    } catch (e) {
      messenger.showSnackBar(SnackBar(content: Text(userErrorMessage(e))));
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    return SafeArea(
      child: Padding(
        padding: const EdgeInsets.all(20),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(
              l10n.liveSecondsPerQuestion,
              style: Theme.of(context).textTheme.titleMedium,
            ),
            const SizedBox(height: 8),
            SegmentedButton<int>(
              segments: [
                for (final s in const [10, 20, 30, 60])
                  ButtonSegment(value: s, label: Text('$s')),
              ],
              selected: {_seconds},
              onSelectionChanged: (v) => setState(() => _seconds = v.first),
            ),
            SwitchListTile(
              contentPadding: EdgeInsets.zero,
              title: Text(l10n.liveShowRanking),
              value: _ranking,
              onChanged: (v) => setState(() => _ranking = v),
            ),
            const SizedBox(height: 8),
            Semantics(
              container: true,
              identifier: 'live.create',
              child: FilledButton(
                style: FilledButton.styleFrom(
                  minimumSize: const Size.fromHeight(52),
                ),
                onPressed: _busy ? null : _start,
                child: Text(l10n.liveStartLive),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
