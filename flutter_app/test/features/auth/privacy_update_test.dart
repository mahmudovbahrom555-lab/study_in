import 'dart:convert';
import 'dart:typed_data';

import 'package:dio/dio.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mamu_learn/core/config/app_config.dart';
import 'package:mamu_learn/core/localization/l10n.dart';
import 'package:mamu_learn/core/network/api_client.dart';
import 'package:mamu_learn/features/auth/presentation/privacy_update.dart';

/// Сервер: /me отдаёт принятую версию, /me/privacy запоминает новую.
class _Server implements HttpClientAdapter {
  _Server(this.accepted);

  String accepted;
  final posted = <String>[];

  @override
  Future<ResponseBody> fetch(
    RequestOptions o,
    Stream<Uint8List>? body,
    Future<void>? cancel,
  ) async {
    if (o.method == 'POST' && o.path == '/me/privacy') {
      posted.add((o.data as Map)['version'] as String);
      return ResponseBody.fromString('', 204);
    }
    return ResponseBody.fromString(
      jsonEncode({
        'data': {'privacy_version': accepted},
      }),
      200,
      headers: {
        Headers.contentTypeHeader: [Headers.jsonContentType],
      },
    );
  }

  @override
  void close({bool force = false}) {}
}

Future<_Server> _pump(WidgetTester tester, String accepted) async {
  final server = _Server(accepted);
  final dio = Dio()..httpClientAdapter = server;
  await tester.pumpWidget(
    ProviderScope(
      overrides: [dioProvider.overrideWithValue(dio)],
      child: MaterialApp(
        locale: const Locale('ru'),
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        home: Consumer(
          builder: (context, ref, _) => Scaffold(
            body: TextButton(
              onPressed: () => askPrivacyUpdate(context, ref),
              child: const Text('go'),
            ),
          ),
        ),
      ),
    ),
  );
  await tester.tap(find.text('go'));
  await tester.pumpAndSettle();
  return server;
}

void main() {
  testWidgets('an older accepted version asks again; accept is recorded', (
    tester,
  ) async {
    final server = await _pump(tester, '2026-12-10');
    expect(
      find.text('Мы обновили политику конфиденциальности'),
      findsOneWidget,
    );
    await tester.tap(find.text('Принимаю'));
    await tester.pumpAndSettle();
    expect(server.posted, [AppConfig.privacyVersion]);
    expect(find.byType(AlertDialog), findsNothing);
  });

  testWidgets('the current version — no dialog', (tester) async {
    final server = await _pump(tester, AppConfig.privacyVersion);
    expect(find.byType(AlertDialog), findsNothing);
    expect(server.posted, isEmpty);
  });
}
