import 'package:flutter/material.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../../core/localization/l10n.dart';

class CreateQuizSheet extends StatefulWidget {
  const CreateQuizSheet({
    super.key,
    required this.onSubmit,
    this.aiEnabled = false,
  });

  /// Показать «Создать с ИИ» (флаг ai_quizzes).
  final bool aiEnabled;

  final void Function({
    required String title,
    String? description,
    int maxAttempts,
    int? timeLimit,
    bool instantFeedback,
    bool shuffle,
    bool withAi,
  })
  onSubmit;

  @override
  State<CreateQuizSheet> createState() => _CreateQuizSheetState();
}

class _CreateQuizSheetState extends State<CreateQuizSheet> {
  final _titleCtrl = TextEditingController();
  final _descCtrl = TextEditingController();
  final _attemptsCtrl = TextEditingController(text: '1');
  final _timeLimitCtrl = TextEditingController();
  final _formKey = GlobalKey<FormState>();

  /// По умолчанию включено: разбор сразу учит сильнее, чем оценка в конце.
  bool _instant = true;

  /// По умолчанию выключено: в аудировании и тексте с номерами вопросов
  /// порядок важен.
  bool _shuffle = false;

  @override
  void dispose() {
    _titleCtrl.dispose();
    _descCtrl.dispose();
    _attemptsCtrl.dispose();
    _timeLimitCtrl.dispose();
    super.dispose();
  }

  void _submit({bool withAi = false}) {
    if (!_formKey.currentState!.validate()) return;
    final timeLimit = _timeLimitCtrl.text.trim().isEmpty
        ? null
        : int.tryParse(_timeLimitCtrl.text.trim());
    final attempts = int.tryParse(_attemptsCtrl.text.trim()) ?? 1;
    widget.onSubmit(
      title: _titleCtrl.text.trim(),
      description: _descCtrl.text.trim().isEmpty ? null : _descCtrl.text.trim(),
      maxAttempts: attempts,
      timeLimit: timeLimit,
      instantFeedback: _instant,
      shuffle: _shuffle,
      withAi: withAi,
    );
    Navigator.of(context).pop();
  }

  @override
  Widget build(BuildContext context) {
    final insets = MediaQuery.viewInsetsOf(context);
    return Padding(
      padding: EdgeInsets.fromLTRB(16, 16, 16, 16 + insets.bottom),
      // Прокрутка: с клавиатурой на маленьком экране окно не помещается.
      child: SingleChildScrollView(
        child: Form(
          key: _formKey,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text(
                context.l10n.newQuiz,
                style: Theme.of(context).textTheme.titleLarge,
              ),
              const SizedBox(height: 16),
              Semantics(
                container: true,
                identifier: 'quiz.title',
                child: TextFormField(
                  controller: _titleCtrl,
                  decoration: InputDecoration(
                    labelText: context.l10n.titleRequired,
                  ),
                  validator: (v) => v == null || v.trim().isEmpty
                      ? context.l10n.requiredField
                      : null,
                  textInputAction: TextInputAction.next,
                ),
              ),
              const SizedBox(height: 12),
              TextFormField(
                controller: _descCtrl,
                decoration: InputDecoration(
                  labelText: context.l10n.descriptionOptional,
                ),
                maxLines: 2,
                textInputAction: TextInputAction.next,
              ),
              const SizedBox(height: 12),
              Row(
                children: [
                  Expanded(
                    child: TextFormField(
                      controller: _attemptsCtrl,
                      decoration: InputDecoration(
                        labelText: context.l10n.attempts,
                      ),
                      keyboardType: TextInputType.number,
                      validator: (v) {
                        final n = int.tryParse(v ?? '');
                        if (n == null || n < 1) return '≥ 1';
                        return null;
                      },
                    ),
                  ),
                  const SizedBox(width: 12),
                  Expanded(
                    child: TextFormField(
                      controller: _timeLimitCtrl,
                      decoration: InputDecoration(
                        labelText: context.l10n.limitMinutes,
                      ),
                      keyboardType: TextInputType.number,
                      // Пусто — без лимита; иначе минуты, как проверяет сервер.
                      validator: (v) {
                        final t = v?.trim() ?? '';
                        if (t.isEmpty) return null;
                        final n = int.tryParse(t);
                        return n == null || n < 1 || n > 300
                            ? context.l10n.limitRange
                            : null;
                      },
                    ),
                  ),
                ],
              ),
              SwitchListTile(
                contentPadding: EdgeInsets.zero,
                title: Text(context.l10n.quizInstantFeedback),
                subtitle: Text(context.l10n.quizInstantFeedbackHint),
                value: _instant,
                onChanged: (v) => setState(() => _instant = v),
              ),
              SwitchListTile(
                contentPadding: EdgeInsets.zero,
                title: Text(context.l10n.quizShuffle),
                subtitle: Text(context.l10n.quizShuffleHint),
                value: _shuffle,
                onChanged: (v) => setState(() => _shuffle = v),
              ),
              const SizedBox(height: 20),
              Semantics(
                container: true,
                identifier: 'quiz.create',
                child: FilledButton(
                  onPressed: _submit,
                  child: Text(context.l10n.create),
                ),
              ),
              if (widget.aiEnabled) ...[
                const SizedBox(height: 8),
                // ИИ здесь, а не только внутри теста: иначе его не находят.
                Semantics(
                  container: true,
                  identifier: 'quiz.createAi',
                  child: OutlinedButton.icon(
                    onPressed: () => _submit(withAi: true),
                    icon: const Icon(LucideIcons.sparkles, size: 18),
                    label: Text(context.l10n.aiQuizOpen),
                  ),
                ),
              ],
            ],
          ),
        ),
      ),
    );
  }
}
