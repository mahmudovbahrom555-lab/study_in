import 'package:flutter/foundation.dart';

@immutable
class AppNotification {
  const AppNotification({
    required this.id,
    required this.title,
    required this.body,
    required this.isRead,
    required this.createdAt,
    this.type,
    this.data = const {},
  });

  final String id;
  final String title;
  final String body;
  final String? type;

  /// Тип события и ссылки на то, о чём оно: group_id, assignment_id…
  final Map<String, String> data;
  final bool isRead;
  final DateTime createdAt;

  AppNotification copyWith({bool? isRead}) => AppNotification(
    id: id,
    title: title,
    body: body,
    type: type,
    data: data,
    isRead: isRead ?? this.isRead,
    createdAt: createdAt,
  );
}
