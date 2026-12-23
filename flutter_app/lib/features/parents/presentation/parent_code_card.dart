import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:intl/intl.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../core/localization/l10n.dart';
import '../../../core/network/error_message.dart';
import 'parent_invite.dart';
import 'providers/parents_provider.dart';

/// Ученик получает короткий код и передаёт его родителю — так родитель
/// привязывается с согласия ученика, без ввода длинного ID.
class ParentCodeCard extends ConsumerStatefulWidget {
  const ParentCodeCard({super.key, this.autoGenerate = false});

  /// Сразу показать код: на экране заявки он нужен немедленно.
  final bool autoGenerate;

  @override
  ConsumerState<ParentCodeCard> createState() => _ParentCodeCardState();
}

class _ParentCodeCardState extends ConsumerState<ParentCodeCard> {
  ({String code, DateTime expiresAt})? _code;
  String? _error;
  bool _loading = false;

  @override
  void initState() {
    super.initState();
    if (widget.autoGenerate) _generate();
  }

  Future<void> _generate() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final code = await ref.read(parentsRepositoryProvider).createLinkCode();
      if (mounted) setState(() => _code = code);
    } catch (e) {
      if (mounted) setState(() => _error = userErrorMessage(e));
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  Future<void> _copy() async {
    await Clipboard.setData(ClipboardData(text: _code!.code));
    if (!mounted) return;
    ScaffoldMessenger.of(
      context,
    ).showSnackBar(SnackBar(content: Text(context.l10n.copied)));
  }

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final theme = Theme.of(context);
    final code = _code;

    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              const Icon(LucideIcons.heartHandshake),
              const SizedBox(width: 16),
              Text(l10n.parentCodeTitle, style: theme.textTheme.titleMedium),
            ],
          ),
          const SizedBox(height: 8),
          Text(l10n.parentCodeHelp, style: theme.textTheme.bodySmall),
          const SizedBox(height: 12),
          if (code != null) ...[
            Row(
              children: [
                SelectableText(
                  code.code,
                  style: theme.textTheme.headlineMedium?.copyWith(
                    fontWeight: FontWeight.bold,
                    letterSpacing: 4,
                  ),
                ),
                const SizedBox(width: 8),
                IconButton(
                  tooltip: l10n.copy,
                  icon: const Icon(LucideIcons.copy),
                  onPressed: _copy,
                ),
              ],
            ),
            Text(
              l10n.codeValidUntil(
                DateFormat.MMMd(
                  l10n.localeName,
                ).add_Hm().format(code.expiresAt),
              ),
              style: theme.textTheme.bodySmall,
            ),
            const SizedBox(height: 8),
          ],
          if (_error != null) ...[
            Text(_error!, style: TextStyle(color: theme.colorScheme.error)),
            const SizedBox(height: 8),
          ],
          OutlinedButton(
            onPressed: _loading ? null : _generate,
            child: Text(code == null ? l10n.getCode : l10n.newCode),
          ),
          TextButton.icon(
            icon: const Icon(LucideIcons.send, size: 18),
            label: Text(l10n.sendParentInvite),
            onPressed: () => copyParentInvite(context, ref),
          ),
        ],
      ),
    );
  }
}
