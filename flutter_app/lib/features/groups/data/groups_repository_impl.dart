import '../domain/entities/group.dart';
import '../domain/entities/join_request.dart';
import '../domain/entities/schedule_slot.dart';
import '../domain/repositories/groups_repository.dart';
import '../../../core/storage/list_cache.dart';
import 'groups_api.dart';

class GroupsRepositoryImpl implements GroupsRepository {
  /// [_cache] — последний список групп пользователя (null — без кэша).
  GroupsRepositoryImpl(this._api, [this._cache]);

  final GroupsApi _api;
  final ListCache? _cache;

  @override
  Future<List<Group>> listMyGroups() async {
    final raw = await _api.listMyGroupsRaw();
    await _cache?.save(raw);
    return GroupsApi.parseGroups(raw).map((d) => d.toDomain()).toList();
  }

  @override
  List<Group> cachedMyGroups() {
    final raw = _cache?.read();
    if (raw == null) return const [];
    try {
      return GroupsApi.parseGroups(raw).map((d) => d.toDomain()).toList();
    } catch (_) {
      return const [];
    }
  }

  @override
  Future<Group> getGroup(String id) async {
    final dto = await _api.getGroup(id);
    return dto.toDomain();
  }

  @override
  Future<Group> createGroup({
    required String name,
    String? subject,
    String? description,
    bool isPublic = false,
    String? onlineUrl,
  }) async {
    final dto = await _api.createGroup(
      name: name,
      subject: subject,
      description: description,
      isPublic: isPublic,
      onlineUrl: onlineUrl,
    );
    return dto.toDomain();
  }

  @override
  Future<Group> updateGroup(
    String id, {
    String? name,
    String? subject,
    String? description,
    bool? isPublic,
    String? onlineUrl,
    bool? absenceBurns,
  }) async {
    final dto = await _api.updateGroup(
      id,
      name: name,
      subject: subject,
      description: description,
      isPublic: isPublic,
      onlineUrl: onlineUrl,
      absenceBurns: absenceBurns,
    );
    return dto.toDomain();
  }

  @override
  Future<void> deleteGroup(String id) => _api.deleteGroup(id);

  @override
  Future<List<ScheduleSlot>> schedule(String groupId) => _api.schedule(groupId);

  @override
  Future<List<ScheduleSlot>> setSchedule(
    String groupId,
    List<ScheduleSlot> slots,
  ) => _api.setSchedule(groupId, slots);

  @override
  Future<Group> archiveGroup(String id) async {
    final dto = await _api.archiveGroup(id);
    return dto.toDomain();
  }

  @override
  Future<JoinRequest> joinGroup(String inviteCode, {required bool viaLink}) =>
      _api.joinGroup(inviteCode, viaLink: viaLink);

  @override
  Future<JoinRequest> enrollChild(
    String inviteCode,
    String studentId, {
    required bool viaLink,
  }) => _api.enrollChild(inviteCode, studentId, viaLink: viaLink);

  @override
  Future<GroupPreview> previewGroup(String inviteCode) =>
      _api.previewGroup(inviteCode);

  @override
  Future<List<GroupPreview>> searchGroups(String query) =>
      _api.searchGroups(query);

  @override
  Future<List<ParentConsent>> parentConsents() => _api.parentConsents();

  @override
  Future<void> decideParentConsent(String requestId, {required bool approve}) =>
      _api.decideParentConsent(requestId, approve: approve);

  @override
  Future<List<JoinRequest>> myJoinRequests() => _api.myJoinRequests();

  @override
  Future<List<JoinRequestItem>> listJoinRequests(String groupId) =>
      _api.listJoinRequests(groupId);

  @override
  Future<void> decideJoinRequest(
    String groupId,
    String requestId, {
    required bool accept,
  }) => _api.decideJoinRequest(groupId, requestId, accept: accept);

  @override
  Future<void> leaveGroup(String groupId) => _api.leaveGroup(groupId);

  @override
  Future<List<GroupMember>> listMembers(String groupId) async {
    final dtos = await _api.listMembers(groupId);
    return dtos.map((d) => d.toDomain()).toList();
  }

  @override
  Future<void> removeMember(String groupId, String studentId) =>
      _api.removeMember(groupId, studentId);

  @override
  Future<void> updatePayment(
    String groupId,
    String studentId,
    PaymentStatus status,
  ) => _api.updatePayment(groupId, studentId, status.toJson());

  @override
  Future<void> lessonNotice(String groupId, String kind) =>
      _api.lessonNotice(groupId, kind);

  @override
  Future<({Group group, int sent})> startOnlineLesson(
    String groupId,
    String url,
  ) async {
    final r = await _api.startOnlineLesson(groupId, url);
    return (group: r.group.toDomain(), sent: r.sent);
  }

  @override
  Future<void> setPackage(String groupId, String studentId, int lessons) =>
      _api.setPackage(groupId, studentId, lessons);
}
