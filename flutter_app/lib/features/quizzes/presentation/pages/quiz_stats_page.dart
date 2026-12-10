import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../../core/localization/l10n.dart';
import '../../../../core/widgets/error_view.dart';
import '../../domain/entities/quiz.dart';
import '../providers/quizzes_provider.dart';

final _statsProvider = FutureProvider.autoDispose
    .family<QuizStats, ({String groupId, String quizId})>(
      (ref, p) =>
          ref.watch(quizzesRepositoryProvider(p.groupId)).stats(p.quizId),
    );

/// Результаты теста для репетитора: кто прошёл, средний балл и вопросы,
/// на которые чаще всего отвечают неверно (их стоит объяснить ещё раз).
class QuizStatsPage extends ConsumerWidget {
  const QuizStatsPage({super.key, required this.groupId, required this.quizId});

  final String groupId;
  final String quizId;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final key = (groupId: groupId, quizId: quizId);
    final state = ref.watch(_statsProvider(key));
    return Scaffold(
      appBar: AppBar(title: Text(context.l10n.quizResults)),
      body: state.when(
        loading: () => const Center(child: CircularProgressIndicator()),
        error: (e, _) => ErrorView(
          error: e,
          onRetry: () => ref.invalidate(_statsProvider(key)),
        ),
        data: (s) => _StatsBody(stats: s),
      ),
    );
  }
}

class _StatsBody extends StatelessWidget {
  const _StatsBody({required this.stats});

  final QuizStats stats;

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final theme = Theme.of(context);
    // Самые трудные — сверху.
    final hard = [...stats.questions]
      ..sort((a, b) {
        double r(({String body, int answered, int correct}) q) =>
            q.answered == 0 ? 1 : q.correct / q.answered;
        return r(a).compareTo(r(b));
      });
    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        Text(
          l10n.quizPassedCount(stats.students.length, stats.groupStudents),
          style: theme.textTheme.titleMedium,
        ),
        if (stats.averagePercent != null)
          Text(l10n.quizAverage(stats.averagePercent!.round())),
        const SizedBox(height: 16),
        Text(l10n.quizHardQuestions, style: theme.textTheme.titleMedium),
        for (final q in hard)
          ListTile(
            contentPadding: EdgeInsets.zero,
            title: Text(q.body, maxLines: 2, overflow: TextOverflow.ellipsis),
            trailing: Text(
              q.answered == 0
                  ? '—'
                  : '${(q.correct * 100 / q.answered).round()}%',
              style: theme.textTheme.titleSmall,
            ),
            subtitle: Text(l10n.quizCorrectOf(q.correct, q.answered)),
          ),
        const SizedBox(height: 16),
        Text(l10n.quizStudents, style: theme.textTheme.titleMedium),
        for (final s in stats.students)
          ListTile(
            contentPadding: EdgeInsets.zero,
            title: Text(s.name.isEmpty ? '—' : s.name),
            // Все попытки по порядку: видно, вырос ли результат.
            subtitle: Text(
              s.history.isEmpty
                  ? l10n.attemptsChip(s.attempts)
                  : l10n.quizAttemptsHistory(
                      s.history
                          .map((a) => a.percent == null ? '…' : '${a.percent}%')
                          .join(' → '),
                    ),
            ),
            trailing: Text('${s.best} / ${s.maxScore}'),
          ),
      ],
    );
  }
}
