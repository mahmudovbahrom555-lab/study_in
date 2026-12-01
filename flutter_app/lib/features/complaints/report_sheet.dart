import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/localization/l10n.dart';
import '../../core/network/api_client.dart';
import '../../core/network/error_message.dart';

/// Что можно обжаловать — те же значения, что принимает сервер.
enum ReportTarget { post, group, user }

/// Жалоба: причина из списка (без свободного текста — им пользуются и дети).
/// Владельцы получают её в Telegram и решают вручную.
Future<void> showReportSheet(
  BuildContext context,
  WidgetRef ref, {
  required ReportTarget target,
  required String targetId,
}) async {
  final reason = await showModalBottomSheet<String>(
    context: context,
    builder: (_) => const _ReasonSheet(),
  );
  if (reason == null || !context.mounted) return;

  final messenger = ScaffoldMessenger.of(context);
  final sent = context.l10n.reportSent;
  try {
    final dio = ref.read(dioProvider);
    await dio.post<void>(
      '/complaints',
      data: {
        'target_type': target.name,
        'target_id': targetId,
        'reason': reason,
      },
    );
    messenger.showSnackBar(SnackBar(content: Text(sent)));
  } catch (e) {
    messenger.showSnackBar(SnackBar(content: Text(userErrorMessage(e))));
  }
}

class _ReasonSheet extends StatelessWidget {
  const _ReasonSheet();

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final reasons = {
      'abuse': l10n.reportAbuse,
      'adult': l10n.reportAdult,
      'danger': l10n.reportDanger,
      'spam': l10n.reportSpam,
      'other': l10n.reportOther,
    };
    return SafeArea(
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(16, 16, 16, 8),
            child: Text(
              l10n.reportTitle,
              style: Theme.of(context).textTheme.titleMedium,
            ),
          ),
          for (final e in reasons.entries)
            ListTile(
              title: Text(e.value),
              onTap: () => Navigator.pop(context, e.key),
            ),
        ],
      ),
    );
  }
}
