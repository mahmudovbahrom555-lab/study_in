import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../../core/localization/l10n.dart';
import '../../../../core/network/error_message.dart';
import '../../../parents/presentation/providers/parents_provider.dart';
import '../after_sign_in.dart';
import '../providers/auth_provider.dart';

/// Ребёнок вошёл на своём устройстве по номеру родителя: выбираем, кто будет
/// заниматься, — и устройство переходит в аккаунт ребёнка (решение
/// владельцев 2026-12-08: детям младше 13 свой Telegram не нужен).
class ChildPickerPage extends ConsumerStatefulWidget {
  const ChildPickerPage({super.key});

  @override
  ConsumerState<ChildPickerPage> createState() => _ChildPickerPageState();
}

class _ChildPickerPageState extends ConsumerState<ChildPickerPage> {
  bool _ready = false;

  @override
  void initState() {
    super.initState();
    Future.microtask(_prepare);
  }

  /// Новый номер — значит, это родитель: роль ставим сами, без лишнего экрана.
  Future<void> _prepare() async {
    final user = ref.read(authProvider).user;
    if (user != null && !user.hasRole) {
      await ref.read(authProvider.notifier).setRole('parent');
    }
    await ref.read(childrenProvider.notifier).load();
    if (mounted) setState(() => _ready = true);
  }

  Future<void> _enterAs(String childId) async {
    final ok = await ref.read(authProvider.notifier).switchToChild(childId);
    if (!mounted) return;
    if (!ok) {
      _error(ref.read(authProvider).error);
      return;
    }
    goAfterSignIn(context, ref.read(authProvider).user, isNewUser: false);
  }

  Future<void> _addChild() async {
    final name = await showDialog<String>(
      context: context,
      builder: (_) => const ChildNameDialog(),
    );
    if (name == null || !mounted) return;
    try {
      final child = await ref.read(authRepositoryProvider).createChild(name);
      await _enterAs(child.id);
    } catch (e) {
      _error(userErrorMessage(e));
    }
  }

  void _error(String? text) {
    if (text == null) return;
    ScaffoldMessenger.of(
      context,
    ).showSnackBar(SnackBar(content: Text(text), backgroundColor: Colors.red));
  }

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final children = ref.watch(childrenProvider).children;
    final busy = ref.watch(authProvider).isLoading || !_ready;
    return Scaffold(
      appBar: AppBar(title: Text(l10n.childPickerTitle)),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          Text(l10n.childPickerHint),
          const SizedBox(height: 16),
          for (final c in children)
            Card(
              child: ListTile(
                leading: const Icon(LucideIcons.user),
                title: Text(c.studentName.isEmpty ? '—' : c.studentName),
                trailing: const Icon(LucideIcons.chevronRight),
                onTap: busy ? null : () => _enterAs(c.studentId),
              ),
            ),
          const SizedBox(height: 8),
          OutlinedButton.icon(
            icon: const Icon(LucideIcons.userPlus),
            label: Text(l10n.addChild),
            onPressed: busy ? null : _addChild,
          ),
          const SizedBox(height: 24),
          TextButton(
            onPressed: busy
                ? null
                : () => goAfterSignIn(
                    context,
                    ref.read(authProvider).user,
                    isNewUser: false,
                  ),
            child: Text(l10n.continueAsParent),
          ),
          if (busy) const Center(child: CircularProgressIndicator()),
        ],
      ),
    );
  }
}

/// Имя ребёнка — для «Добавить ребёнка» здесь и на странице «Мои дети».
class ChildNameDialog extends StatefulWidget {
  const ChildNameDialog({super.key});

  @override
  State<ChildNameDialog> createState() => _ChildNameDialogState();
}

class _ChildNameDialogState extends State<ChildNameDialog> {
  final _ctrl = TextEditingController();

  @override
  void dispose() {
    _ctrl.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    return AlertDialog(
      title: Text(l10n.addChild),
      content: TextField(
        controller: _ctrl,
        autofocus: true,
        maxLength: 100,
        textCapitalization: TextCapitalization.words,
        decoration: InputDecoration(labelText: l10n.childNameLabel),
        onChanged: (_) => setState(() {}),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(context),
          child: Text(l10n.cancel),
        ),
        FilledButton(
          onPressed: _ctrl.text.trim().isEmpty
              ? null
              : () => Navigator.pop(context, _ctrl.text.trim()),
          child: Text(l10n.add),
        ),
      ],
    );
  }
}
