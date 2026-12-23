import 'package:flutter/material.dart';

import '../../../core/localization/l10n.dart';

/// Диалог с полями ввода; значения полей по порядку или null (отмена).
/// Пустое поле не даёт нажать «Сохранить». [initial] — начальные значения,
/// [helpers] — подсказка под полем (null — без неё).
Future<List<String>?> askText(
  BuildContext context, {
  required String title,
  required List<String> fields,
  List<String?> initial = const [],
  List<String?> helpers = const [],
}) => showDialog<List<String>>(
  context: context,
  builder: (_) => _TextDialog(
    title: title,
    fields: fields,
    initial: initial,
    helpers: helpers,
  ),
);

class _TextDialog extends StatefulWidget {
  const _TextDialog({
    required this.title,
    required this.fields,
    required this.initial,
    required this.helpers,
  });

  final String title;
  final List<String> fields;
  final List<String?> initial;
  final List<String?> helpers;

  @override
  State<_TextDialog> createState() => _TextDialogState();
}

class _TextDialogState extends State<_TextDialog> {
  late final _ctrls = [
    for (final (i, _) in widget.fields.indexed)
      TextEditingController(
        text: i < widget.initial.length ? widget.initial[i] : null,
      ),
  ];

  @override
  void dispose() {
    for (final c in _ctrls) {
      c.dispose();
    }
    super.dispose();
  }

  bool get _filled => _ctrls.every((c) => c.text.trim().isNotEmpty);

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    return AlertDialog(
      title: Text(widget.title),
      content: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          for (final (i, label) in widget.fields.indexed)
            Padding(
              padding: const EdgeInsets.only(bottom: 8),
              child: Semantics(
                container: true,
                identifier: 'dialog.field$i',
                child: TextField(
                  controller: _ctrls[i],
                  autofocus: i == 0,
                  decoration: InputDecoration(
                    labelText: label,
                    helperText: i < widget.helpers.length
                        ? widget.helpers[i]
                        : null,
                    helperMaxLines: 3,
                  ),
                  onChanged: (_) => setState(() {}),
                ),
              ),
            ),
        ],
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(context),
          child: Text(l10n.cancel),
        ),
        Semantics(
          container: true,
          identifier: 'dialog.save',
          child: FilledButton(
            onPressed: _filled
                ? () => Navigator.pop(context, [
                    for (final c in _ctrls) c.text.trim(),
                  ])
                : null,
            child: Text(l10n.save),
          ),
        ),
      ],
    );
  }
}

/// «Удалить …?» — true, если подтвердили. Удаление курса или модуля
/// стирает и уроки, и прогресс учеников — без подтверждения нельзя.
Future<bool> confirmDelete(BuildContext context, String name) async {
  final l10n = context.l10n;
  final ok = await showDialog<bool>(
    context: context,
    builder: (_) => AlertDialog(
      content: Text(l10n.courseDeleteConfirm(name)),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(context, false),
          child: Text(l10n.cancel),
        ),
        FilledButton(
          onPressed: () => Navigator.pop(context, true),
          child: Text(l10n.delete),
        ),
      ],
    ),
  );
  return ok ?? false;
}
