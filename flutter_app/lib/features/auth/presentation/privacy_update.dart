import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../../core/config/app_config.dart';
import '../../../core/localization/l10n.dart';
import '../../../core/network/api_client.dart';

/// Политика поменялась после того, как человек вошёл: спросить согласие с
/// новой версией (AppConfig.privacyVersion). Новый вход уже записывает
/// согласие с показанной версией — тогда окна нет.
Future<void> askPrivacyUpdate(BuildContext context, WidgetRef ref) async {
  final dio = ref.read(dioProvider);
  try {
    final resp = await dio.get<Map<String, dynamic>>('/me');
    final data = resp.data!['data'] as Map<String, dynamic>;
    if (data['privacy_version'] == AppConfig.privacyVersion) return;
  } catch (_) {
    return; // нет сети — спросим при следующем запуске
  }
  if (!context.mounted) return;
  final l10n = context.l10n;
  final accepted = await showDialog<bool>(
    context: context,
    barrierDismissible: false,
    builder: (dialog) => PopScope(
      canPop: false,
      child: AlertDialog(
        title: Text(l10n.privacyUpdateTitle),
        content: Text(l10n.privacyUpdateWhat),
        actions: [
          TextButton(
            onPressed: () => launchUrl(
              Uri.parse(AppConfig.privacyUrl),
              mode: LaunchMode.externalApplication,
            ),
            child: Text(l10n.privacyUpdateRead),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(dialog, true),
            child: Text(l10n.privacyUpdateAccept),
          ),
        ],
      ),
    ),
  );
  if (accepted ?? false) {
    try {
      await dio.post<void>(
        '/me/privacy',
        data: {'version': AppConfig.privacyVersion},
      );
    } catch (_) {
      // Не записалось — окно появится снова при следующем запуске.
    }
  }
}
