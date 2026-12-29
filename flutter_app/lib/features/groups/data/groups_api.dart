import 'package:dio/dio.dart';

import '../domain/entities/join_request.dart';
import '../domain/entities/schedule_slot.dart';
import 'models/group_dto.dart';
import 'models/join_request_dto.dart';

class GroupsApi {
  GroupsApi(this._dio);

  final Dio _dio;

  /// Список как пришёл с сервера — его же кэширует репозиторий.
  Future<List<dynamic>> listMyGroupsRaw() async {
    final resp = await _dio.get<Map<String, dynamic>>('/groups');
    return resp.data!['data'] as List<dynamic>;
  }

  static List<GroupDto> parseGroups(List<dynamic> list) {
    return list
        .map((e) => GroupDto.fromJson(e as Map<String, dynamic>))
        .toList();
  }

  Future<GroupDto> getGroup(String id) async {
    final resp = await _dio.get<Map<String, dynamic>>('/groups/$id');
    return GroupDto.fromJson(resp.data!['data'] as Map<String, dynamic>);
  }

  Future<GroupDto> createGroup({
    required String name,
    String? subject,
    String? description,
    bool isPublic = false,
    String? onlineUrl,
  }) async {
    final resp = await _dio.post<Map<String, dynamic>>(
      '/groups',
      data: {
        'name': name,
        if (subject != null) 'subject': subject,
        if (description != null) 'description': description,
        'is_public': isPublic,
        if (onlineUrl != null) 'online_url': onlineUrl,
      },
    );
    return GroupDto.fromJson(resp.data!['data'] as Map<String, dynamic>);
  }

  Future<GroupDto> updateGroup(
    String id, {
    String? name,
    String? subject,
    String? description,
    bool? isPublic,
    String? onlineUrl,
    bool? absenceBurns,
  }) async {
    final resp = await _dio.patch<Map<String, dynamic>>(
      '/groups/$id',
      data: {
        if (name != null) 'name': name,
        if (subject != null) 'subject': subject,
        if (description != null) 'description': description,
        if (isPublic != null) 'is_public': isPublic,
        if (onlineUrl != null) 'online_url': onlineUrl,
        if (absenceBurns != null) 'absence_burns': absenceBurns,
      },
    );
    return GroupDto.fromJson(resp.data!['data'] as Map<String, dynamic>);
  }

  Future<List<ScheduleSlot>> schedule(String groupId) async {
    final resp = await _dio.get<Map<String, dynamic>>(
      '/groups/$groupId/schedule',
    );
    final list = resp.data!['data'] as List<dynamic>? ?? const [];
    return list
        .map((e) => ScheduleSlot.fromJson(e as Map<String, dynamic>))
        .toList();
  }

  Future<List<ScheduleSlot>> setSchedule(
    String groupId,
    List<ScheduleSlot> slots,
  ) async {
    final resp = await _dio.put<Map<String, dynamic>>(
      '/groups/$groupId/schedule',
      data: {'slots': slots.map((s) => s.toJson()).toList()},
    );
    final list = resp.data!['data'] as List<dynamic>? ?? const [];
    return list
        .map((e) => ScheduleSlot.fromJson(e as Map<String, dynamic>))
        .toList();
  }

  Future<void> deleteGroup(String id) => _dio.delete<void>('/groups/$id');

  /// Начать онлайн-урок: ссылка уходит всем ученикам группы.
  /// Скольким ученикам ушла ссылка — в ответе (`sent`).
  Future<({GroupDto group, int sent})> startOnlineLesson(
    String id,
    String url,
  ) async {
    final resp = await _dio.post<Map<String, dynamic>>(
      '/groups/$id/online-lesson',
      data: {'url': url},
    );
    final j = resp.data!['data'] as Map<String, dynamic>;
    return (group: GroupDto.fromJson(j), sent: j['sent'] as int? ?? 0);
  }

  Future<GroupDto> archiveGroup(String id) async {
    final resp = await _dio.post<Map<String, dynamic>>('/groups/$id/archive');
    return GroupDto.fromJson(resp.data!['data'] as Map<String, dynamic>);
  }

  /// Вступление в группу. viaLink — код из ссылки, кода или QR репетитора:
  /// сразу в группу (пробный период); из поиска — заявка репетитору.
  Future<JoinRequest> joinGroup(
    String inviteCode, {
    required bool viaLink,
  }) async {
    final resp = await _dio.post<Map<String, dynamic>>(
      '/groups/join',
      data: {'invite_code': inviteCode, 'via': viaLink ? 'link' : 'search'},
    );
    return joinRequestFromJson(resp.data!['data'] as Map<String, dynamic>);
  }

  /// Родитель записывает своего ребёнка: по ссылке репетитора — сразу в
  /// группу, иначе заявка репетитору.
  Future<JoinRequest> enrollChild(
    String inviteCode,
    String studentId, {
    required bool viaLink,
  }) async {
    final resp = await _dio.post<Map<String, dynamic>>(
      '/groups/enroll',
      data: {
        'invite_code': inviteCode,
        'student_id': studentId,
        'via': viaLink ? 'link' : 'search',
      },
    );
    return joinRequestFromJson(resp.data!['data'] as Map<String, dynamic>);
  }

  Future<GroupPreview> previewGroup(String inviteCode) async {
    final resp = await _dio.get<Map<String, dynamic>>(
      '/groups/preview/$inviteCode',
    );
    return groupPreviewFromJson(resp.data!['data'] as Map<String, dynamic>);
  }

  /// Открытые группы по названию, предмету или @username репетитора.
  Future<List<GroupPreview>> searchGroups(String query) async {
    final resp = await _dio.get<Map<String, dynamic>>(
      '/groups/search',
      queryParameters: {'q': query},
    );
    final list = resp.data!['data'] as List<dynamic>? ?? const [];
    return list
        .map((e) => groupPreviewFromJson(e as Map<String, dynamic>))
        .toList();
  }

  /// Заявки детей, ждущие согласия родителя (вызывает родитель).
  Future<List<ParentConsent>> parentConsents() async {
    final resp = await _dio.get<Map<String, dynamic>>('/groups/consents');
    final list = resp.data!['data'] as List<dynamic>? ?? const [];
    return list
        .map((e) => parentConsentFromJson(e as Map<String, dynamic>))
        .toList();
  }

  Future<void> decideParentConsent(
    String requestId, {
    required bool approve,
  }) async {
    final action = approve ? 'approve' : 'decline';
    await _dio.post<void>('/groups/consents/$requestId/$action');
  }

  Future<List<JoinRequest>> myJoinRequests() async {
    final resp = await _dio.get<Map<String, dynamic>>('/groups/requests/mine');
    final list = resp.data!['data'] as List<dynamic>? ?? const [];
    return list
        .map((e) => joinRequestFromJson(e as Map<String, dynamic>))
        .toList();
  }

  Future<List<JoinRequestItem>> listJoinRequests(String groupId) async {
    final resp = await _dio.get<Map<String, dynamic>>(
      '/groups/$groupId/requests',
    );
    final list = resp.data!['data'] as List<dynamic>? ?? const [];
    return list
        .map((e) => joinRequestItemFromJson(e as Map<String, dynamic>))
        .toList();
  }

  Future<void> decideJoinRequest(
    String groupId,
    String requestId, {
    required bool accept,
  }) async {
    final action = accept ? 'accept' : 'decline';
    await _dio.post<void>('/groups/$groupId/requests/$requestId/$action');
  }

  Future<void> leaveGroup(String groupId) =>
      _dio.post<void>('/groups/$groupId/members/leave');

  Future<List<GroupMemberDto>> listMembers(String groupId) async {
    final resp = await _dio.get<Map<String, dynamic>>(
      '/groups/$groupId/members',
    );
    final list = resp.data!['data'] as List<dynamic>;
    return list
        .map((e) => GroupMemberDto.fromJson(e as Map<String, dynamic>))
        .toList();
  }

  Future<void> removeMember(String groupId, String studentId) =>
      _dio.delete<void>('/groups/$groupId/members/$studentId');

  Future<void> lessonNotice(String groupId, String kind) =>
      _dio.post<void>('/groups/$groupId/lesson-notice', data: {'kind': kind});

  Future<void> setPackage(String groupId, String studentId, int lessons) =>
      _dio.put<void>(
        '/groups/$groupId/members/$studentId/package',
        data: {'lessons': lessons},
      );

  Future<void> updatePayment(String groupId, String studentId, String status) =>
      _dio.patch<void>(
        '/groups/$groupId/members/$studentId/payment',
        data: {'status': status},
      );
}
