import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../core/localization/l10n.dart';
import '../../../core/network/error_message.dart';
import 'courses_providers.dart';
import 'pages/course_page.dart';

/// «Вопрос на этой минуте»: репетитор остановил своё видео, минута уже
/// подставлена — остаётся вопрос, варианты и отметка верного. Формат текста
/// («02:15 …») знать не нужно: вопрос дописывается к вопросам урока.
class QuestionSheet extends ConsumerStatefulWidget {
  const QuestionSheet({
    super.key,
    required this.groupId,
    required this.courseId,
    required this.lessonId,
    required this.atSec,
  });

  final String groupId;
  final String courseId;
  final String lessonId;
  final int atSec;

  @override
  ConsumerState<QuestionSheet> createState() => _QuestionSheetState();
}

class _QuestionSheetState extends ConsumerState<QuestionSheet> {
  static const _maxOptions = 6;

  final _question = TextEditingController();
  final _options = [TextEditingController(), TextEditingController()];
  int _correct = 0;
  bool _busy = false;

  @override
  void dispose() {
    _question.dispose();
    for (final o in _options) {
      o.dispose();
    }
    super.dispose();
  }

  bool get _ready =>
      _question.text.trim().isNotEmpty &&
      _options.where((o) => o.text.trim().isNotEmpty).length >= 2 &&
      _options[_correct].text.trim().isNotEmpty;

  /// Вопрос в формате вставки: минута, вопрос, варианты, верный — со «*».
  String _block() {
    final lines = ['${formatClock(widget.atSec)} ${_question.text.trim()}'];
    var letter = 'a'.codeUnitAt(0);
    for (final (i, o) in _options.indexed) {
      final text = o.text.trim();
      if (text.isEmpty) continue;
      lines.add(
        '${String.fromCharCode(letter++)}) ${i == _correct ? '*' : ''}$text',
      );
    }
    return lines.join('\n');
  }

  Future<void> _save() async {
    final navigator = Navigator.of(context);
    final messenger = ScaffoldMessenger.of(context);
    setState(() => _busy = true);
    try {
      final api = ref.read(coursesApiProvider);
      final have = await api.checkpointsText(
        widget.groupId,
        widget.courseId,
        widget.lessonId,
      );
      final text = have.trim().isEmpty
          ? _block()
          : '${have.trim()}\n\n${_block()}';
      await api.setCheckpoints(
        widget.groupId,
        widget.courseId,
        widget.lessonId,
        text,
        dryRun: false,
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
    return Padding(
      padding: EdgeInsets.only(
        left: 16,
        right: 16,
        top: 16,
        bottom: MediaQuery.of(context).viewInsets.bottom + 16,
      ),
      child: ListView(
        shrinkWrap: true,
        children: [
          Text(
            l10n.questionAt(formatClock(widget.atSec)),
            style: Theme.of(context).textTheme.titleLarge,
          ),
          const SizedBox(height: 12),
          Semantics(
            container: true,
            identifier: 'question.text',
            child: TextField(
              controller: _question,
              autofocus: true,
              decoration: InputDecoration(labelText: l10n.questionText),
              onChanged: (_) => setState(() {}),
            ),
          ),
          const SizedBox(height: 8),
          Text(
            l10n.questionPickRight,
            style: Theme.of(context).textTheme.bodySmall,
          ),
          RadioGroup<int>(
            groupValue: _correct,
            onChanged: (v) => setState(() => _correct = v ?? 0),
            child: Column(
              children: [
                for (final (i, o) in _options.indexed)
                  Row(
                    children: [
                      Radio<int>(value: i),
                      Expanded(
                        child: Semantics(
                          container: true,
                          identifier: 'question.option',
                          child: TextField(
                            controller: o,
                            decoration: InputDecoration(
                              hintText: l10n.questionOption(i + 1),
                            ),
                            onChanged: (_) => setState(() {}),
                          ),
                        ),
                      ),
                    ],
                  ),
              ],
            ),
          ),
          if (_options.length < _maxOptions)
            Align(
              alignment: Alignment.centerLeft,
              child: TextButton.icon(
                icon: const Icon(LucideIcons.plus, size: 18),
                label: Text(l10n.questionAddOption),
                onPressed: () =>
                    setState(() => _options.add(TextEditingController())),
              ),
            ),
          const SizedBox(height: 8),
          Semantics(
            container: true,
            identifier: 'question.save',
            child: FilledButton(
              onPressed: _busy || !_ready ? null : _save,
              child: Text(l10n.save),
            ),
          ),
        ],
      ),
    );
  }
}
