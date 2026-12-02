import 'package:flutter/foundation.dart';

/// Урок в расписании группы: день недели (1 — понедельник), время начала
/// «ЧЧ:ММ» по Ташкенту и длительность в минутах.
@immutable
class ScheduleSlot {
  const ScheduleSlot({
    required this.weekday,
    required this.startTime,
    required this.durationMin,
  });

  factory ScheduleSlot.fromJson(Map<String, dynamic> json) => ScheduleSlot(
    weekday: json['weekday'] as int,
    startTime: json['start_time'] as String,
    durationMin: json['duration_min'] as int? ?? 60,
  );

  final int weekday;
  final String startTime;
  final int durationMin;

  Map<String, dynamic> toJson() => {
    'weekday': weekday,
    'start_time': startTime,
    'duration_min': durationMin,
  };

  ScheduleSlot copyWith({int? weekday, String? startTime, int? durationMin}) =>
      ScheduleSlot(
        weekday: weekday ?? this.weekday,
        startTime: startTime ?? this.startTime,
        durationMin: durationMin ?? this.durationMin,
      );
}
