import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../../core/router/routes.dart';
import '../../../auth/presentation/providers/auth_provider.dart';
import '../../domain/entities/quiz.dart';
import '../providers/quizzes_provider.dart';
import '../widgets/create_quiz_sheet.dart';
import '../widgets/quiz_card.dart';
import '../../../../core/widgets/error_view.dart';
import '../../../../core/localization/l10n.dart';

class QuizzesPage extends ConsumerStatefulWidget {
  const QuizzesPage({super.key, required this.groupId});

  final String groupId;

  @override
  ConsumerState<QuizzesPage> createState() => _QuizzesPageState();
}

class _QuizzesPageState extends ConsumerState<QuizzesPage> {
  @override
  void initState() {
    super.initState();
    Future.microtask(
      () => ref.read(quizzesProvider(widget.groupId).notifier).load(),
    );
  }

  @override
  Widget build(BuildContext context) {
    final state = ref.watch(quizzesProvider(widget.groupId));
    // Создаёт и публикует тесты только репетитор; ученик их проходит.
    final isTeacher = ref.watch(authProvider).user?.role == 'teacher';

    return Scaffold(
      appBar: AppBar(title: Text(context.l10n.tabQuizzes)),
      floatingActionButton: isTeacher
          ? FloatingActionButton(
              tooltip: context.l10n.createQuiz,
              onPressed: () => _showCreate(context),
              child: const Icon(LucideIcons.plus),
            )
          : null,
      body: Builder(
        builder: (_) {
          if (state.isLoading && state.quizzes.isEmpty) {
            return const Center(child: CircularProgressIndicator());
          }
          if (state.error != null && state.quizzes.isEmpty) {
            return ErrorView(
              message: state.error!,
              onRetry: () =>
                  ref.read(quizzesProvider(widget.groupId).notifier).load(),
            );
          }
          if (state.quizzes.isEmpty) {
            return Center(child: Text(context.l10n.noQuizzes));
          }
          return RefreshIndicator(
            onRefresh: () =>
                ref.read(quizzesProvider(widget.groupId).notifier).load(),
            child: ListView.builder(
              padding: const EdgeInsets.symmetric(vertical: 8),
              itemCount: state.quizzes.length,
              itemBuilder: (_, i) => QuizCard(
                quiz: state.quizzes[i],
                onTap: () => context.push(
                  Routes.quiz(widget.groupId, state.quizzes[i].id),
                ),
                onTogglePublish: isTeacher
                    ? () => _togglePublish(context, state.quizzes[i])
                    : null,
              ),
            ),
          );
        },
      ),
    );
  }

  Future<void> _togglePublish(BuildContext context, Quiz quiz) async {
    final messenger = ScaffoldMessenger.of(context);
    final error = await ref
        .read(quizzesProvider(widget.groupId).notifier)
        .togglePublish(quiz);
    if (error != null) {
      messenger.showSnackBar(SnackBar(content: Text(error)));
    }
  }

  void _showCreate(BuildContext context) {
    showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      builder: (_) => CreateQuizSheet(
        onSubmit:
            ({
              required String title,
              String? description,
              int maxAttempts = 1,
              int? timeLimit,
            }) {
              ref
                  .read(quizzesProvider(widget.groupId).notifier)
                  .createQuiz(
                    title: title,
                    description: description,
                    maxAttempts: maxAttempts,
                    timeLimit: timeLimit,
                  );
            },
      ),
    );
  }
}
