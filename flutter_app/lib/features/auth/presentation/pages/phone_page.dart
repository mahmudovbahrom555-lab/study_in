import 'dart:async';

import 'package:flutter/foundation.dart';
import 'package:flutter/gestures.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../../../core/config/app_config.dart';
import '../../../../core/localization/language_switcher.dart';
import '../../../../core/network/error_message.dart';
import '../../../../core/router/routes.dart';
import '../../data/birth_year.dart';
import '../../data/google_auth.dart';
import '../after_sign_in.dart';
import '../providers/auth_provider.dart';
import '../widgets/age_gate.dart';
import '../widgets/google_button.dart';
import '../widgets/phone_input.dart';
import 'verify_page.dart';
import '../../../../core/localization/l10n.dart';

/// Согласие с политикой: вход = регистрация, поэтому согласие стоит здесь.
/// Его версию приложение отправляет при входе (AppConfig.privacyVersion).
class _ConsentNote extends StatefulWidget {
  const _ConsentNote();

  @override
  State<_ConsentNote> createState() => _ConsentNoteState();
}

class _ConsentNoteState extends State<_ConsentNote> {
  final _tap = TapGestureRecognizer()
    ..onTap = () => launchUrl(
      Uri.parse(AppConfig.privacyUrl),
      mode: LaunchMode.externalApplication,
    );
  final _termsTap = TapGestureRecognizer()
    ..onTap = () => launchUrl(
      Uri.parse(AppConfig.termsUrl),
      mode: LaunchMode.externalApplication,
    );

  @override
  void dispose() {
    _tap.dispose();
    _termsTap.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final link = TextStyle(
      color: theme.colorScheme.primary,
      decoration: TextDecoration.underline,
    );
    return Text.rich(
      TextSpan(
        style: theme.textTheme.bodySmall?.copyWith(
          color: theme.colorScheme.onSurfaceVariant,
        ),
        children: [
          TextSpan(text: context.l10n.loginConsent),
          TextSpan(
            text: context.l10n.privacyPolicyLink,
            style: link,
            recognizer: _tap,
          ),
          TextSpan(text: context.l10n.loginConsentAnd),
          TextSpan(
            text: context.l10n.termsLink,
            style: link,
            recognizer: _termsTap,
          ),
          // В узбекском глагол стоит в конце: «… qoidalarini qabul qilasiz».
          TextSpan(text: context.l10n.loginConsentEnd),
        ],
      ),
      textAlign: TextAlign.center,
    );
  }
}

class _OrDivider extends StatelessWidget {
  const _OrDivider({required this.label});

  final String label;

  @override
  Widget build(BuildContext context) {
    return Row(
      children: [
        const Expanded(child: Divider()),
        Padding(
          padding: const EdgeInsets.symmetric(horizontal: 12),
          child: Text(label, style: const TextStyle(color: Colors.grey)),
        ),
        const Expanded(child: Divider()),
      ],
    );
  }
}

class PhonePage extends ConsumerStatefulWidget {
  const PhonePage({super.key});

  @override
  ConsumerState<PhonePage> createState() => _PhonePageState();
}

class _PhonePageState extends ConsumerState<PhonePage> {
  final _controller = TextEditingController();
  String _phone = '';
  StreamSubscription<String>? _webGoogle;

  @override
  void initState() {
    super.initState();
    if (kIsWeb && GoogleAuth.instance.isConfigured) {
      _webGoogle = GoogleAuth.instance.webIdTokens.listen(_googleSignIn);
    }
  }

  @override
  void dispose() {
    _webGoogle?.cancel();
    _controller.dispose();
    super.dispose();
  }

  Future<void> _startGoogle() async {
    try {
      final idToken = await GoogleAuth.instance.signIn();
      if (idToken != null) await _googleSignIn(idToken);
    } catch (e) {
      _showError(userErrorMessage(e));
    }
  }

  Future<void> _googleSignIn(String idToken) async {
    final notifier = ref.read(authProvider.notifier);
    final isNewUser = await notifier.googleSignIn(idToken);
    if (!mounted) return;
    final state = ref.read(authProvider);
    if (state.error != null) {
      _showError(state.error!);
      return;
    }
    goAfterSignIn(context, state.user, isNewUser: isNewUser);
  }

  void _showError(String message) {
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(content: Text(message), backgroundColor: Colors.red),
    );
  }

  /// Код от родителя (родитель создал аккаунт и нажал «Вход на телефоне
  /// ребёнка»).
  Future<void> _childCode() async {
    final code = await showDialog<String>(
      context: context,
      builder: (_) => const _ParentCodeDialog(),
    );
    if (code == null || !mounted) return;
    final ok = await ref.read(authProvider.notifier).childSignIn(code);
    if (!mounted) return;
    final state = ref.read(authProvider);
    if (!ok) {
      _showError(state.error ?? context.l10n.errGeneric);
      return;
    }
    goAfterSignIn(context, state.user, isNewUser: false);
  }

  Future<void> _sendCode() async {
    final phone = _phone.trim();
    if (phone.length < 9) return;

    final sent = await ref.read(authProvider.notifier).sendCode(phone);
    if (!mounted) return;

    final error = ref.read(authProvider).error;
    if (error != null || sent == null) {
      _showError(error ?? context.l10n.errGeneric);
      return;
    }
    unawaited(
      context.push(
        Routes.verify,
        extra: VerifyArgs(phone: phone, sent: sent),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final isLoading = ref.watch(authProvider).isLoading;
    final birthYear = ref.watch(birthYearProvider);
    if (birthYear == null) {
      return Scaffold(
        body: SafeArea(
          child: AgeGate(
            onSelected: (y) => ref.read(birthYearProvider.notifier).select(y),
          ),
        ),
      );
    }
    // Политика Google Play для семей: детям вход через Google не предлагаем.
    final isChild = isChildBirthYear(birthYear);
    final showGoogle = GoogleAuth.instance.isConfigured && !isChild;

    // Прокрутка: с открытой клавиатурой или крупным системным шрифтом экран
    // не помещается, и без неё низ (вход через Google, согласие) обрезается.
    return Scaffold(
      body: SafeArea(
        child: SingleChildScrollView(
          padding: const EdgeInsets.all(24),
          keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              // Язык можно сменить до входа: автоопределение иногда ошибается.
              const Align(
                alignment: Alignment.centerRight,
                child: LanguageSwitcher(),
              ),
              const SizedBox(height: 16),
              Text(
                context.l10n.loginTitle,
                style: Theme.of(context).textTheme.headlineMedium?.copyWith(
                  fontWeight: FontWeight.bold,
                ),
              ),
              const SizedBox(height: 8),
              Text(
                // Ребёнок входит по номеру родителя: код придёт родителю.
                isChild
                    ? context.l10n.loginSubtitleChild
                    : context.l10n.loginSubtitle,
                style: Theme.of(
                  context,
                ).textTheme.bodyMedium?.copyWith(color: Colors.grey),
              ),
              const SizedBox(height: 40),
              PhoneInput(
                controller: _controller,
                onChanged: (v) => setState(() => _phone = v),
                onSubmitted: (_) => _sendCode(),
              ),
              const SizedBox(height: 24),
              SizedBox(
                width: double.infinity,
                height: 52,
                child: Semantics(
                  container: true,
                  identifier: 'auth.getCode',
                  child: ElevatedButton(
                    onPressed: isLoading || _phone.length < 13
                        ? null
                        : _sendCode,
                    child: isLoading
                        ? const SizedBox(
                            width: 20,
                            height: 20,
                            child: CircularProgressIndicator(strokeWidth: 2),
                          )
                        : Text(context.l10n.getCode),
                  ),
                ),
              ),
              if (isChild) ...[
                const SizedBox(height: 8),
                Center(
                  child: TextButton(
                    onPressed: isLoading ? null : _childCode,
                    child: Text(context.l10n.haveParentCode),
                  ),
                ),
              ],
              if (showGoogle) ...[
                const SizedBox(height: 16),
                _OrDivider(label: context.l10n.orDivider),
                const SizedBox(height: 16),
                GoogleButton(
                  label: context.l10n.signInWithGoogle,
                  onPressed: isLoading ? null : _startGoogle,
                ),
              ],
              const SizedBox(height: 16),
              const _ConsentNote(),
              // Нейтрально и для всех: правила Play для семей запрещают
              // подталкивать ребёнка назваться взрослым.
              Center(
                child: Semantics(
                  container: true,
                  identifier: 'auth.otherYear',
                  child: TextButton(
                    onPressed: isLoading
                        ? null
                        : () => ref.read(birthYearProvider.notifier).reset(),
                    child: Text(context.l10n.otherBirthYear),
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _ParentCodeDialog extends StatefulWidget {
  const _ParentCodeDialog();

  @override
  State<_ParentCodeDialog> createState() => _ParentCodeDialogState();
}

class _ParentCodeDialogState extends State<_ParentCodeDialog> {
  final _ctrl = TextEditingController();

  @override
  void dispose() {
    _ctrl.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final code = _ctrl.text.replaceAll(RegExp(r'[^A-Za-z0-9]'), '');
    return AlertDialog(
      title: Text(l10n.haveParentCode),
      content: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(l10n.parentCodeHint),
          const SizedBox(height: 12),
          TextField(
            controller: _ctrl,
            autofocus: true,
            textCapitalization: TextCapitalization.characters,
            decoration: const InputDecoration(hintText: 'ABCD-EFGH'),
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
          onPressed: code.length == 8
              ? () => Navigator.pop(context, code)
              : null,
          child: Text(l10n.continueAction),
        ),
      ],
    );
  }
}
