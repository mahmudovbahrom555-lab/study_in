import 'package:flutter/material.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../../core/theme/colors.dart';
import '../../../../core/widgets/user_avatar.dart';
import '../../domain/entities/group.dart';
import '../../../../core/localization/l10n.dart';

class MemberTile extends StatelessWidget {
  const MemberTile({
    super.key,
    required this.member,
    required this.isOwner,
    this.onRemove,
    this.onPaymentTap,
    this.onReport,
  });

  final GroupMember member;
  final bool isOwner;
  final VoidCallback? onRemove;
  final void Function(PaymentStatus)? onPaymentTap;

  /// Пожаловаться на участника — у одноклассников (не у репетитора и не на себя).
  final VoidCallback? onReport;

  @override
  Widget build(BuildContext context) {
    return ListTile(
      leading: UserAvatar(
        name: member.name,
        avatarUrl: member.avatarUrl,
        avatarPreset: member.avatarPreset,
      ),
      title: Text(member.name, maxLines: 1, overflow: TextOverflow.ellipsis),
      // Телефон и оплату ученика видит только репетитор (сервер одноклассникам их не отдаёт).
      // Номер не переносим по цифрам: на узком экране он чуть уменьшается.
      subtitle: isOwner && member.phone.isNotEmpty
          ? FittedBox(
              fit: BoxFit.scaleDown,
              alignment: Alignment.centerLeft,
              child: Text(formatPhone(member.phone)),
            )
          : null,
      trailing: isOwner
          ? Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                _PaymentChip(status: member.paymentStatus, onTap: onPaymentTap),
                // Редкое и необратимое действие — в меню, а не кнопкой рядом со статусом оплаты.
                if (onRemove != null)
                  PopupMenuButton<void>(
                    icon: const Icon(LucideIcons.ellipsisVertical),
                    itemBuilder: (_) => [
                      PopupMenuItem(
                        onTap: onRemove,
                        child: Text(
                          context.l10n.removeFromGroup,
                          style: TextStyle(
                            color: Theme.of(context).colorScheme.error,
                          ),
                        ),
                      ),
                    ],
                  ),
              ],
            )
          : onReport == null
          ? null
          : PopupMenuButton<void>(
              icon: const Icon(LucideIcons.ellipsisVertical),
              itemBuilder: (_) => [
                PopupMenuItem(
                  onTap: onReport,
                  child: Text(context.l10n.reportAction),
                ),
              ],
            ),
    );
  }
}

class _PaymentChip extends StatelessWidget {
  const _PaymentChip({required this.status, this.onTap});

  final PaymentStatus status;
  final void Function(PaymentStatus)? onTap;

  @override
  Widget build(BuildContext context) {
    final (label, color) = switch (status) {
      PaymentStatus.paid => (context.l10n.paymentPaid, AppColors.success),
      PaymentStatus.pending => (context.l10n.paymentPending, AppColors.warning),
      PaymentStatus.trial => (
        context.l10n.paymentTrial,
        AppColors.textSecondary,
      ),
    };

    final chip = Chip(
      label: Text(label, style: const TextStyle(fontSize: 12)),
      backgroundColor: color.withValues(alpha: 0.15),
      side: BorderSide(color: color.withValues(alpha: 0.4)),
      visualDensity: VisualDensity.compact,
    );

    if (onTap == null) return chip;

    // GestureDetector не сообщает экранному диктору, что это кнопка.
    return Semantics(
      button: true,
      label: context.l10n.paymentStatusSemantic(label),
      hint: context.l10n.changePaymentStatus,
      excludeSemantics: true,
      onTap: () => _showPicker(context),
      child: GestureDetector(onTap: () => _showPicker(context), child: chip),
    );
  }

  void _showPicker(BuildContext context) {
    showModalBottomSheet<void>(
      context: context,
      builder: (_) => SafeArea(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            for (final s in PaymentStatus.values)
              ListTile(
                title: Text(_label(context.l10n, s)),
                leading: Icon(
                  s == status ? LucideIcons.circleDot : LucideIcons.circle,
                ),
                onTap: () {
                  Navigator.pop(context);
                  onTap?.call(s);
                },
              ),
          ],
        ),
      ),
    );
  }

  String _label(AppLocalizations l10n, PaymentStatus s) => switch (s) {
    PaymentStatus.paid => l10n.paymentPaid,
    PaymentStatus.pending => l10n.paymentPendingLong,
    PaymentStatus.trial => l10n.paymentTrialLong,
  };
}

/// «+998901234567» → «+998 90 123 45 67»; другие форматы — как есть.
String formatPhone(String phone) {
  final m = RegExp(r'^\+998(\d{2})(\d{3})(\d{2})(\d{2})$').firstMatch(phone);
  if (m == null) return phone;
  return '+998 ${m[1]} ${m[2]} ${m[3]} ${m[4]}';
}
