import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../../core/localization/l10n.dart';
import '../../../../core/router/routes.dart';
import '../../../../core/theme/colors.dart';
import '../../domain/entities/quiz.dart';

/// Тест в общем списке заданий. Ученику — сколько попыток и лучший
/// результат; репетитору — опубликован ли.
class QuizListItem extends StatelessWidget {
  const QuizListItem({
    super.key,
    required this.quiz,
    required this.isTeacher,
    required this.groupId,
  });

  final Quiz quiz;
  final bool isTeacher;
  final String groupId;

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final theme = Theme.of(context);
    final (status, color) = isTeacher ? _forTeacher(l10n) : _forStudent(l10n);
    return Card(
      margin: const EdgeInsets.only(bottom: 8),
      child: ListTile(
        onTap: () => context.push(Routes.quiz(groupId, quiz.id)),
        leading: Icon(LucideIcons.clipboardCheck, color: color),
        title: Text(quiz.title, style: theme.textTheme.titleMedium),
        subtitle: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(l10n.createQuizItem, style: theme.textTheme.bodySmall),
            Text(
              status,
              style: TextStyle(color: color, fontWeight: FontWeight.w600),
            ),
          ],
        ),
      ),
    );
  }

  (String, Color) _forTeacher(AppLocalizations l10n) => quiz.isPublished
      ? (l10n.published, AppColors.success)
      : (l10n.draft, Colors.orange);

  (String, Color) _forStudent(AppLocalizations l10n) {
    final done = [
      for (final a in quiz.myAttempts)
        if (a.percent != null) a.percent!,
    ];
    if (done.isEmpty) return (l10n.quizNotTaken, Colors.blue);
    final best = done.reduce((a, b) => a > b ? a : b);
    return (
      l10n.quizAttemptsBest(quiz.myAttempts.length, quiz.maxAttempts, best),
      best >= 50 ? AppColors.success : Colors.orange,
    );
  }
}
