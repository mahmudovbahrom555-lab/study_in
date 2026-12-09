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
    this.onPackage,
    this.onReport,
  });

  final GroupMember member;
  final bool isOwner;
  final VoidCallback? onRemove;
  final void Function(PaymentStatus)? onPaymentTap;

  /// Абонемент: число оплаченных занятий (0 — снять).
  final void Function(int lessons)? onPackage;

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
                _PaymentChip(
                  status: member.paymentStatus,
                  onTap: onPaymentTap,
                  lessonsLeft: member.lessonsLeft,
                  packageLessons: member.packageLessons,
                  onPackage: onPackage,
                ),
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
  const _PaymentChip({
    required this.status,
    this.onTap,
    this.lessonsLeft,
    this.packageLessons,
    this.onPackage,
  });

  final PaymentStatus status;
  final void Function(PaymentStatus)? onTap;
  final int? lessonsLeft;
  final int? packageLessons;
  final void Function(int lessons)? onPackage;

  @override
  Widget build(BuildContext context) {
    final left = lessonsLeft;
    // Есть абонемент — показываем остаток: это и есть статус оплаты.
    final (label, color) = left != null
        ? (
            context.l10n.lessonsLeftChip(
              left < 0 ? 0 : left,
              packageLessons ?? 0,
            ),
            left <= 1
                ? AppColors.error
                : left <= 3
                ? AppColors.warning
                : AppColors.success,
          )
        : switch (status) {
            PaymentStatus.paid => (context.l10n.paymentPaid, AppColors.success),
            PaymentStatus.pending => (
              context.l10n.paymentPending,
              AppColors.warning,
            ),
            PaymentStatus.trial => (
              context.l10n.paymentTrial,
              AppColors.textSecondary,
            ),
          };

    // Абонемент — значок билета и «7 из 8»: короче, имя ученика не обрезается.
    final chip = Chip(
      avatar: left != null
          ? Icon(LucideIcons.ticket, size: 14, color: color)
          : null,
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
            if (onPackage != null)
              ListTile(
                leading: const Icon(LucideIcons.ticket),
                title: Text(context.l10n.lessonPackage),
                subtitle: Text(context.l10n.lessonPackageHint),
                onTap: () async {
                  Navigator.pop(context);
                  final n = await showDialog<int>(
                    context: context,
                    builder: (_) => _PackageDialog(current: packageLessons),
                  );
                  if (n != null) onPackage!(n);
                },
              ),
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

/// Число оплаченных занятий; 0 — снять абонемент.
class _PackageDialog extends StatefulWidget {
  const _PackageDialog({this.current});

  final int? current;

  @override
  State<_PackageDialog> createState() => _PackageDialogState();
}

class _PackageDialogState extends State<_PackageDialog> {
  late final _ctrl = TextEditingController(text: '${widget.current ?? 8}');

  @override
  void dispose() {
    _ctrl.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final n = int.tryParse(_ctrl.text.trim());
    final ok = n != null && n >= 0 && n <= 200;
    return AlertDialog(
      title: Text(l10n.lessonPackage),
      content: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(l10n.lessonPackageDialogHint),
          const SizedBox(height: 12),
          TextField(
            controller: _ctrl,
            autofocus: true,
            keyboardType: TextInputType.number,
            decoration: InputDecoration(labelText: l10n.lessonPackageCount),
            onChanged: (_) => setState(() {}),
          ),
        ],
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(context),
          child: Text(l10n.cancel),
        ),
        FilledButton(
          onPressed: ok ? () => Navigator.pop(context, n) : null,
          child: Text(l10n.save),
        ),
      ],
    );
  }
}
