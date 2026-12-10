import '../../domain/entities/group.dart';
import '../../domain/entities/schedule_slot.dart';

class GroupDto {
  factory GroupDto.fromJson(Map<String, dynamic> json) => GroupDto(
    id: json['id'] as String,
    teacherId: json['teacher_id'] as String,
    name: json['name'] as String,
    subject: json['subject'] as String?,
    description: json['description'] as String?,
    // Родителю сервер код приглашения не отдаёт.
    inviteCode: json['invite_code'] as String? ?? '',
    isArchived: json['is_archived'] as bool? ?? false,
    memberCount: json['member_count'] as int? ?? 0,
    createdAt: DateTime.parse(json['created_at'] as String),
    isPublic: json['is_public'] as bool? ?? false,
    onlineUrl: json['online_url'] as String?,
    absenceBurns: json['absence_burns'] as bool? ?? false,
    schedule: [
      for (final s in (json['schedule'] as List<dynamic>? ?? const []))
        ScheduleSlot.fromJson(s as Map<String, dynamic>),
    ],
    pendingRequests: json['pending_requests'] as int? ?? 0,
    toReview: json['to_review'] as int? ?? 0,
  );

  const GroupDto({
    required this.id,
    required this.teacherId,
    required this.name,
    required this.inviteCode,
    required this.isArchived,
    required this.createdAt,
    this.subject,
    this.description,
    this.memberCount = 0,
    this.isPublic = false,
    this.onlineUrl,
    this.absenceBurns = false,
    this.schedule = const [],
    this.pendingRequests = 0,
    this.toReview = 0,
  });

  final String id;
  final String teacherId;
  final String name;
  final String? subject;
  final String? description;
  final String inviteCode;
  final bool isArchived;
  final int memberCount;
  final DateTime createdAt;
  final bool isPublic;
  final String? onlineUrl;
  final bool absenceBurns;
  final List<ScheduleSlot> schedule;
  final int pendingRequests;
  final int toReview;

  Group toDomain() => Group(
    id: id,
    teacherId: teacherId,
    name: name,
    subject: subject,
    description: description,
    inviteCode: inviteCode,
    isArchived: isArchived,
    memberCount: memberCount,
    createdAt: createdAt,
    isPublic: isPublic,
    onlineUrl: onlineUrl,
    absenceBurns: absenceBurns,
    schedule: schedule,
    pendingRequests: pendingRequests,
    toReview: toReview,
  );
}

class GroupMemberDto {
  factory GroupMemberDto.fromJson(Map<String, dynamic> json) => GroupMemberDto(
    studentId: json['student_id'] as String,
    name: json['name'] as String,
    // Телефон и оплату сервер отдаёт только репетитору группы.
    phone: json['phone'] as String? ?? '',
    avatarUrl: json['avatar_url'] as String?,
    avatarPreset: json['avatar_preset'] as String?,
    joinedAt: DateTime.parse(json['joined_at'] as String),
    paymentStatus: PaymentStatus.fromJson(
      json['payment_status'] as String? ?? '',
    ),
    packageLessons: json['package_lessons'] as int?,
    lessonsLeft: json['lessons_left'] as int?,
  );

  const GroupMemberDto({
    required this.studentId,
    required this.name,
    required this.phone,
    required this.joinedAt,
    required this.paymentStatus,
    this.avatarUrl,
    this.avatarPreset,
    this.packageLessons,
    this.lessonsLeft,
  });

  final String studentId;
  final String name;
  final String phone;
  final String? avatarUrl;
  final String? avatarPreset;
  final DateTime joinedAt;
  final PaymentStatus paymentStatus;
  final int? packageLessons;
  final int? lessonsLeft;

  GroupMember toDomain() => GroupMember(
    studentId: studentId,
    name: name,
    phone: phone,
    avatarUrl: avatarUrl,
    avatarPreset: avatarPreset,
    joinedAt: joinedAt,
    paymentStatus: paymentStatus,
    packageLessons: packageLessons,
    lessonsLeft: lessonsLeft,
  );
}
