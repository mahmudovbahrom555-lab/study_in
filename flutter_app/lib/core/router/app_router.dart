import 'package:flutter/foundation.dart';
import 'package:go_router/go_router.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../features/auth/presentation/pages/child_picker_page.dart';
import '../../features/auth/presentation/pages/splash_page.dart';
import '../../features/auth/presentation/pages/phone_page.dart';
import '../../features/auth/presentation/pages/verify_page.dart';
import '../../features/auth/presentation/pages/role_select_page.dart';
import '../../features/auth/presentation/pages/profile_setup_page.dart';
import '../../features/auth/presentation/providers/auth_provider.dart';
import '../../features/feed/presentation/pages/feed_page.dart';
import '../../features/groups/presentation/pages/group_detail_page.dart';
import '../../features/groups/presentation/pages/group_search_page.dart';
import '../../features/groups/presentation/pages/join_group_page.dart';
import '../../features/groups/presentation/pending_join.dart';
import '../../features/parents/presentation/parent_invite.dart';
import '../../features/quizzes/presentation/pages/quiz_stats_page.dart';
import '../../features/quizzes/presentation/pages/quizzes_page.dart';
import '../../features/quizzes/presentation/pages/quiz_detail_page.dart';
import '../../features/quizzes/presentation/pages/quiz_attempt_page.dart';
import '../../features/grades/presentation/pages/grades_page.dart';
import '../../features/attendance/presentation/pages/attendance_page.dart';
import '../../features/assignments/presentation/pages/assignment_page.dart';
import '../../features/assignments/presentation/pages/assignments_page.dart';
import '../../features/home/presentation/pages/home_shell.dart';
import '../../features/ai/presentation/pages/ai_insights_page.dart';
import '../../features/ai/presentation/pages/student_progress_page.dart';
import '../../features/notifications/presentation/pages/notifications_page.dart';
import '../../features/reports/presentation/pages/parent_roi_page.dart';
import '../../features/reports/presentation/pages/owner_risk_page.dart';
import '../../features/auth/presentation/pages/account_page.dart';
import '../remote_config/update_required_page.dart';
import 'routes.dart';

final routerProvider = Provider<GoRouter>((ref) {
  // GoRouter создаётся один раз: пересоздание при смене authProvider
  // сбрасывает навигацию на splash и зацикливает checkAuth().
  final refresh = ValueNotifier(0);
  ref.listen(authProvider, (_, __) => refresh.value++);
  ref.onDispose(refresh.dispose);

  return GoRouter(
    initialLocation: Routes.splash,
    refreshListenable: refresh,
    redirect: (context, state) {
      final authState = ref.read(authProvider);
      final isAuth = authState.isAuthenticated;
      final isLoading = authState.isLoading;
      final loc = state.matchedLocation;

      // Ссылка-приглашение: код ждёт входа, главный экран откроет карточку.
      if (loc.startsWith('/join/')) {
        pendingJoinCode = state.pathParameters['code'];
        return Routes.splash;
      }
      // Ссылка ученика для родителя: привяжем после входа.
      if (loc.startsWith('/parent/')) {
        pendingParentCode = state.pathParameters['code'];
        return Routes.splash;
      }

      if (isLoading) return null;

      final publicRoutes = {
        Routes.splash,
        Routes.updateRequired,
        Routes.phone,
        Routes.verify,
      };
      if (!isAuth && !publicRoutes.contains(loc)) return Routes.phone;

      return null;
    },
    routes: [
      GoRoute(path: Routes.splash, builder: (_, __) => const SplashPage()),
      GoRoute(
        path: Routes.updateRequired,
        builder: (_, __) => const UpdateRequiredPage(),
      ),
      GoRoute(path: Routes.phone, builder: (_, __) => const PhonePage()),
      GoRoute(
        path: Routes.verify,
        builder: (_, state) {
          // Экран кода пересобирается при каждой смене входа (refresh), и
          // extra тогда может прийти пустым. Подменять его другим экраном
          // нельзя: пропадёт переход после входа (так было в #23 — после
          // кода из Telegram приложение оставалось на «Sign in»). Тот же тип
          // виджета сохраняет State с уже полученными phone и sent.
          final args = state.extra as VerifyArgs?;
          return VerifyPage(
            phone: args?.phone ?? '',
            sent: args?.sent ?? VerifyPage.noResult,
          );
        },
      ),
      GoRoute(
        path: Routes.roleSelect,
        builder: (_, __) => const RoleSelectPage(),
      ),
      GoRoute(
        path: Routes.profileSetup,
        builder: (_, __) => const ProfileSetupPage(),
      ),
      GoRoute(
        path: Routes.childPicker,
        builder: (_, __) => const ChildPickerPage(),
      ),
      GoRoute(path: '/join/:code', builder: (_, __) => const SplashPage()),
      GoRoute(path: '/parent/:code', builder: (_, __) => const SplashPage()),
      GoRoute(
        path: '/join-group/:code',
        builder: (_, state) =>
            JoinGroupPage(code: state.pathParameters['code']!),
      ),
      GoRoute(
        path: Routes.groupSearch,
        builder: (_, __) => const GroupSearchPage(),
      ),
      GoRoute(path: Routes.home, builder: (_, __) => const HomeShell()),
      GoRoute(path: Routes.groups, builder: (_, __) => const HomeShell()),
      GoRoute(
        path: '/groups/:id',
        builder: (_, state) =>
            GroupDetailPage(groupId: state.pathParameters['id']!),
      ),
      GoRoute(
        path: '/groups/:id/feed',
        builder: (_, state) => FeedPage(groupId: state.pathParameters['id']!),
      ),
      GoRoute(
        path: '/groups/:id/assignments',
        builder: (_, state) =>
            AssignmentsPage(groupId: state.pathParameters['id']!),
      ),
      GoRoute(
        path: '/groups/:id/assignments/:assignmentId',
        builder: (_, state) => AssignmentPage(
          groupId: state.pathParameters['id']!,
          assignmentId: state.pathParameters['assignmentId']!,
        ),
      ),
      GoRoute(
        path: '/groups/:id/quizzes',
        builder: (_, state) =>
            QuizzesPage(groupId: state.pathParameters['id']!),
      ),
      GoRoute(
        path: '/groups/:groupId/quizzes/:quizId',
        builder: (_, state) => QuizDetailPage(
          groupId: state.pathParameters['groupId']!,
          quizId: state.pathParameters['quizId']!,
        ),
      ),
      GoRoute(
        path: '/groups/:groupId/quizzes/:quizId/stats',
        builder: (_, state) => QuizStatsPage(
          groupId: state.pathParameters['groupId']!,
          quizId: state.pathParameters['quizId']!,
        ),
      ),
      GoRoute(
        path: '/groups/:groupId/quizzes/:quizId/attempt',
        builder: (_, state) => QuizAttemptPage(
          groupId: state.pathParameters['groupId']!,
          quizId: state.pathParameters['quizId']!,
        ),
      ),
      GoRoute(
        path: '/groups/:id/grades',
        builder: (_, state) => GradesPage(
          groupId: state.pathParameters['id']!,
          isTeacher: (state.uri.queryParameters['role'] ?? '') == 'teacher',
        ),
      ),
      GoRoute(
        path: '/groups/:id/attendance',
        builder: (_, state) => AttendancePage(
          groupId: state.pathParameters['id']!,
          isTeacher: (state.uri.queryParameters['role'] ?? '') == 'teacher',
        ),
      ),
      GoRoute(
        path: '/groups/:groupId/ai-insights',
        builder: (_, state) =>
            AiInsightsPage(groupId: state.pathParameters['groupId']!),
      ),
      GoRoute(
        path: '/groups/:groupId/students/:studentId/progress',
        builder: (_, state) => StudentProgressPage(
          groupId: state.pathParameters['groupId']!,
          studentId: state.pathParameters['studentId']!,
        ),
      ),
      GoRoute(
        path: Routes.notifications,
        builder: (_, __) => const NotificationsPage(),
      ),
      GoRoute(path: Routes.account, builder: (_, __) => const AccountPage()),
      GoRoute(
        path: '/parent/children/:studentId/groups/:groupId/roi',
        builder: (_, state) => ParentRoiPage(
          studentId: state.pathParameters['studentId']!,
          groupId: state.pathParameters['groupId']!,
          studentName: state.uri.queryParameters['name'],
        ),
      ),
      GoRoute(
        path: Routes.ownerRisk,
        builder: (_, __) => const OwnerRiskPage(),
      ),
    ],
  );
});
