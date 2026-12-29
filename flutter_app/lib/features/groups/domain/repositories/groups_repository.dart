import '../entities/group.dart';
import '../entities/join_request.dart';
import '../entities/schedule_slot.dart';

abstract class GroupsRepository {
  Future<List<Group>> listMyGroups();

  /// Последний полученный список — показать сразу, пока идёт запрос.
  List<Group> cachedMyGroups();
  Future<Group> getGroup(String id);
  Future<Group> createGroup({
    required String name,
    String? subject,
    String? description,
    bool isPublic = false,
    String? onlineUrl,
  });
  Future<Group> updateGroup(
    String id, {
    String? name,
    String? subject,
    String? description,
    bool? isPublic,
    String? onlineUrl,
    bool? absenceBurns,
  });
  Future<List<ScheduleSlot>> schedule(String groupId);
  Future<List<ScheduleSlot>> setSchedule(
    String groupId,
    List<ScheduleSlot> slots,
  );
  Future<void> deleteGroup(String id);
  Future<Group> archiveGroup(String id);
  Future<JoinRequest> joinGroup(String inviteCode, {required bool viaLink});
  Future<JoinRequest> enrollChild(
    String inviteCode,
    String studentId, {
    required bool viaLink,
  });
  Future<GroupPreview> previewGroup(String inviteCode);
  Future<List<GroupPreview>> searchGroups(String query);
  Future<List<JoinRequest>> myJoinRequests();
  Future<List<ParentConsent>> parentConsents();
  Future<void> decideParentConsent(String requestId, {required bool approve});
  Future<List<JoinRequestItem>> listJoinRequests(String groupId);
  Future<void> decideJoinRequest(
    String groupId,
    String requestId, {
    required bool accept,
  });
  Future<void> leaveGroup(String groupId);
  Future<List<GroupMember>> listMembers(String groupId);
  Future<void> removeMember(String groupId, String studentId);
  Future<void> updatePayment(
    String groupId,
    String studentId,
    PaymentStatus status,
  );

  /// Ученик сообщает репетитору о сегодняшнем уроке: [kind] — late / absent.
  Future<void> lessonNotice(String groupId, String kind);

  /// Онлайн-урок начался: [url] становится ссылкой группы и уходит ученикам;
  /// sent — скольким.
  Future<({Group group, int sent})> startOnlineLesson(
    String groupId,
    String url,
  );

  /// Абонемент: [lessons] оплаченных занятий с сегодняшнего дня; 0 — снять.
  Future<void> setPackage(String groupId, String studentId, int lessons);
}
