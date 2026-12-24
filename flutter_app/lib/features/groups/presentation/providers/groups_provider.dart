import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:hive_flutter/hive_flutter.dart';

import '../../../../core/localization/locale_provider.dart';
import '../../../../core/network/api_client.dart';
import '../../../../core/storage/list_cache.dart';
import '../../../auth/presentation/providers/auth_provider.dart';
import '../../data/groups_api.dart';
import '../../data/groups_repository_impl.dart';
import '../../domain/entities/group.dart';
import '../../domain/entities/join_request.dart';
import '../../domain/entities/schedule_slot.dart';
import '../../domain/repositories/groups_repository.dart';
import '../../../../core/network/error_message.dart';

// ─── Providers ───────────────────────────────────────────────────────────────

final groupsRepositoryProvider = Provider<GroupsRepository>((ref) {
  final dio = ref.watch(dioProvider);
  // Кэш свой у каждого пользователя: сменился вход — пересоздаётся.
  final userId = ref.watch(authProvider.select((s) => s.user?.id));
  return GroupsRepositoryImpl(
    GroupsApi(dio),
    userId == null || !Hive.isBoxOpen(settingsBoxName)
        ? null
        : ListCache(Hive.box<dynamic>(settingsBoxName), 'groups:$userId'),
  );
});

// ─── Groups list ─────────────────────────────────────────────────────────────

class GroupsState {
  const GroupsState({
    this.groups = const [],
    this.isLoading = false,
    this.error,
  });

  final List<Group> groups;
  final bool isLoading;
  final String? error;

  GroupsState copyWith({
    List<Group>? groups,
    bool? isLoading,
    String? error,
    bool clearError = false,
  }) => GroupsState(
    groups: groups ?? this.groups,
    isLoading: isLoading ?? this.isLoading,
    error: clearError ? null : (error ?? this.error),
  );
}

class GroupsNotifier extends StateNotifier<GroupsState> {
  GroupsNotifier(this._repo) : super(const GroupsState());

  final GroupsRepository _repo;

  Future<void> load() async {
    // Сначала сохранённый список — сервер далеко, а группы меняются редко.
    if (state.groups.isEmpty) {
      final cached = _repo.cachedMyGroups();
      if (cached.isNotEmpty) state = state.copyWith(groups: cached);
    }
    state = state.copyWith(isLoading: true, clearError: true);
    try {
      final gs = await _repo.listMyGroups();
      state = state.copyWith(isLoading: false, groups: gs);
    } catch (e) {
      state = state.copyWith(isLoading: false, error: userErrorMessage(e));
    }
  }

  Future<void> createGroup({
    required String name,
    String? subject,
    String? description,
    bool isPublic = false,
    String? onlineUrl,
  }) async {
    state = state.copyWith(isLoading: true, clearError: true);
    try {
      final g = await _repo.createGroup(
        name: name,
        subject: subject,
        description: description,
        isPublic: isPublic,
        onlineUrl: onlineUrl,
      );
      state = state.copyWith(isLoading: false, groups: [g, ...state.groups]);
    } catch (e) {
      state = state.copyWith(isLoading: false, error: userErrorMessage(e));
    }
  }

  Future<void> updateGroup(
    String id, {
    required String name,
    required String subject,
    required String description,
    required bool isPublic,
    String? onlineUrl,
    bool? absenceBurns,
  }) async {
    state = state.copyWith(isLoading: true, clearError: true);
    try {
      final updated = await _repo.updateGroup(
        id,
        name: name,
        subject: subject,
        description: description,
        isPublic: isPublic,
        onlineUrl: onlineUrl,
        absenceBurns: absenceBurns,
      );
      state = state.copyWith(
        isLoading: false,
        groups: state.groups.map((g) => g.id == id ? updated : g).toList(),
      );
    } catch (e) {
      state = state.copyWith(isLoading: false, error: userErrorMessage(e));
    }
  }

  /// Онлайн-урок начался: сколько учеников получили ссылку или текст ошибки.
  Future<({int sent, String? error})> startOnlineLesson(
    String id,
    String url,
  ) async {
    try {
      final r = await _repo.startOnlineLesson(id, url);
      state = state.copyWith(
        groups: state.groups.map((g) => g.id == id ? r.group : g).toList(),
      );
      return (sent: r.sent, error: null);
    } catch (e) {
      return (sent: 0, error: userErrorMessage(e));
    }
  }

  Future<void> archiveGroup(String id) async {
    try {
      final updated = await _repo.archiveGroup(id);
      state = state.copyWith(
        groups: state.groups.map((g) => g.id == id ? updated : g).toList(),
      );
    } catch (e) {
      state = state.copyWith(error: userErrorMessage(e));
    }
  }

  Future<void> deleteGroup(String id) async {
    try {
      await _repo.deleteGroup(id);
      state = state.copyWith(
        groups: state.groups.where((g) => g.id != id).toList(),
      );
    } catch (e) {
      state = state.copyWith(error: userErrorMessage(e));
    }
  }
}

final groupsProvider = StateNotifierProvider<GroupsNotifier, GroupsState>((
  ref,
) {
  return GroupsNotifier(ref.watch(groupsRepositoryProvider));
});

// ─── Join requests ───────────────────────────────────────────────────────────

/// Карточка группы по коду из ссылки.
/// Ведёт ли текущий пользователь эту группу. По роли «teacher» этого не
/// понять: репетитор может учиться в чужой группе — там он ученик, и кнопки
/// репетитора дали бы «Нет доступа».
final isGroupOwnerProvider = Provider.family<bool, String>((ref, groupId) {
  final userId = ref.watch(authProvider.select((s) => s.user?.id));
  final group = ref
      .watch(groupsProvider)
      .groups
      .where((g) => g.id == groupId)
      .firstOrNull;
  return userId != null && group?.teacherId == userId;
});

final groupPreviewProvider = FutureProvider.autoDispose
    .family<GroupPreview, String>((ref, code) {
      final repo = ref.watch(groupsRepositoryProvider);
      return repo.previewGroup(code);
    });

/// Поиск открытых групп; пустой запрос — пустой список без похода на сервер.
final groupSearchProvider = FutureProvider.autoDispose
    .family<List<GroupPreview>, String>((ref, query) {
      if (query.isEmpty) return Future.value(const []);
      final repo = ref.watch(groupsRepositoryProvider);
      return repo.searchGroups(query);
    });

/// Ожидающие заявки ученика.
final myJoinRequestsProvider = FutureProvider.autoDispose<List<JoinRequest>>((
  ref,
) {
  final repo = ref.watch(groupsRepositoryProvider);
  return repo.myJoinRequests();
});

/// Расписание группы.
final scheduleProvider = FutureProvider.autoDispose
    .family<List<ScheduleSlot>, String>((ref, groupId) {
      final repo = ref.watch(groupsRepositoryProvider);
      return repo.schedule(groupId);
    });

/// Заявки детей, ждущие согласия родителя.
final parentConsentsProvider = FutureProvider.autoDispose<List<ParentConsent>>((
  ref,
) {
  final repo = ref.watch(groupsRepositoryProvider);
  return repo.parentConsents();
});

/// Ожидающие заявки в группу (видит только её репетитор).
final joinRequestsProvider = FutureProvider.autoDispose
    .family<List<JoinRequestItem>, String>((ref, groupId) {
      final repo = ref.watch(groupsRepositoryProvider);
      return repo.listJoinRequests(groupId);
    });

// ─── Members list ─────────────────────────────────────────────────────────────

class MembersNotifier extends StateNotifier<AsyncValue<List<GroupMember>>> {
  MembersNotifier(this._repo, this._groupId)
    : super(const AsyncValue.loading()) {
    load();
  }

  final GroupsRepository _repo;
  final String _groupId;

  Future<void> load() async {
    state = const AsyncValue.loading();
    try {
      final members = await _repo.listMembers(_groupId);
      state = AsyncValue.data(members);
    } catch (e, st) {
      state = AsyncValue.error(e, st);
    }
  }

  Future<void> removeMember(String studentId) async {
    await _repo.removeMember(_groupId, studentId);
    final current = state.valueOrNull ?? [];
    state = AsyncValue.data(
      current.where((m) => m.studentId != studentId).toList(),
    );
  }

  /// Абонемент: остаток считает сервер по посещаемости — перечитываем список.
  Future<void> setPackage(String studentId, int lessons) async {
    await _repo.setPackage(_groupId, studentId, lessons);
    await load();
  }

  Future<void> updatePayment(String studentId, PaymentStatus status) async {
    await _repo.updatePayment(_groupId, studentId, status);
    final current = state.valueOrNull ?? [];
    state = AsyncValue.data(
      current
          .map(
            (m) => m.studentId == studentId
                ? GroupMember(
                    studentId: m.studentId,
                    name: m.name,
                    phone: m.phone,
                    avatarUrl: m.avatarUrl,
                    avatarPreset: m.avatarPreset,
                    packageLessons: m.packageLessons,
                    lessonsLeft: m.lessonsLeft,
                    joinedAt: m.joinedAt,
                    paymentStatus: status,
                  )
                : m,
          )
          .toList(),
    );
  }
}

final membersProvider =
    StateNotifierProvider.family<
      MembersNotifier,
      AsyncValue<List<GroupMember>>,
      String
    >((ref, groupId) {
      return MembersNotifier(ref.watch(groupsRepositoryProvider), groupId);
    });
