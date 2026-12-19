import 'dart:async';

import 'package:flutter/foundation.dart' show kIsWeb;
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:qr_flutter/qr_flutter.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../../../core/router/routes.dart';
import '../../data/birth_year.dart';
import '../../domain/entities/send_code_result.dart';
import '../after_sign_in.dart';
import '../providers/auth_provider.dart';
import '../widgets/code_input.dart';
import '../../../../core/localization/l10n.dart';

/// Что передаёт экран телефона экрану кода.
class VerifyArgs {
  const VerifyArgs({required this.phone, required this.sent});

  final String phone;
  final SendCodeResult sent;
}

class VerifyPage extends ConsumerStatefulWidget {
  const VerifyPage({super.key, required this.phone, required this.sent});

  final String phone;
  final SendCodeResult sent;

  /// Пустой результат для пересборки маршрута без extra (State его не берёт).
  static const noResult = SendCodeResult(channel: 'sms', delivered: true);

  @override
  ConsumerState<VerifyPage> createState() => _VerifyPageState();
}

class _VerifyPageState extends ConsumerState<VerifyPage> {
  String _code = '';
  // Запоминаем при первой сборке: при пересборке маршрута extra бывает пустым.
  late final String _phone = widget.phone;
  late SendCodeResult _sent = widget.sent;

  /// Сервер шлёт код не чаще раза в минуту — раньше кнопка дала бы ошибку.
  static const _resendAfter = 60;
  int _resendIn = _resendAfter;
  Timer? _timer;

  @override
  void initState() {
    super.initState();
    _startCountdown();
  }

  @override
  void dispose() {
    _timer?.cancel();
    super.dispose();
  }

  void _startCountdown() {
    _timer?.cancel();
    setState(() => _resendIn = _resendAfter);
    _timer = Timer.periodic(const Duration(seconds: 1), (t) {
      if (!mounted) return t.cancel();
      setState(() => _resendIn--);
      if (_resendIn <= 0) t.cancel();
    });
  }

  Future<void> _openBot() async {
    final url = _sent.botUrl;
    if (url == null) return;
    await launchUrl(Uri.parse(url), mode: LaunchMode.externalApplication);
  }

  Future<void> _resend() async {
    final messenger = ScaffoldMessenger.of(context);
    final resent = context.l10n.codeResent;
    final sent = await ref.read(authProvider.notifier).sendCode(_phone);
    if (!mounted || sent == null) return;
    setState(() => _sent = sent);
    _startCountdown();
    messenger.showSnackBar(SnackBar(content: Text(resent)));
  }

  Future<void> _verify() async {
    if (_code.length != 6) return;

    final isNewUser = await ref
        .read(authProvider.notifier)
        .verify(_phone, _code);
    if (!mounted) return;

    final error = ref.read(authProvider).error;
    if (error != null) {
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text(error), backgroundColor: Colors.red),
      );
      return;
    }

    final user = ref.read(authProvider).user;
    // Устройство ребёнка, вошли по номеру родителя (или новому номеру) —
    // выбрать, кто из детей будет заниматься.
    final birthYear = ref.read(birthYearProvider);
    if (birthYear != null &&
        isChildBirthYear(birthYear) &&
        (user == null || !user.hasRole || user.role == 'parent')) {
      context.go(Routes.childPicker);
      return;
    }
    goAfterSignIn(context, user, isNewUser: isNewUser);
  }

  @override
  Widget build(BuildContext context) {
    final isLoading = ref.watch(authProvider).isLoading;

    return Scaffold(
      appBar: AppBar(backgroundColor: Colors.transparent, elevation: 0),
      body: SafeArea(
        // Прокрутка — чтобы клавиатура не обрезала экран на маленьких телефонах.
        child: SingleChildScrollView(
          padding: const EdgeInsets.all(24),
          keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              const SizedBox(height: 16),
              Text(
                context.l10n.enterCodeTitle,
                style: Theme.of(context).textTheme.headlineMedium?.copyWith(
                  fontWeight: FontWeight.bold,
                ),
              ),
              const SizedBox(height: 8),
              Text(
                _sent.viaTelegram
                    ? context.l10n.telegramSentTo(_phone)
                    : context.l10n.smsSentTo(_phone),
                style: Theme.of(
                  context,
                ).textTheme.bodyMedium?.copyWith(color: Colors.grey),
              ),
              if (_sent.needsBot) ...[
                const SizedBox(height: 16),
                _OpenBotCard(onOpen: _openBot, botUrl: _sent.botUrl!),
              ],
              const SizedBox(height: 40),
              CodeInput(
                onCompleted: (code) {
                  setState(() => _code = code);
                  _verify();
                },
              ),
              const SizedBox(height: 24),
              if (isLoading) const Center(child: CircularProgressIndicator()),
              const SizedBox(height: 24),
              TextButton(
                onPressed: isLoading || _resendIn > 0 ? null : _resend,
                child: Text(
                  _resendIn > 0
                      ? context.l10n.resendCodeIn(_resendIn)
                      : context.l10n.resendCode,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

/// Номер ещё не подтверждён в боте: открыть бота и нажать «Отправить номер» —
/// бот сразу пришлёт код. Это нужно один раз.
class _OpenBotCard extends StatelessWidget {
  const _OpenBotCard({required this.onOpen, required this.botUrl});

  final VoidCallback onOpen;
  final String botUrl;

  @override
  Widget build(BuildContext context) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(context.l10n.telegramOpenBotHint),
            const SizedBox(height: 12),
            FilledButton.icon(
              icon: const Icon(Icons.send),
              label: Text(context.l10n.telegramOpenBot),
              onPressed: onOpen,
            ),
            // На сайте Telegram часто не на этом компьютере, а новая вкладка
            // может не открыться: QR — открыть бота телефоном, ссылка — вручную.
            if (kIsWeb) ...[
              const SizedBox(height: 16),
              if (MediaQuery.sizeOf(context).width >= 600) ...[
                Center(
                  child: QrImageView(
                    data: botUrl,
                    size: 160,
                    backgroundColor: Colors.white,
                  ),
                ),
                const SizedBox(height: 8),
                Text(context.l10n.telegramScanQr, textAlign: TextAlign.center),
                const SizedBox(height: 8),
              ],
              Text(
                context.l10n.telegramLinkFallback,
                textAlign: TextAlign.center,
                style: Theme.of(context).textTheme.bodySmall,
              ),
              SelectableText(botUrl, textAlign: TextAlign.center),
            ],
          ],
        ),
      ),
    );
  }
}
