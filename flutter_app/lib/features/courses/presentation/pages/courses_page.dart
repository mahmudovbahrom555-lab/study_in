import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';

import '../../../../core/localization/l10n.dart';
import '../../../../core/network/error_message.dart';
import '../../../../core/widgets/error_view.dart';
import '../courses_providers.dart';
import '../text_dialog.dart';
import 'course_page.dart';

/// Курсы группы: ученику — опубликованные с его прогрессом, репетитору — все.
class CoursesPage extends ConsumerWidget {
  const CoursesPage({super.key, required this.groupId, required this.isOwner});

  final String groupId;
  final bool isOwner;

  Future<void> _create(BuildContext context, WidgetRef ref) async {
    final l10n = context.l10n;
    final title = await askText(
      context,
      title: l10n.courseNew,
      fields: [l10n.courseTitleHint],
    );
    if (title == null || !context.mounted) return;
    try {
      final id = await ref.read(coursesApiProvider).create(groupId, title[0]);
      ref.invalidate(coursesProvider(groupId));
      if (!context.mounted) return;
      await Navigator.of(context).push(
        MaterialPageRoute<void>(
          builder: (_) =>
              CoursePage(groupId: groupId, courseId: id, isOwner: true),
        ),
      );
    } catch (e) {
      if (!context.mounted) return;
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text(userErrorMessage(e))));
    }
  }

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = context.l10n;
    final courses = ref.watch(coursesProvider(groupId));
    return Scaffold(
      appBar: AppBar(title: Text(l10n.coursesTitle)),
      floatingActionButton: isOwner
          ? Semantics(
              container: true,
              identifier: 'courses.add',
              child: FloatingActionButton(
                onPressed: () => _create(context, ref),
                child: const Icon(LucideIcons.plus),
              ),
            )
          : null,
      body: courses.when(
        loading: () => const Center(child: CircularProgressIndicator()),
        error: (e, _) => ErrorView(
          error: e,
          onRetry: () => ref.invalidate(coursesProvider(groupId)),
        ),
        data: (list) => list.isEmpty
            ? Center(child: Text(l10n.coursesEmpty))
            : ListView(
                padding: const EdgeInsets.all(16),
                children: [
                  for (final c in list)
                    Card(
                      child: ListTile(
                        leading: const Icon(LucideIcons.graduationCap),
                        title: Text(c.title),
                        subtitle: Text(
                          isOwner
                              ? (c.published
                                    ? l10n.courseLessons(c.total)
                                    : l10n.courseDraft)
                              : l10n.courseProgress(c.done, c.total),
                        ),
                        trailing: !isOwner && c.total > 0 && c.done == c.total
                            ? const Icon(
                                LucideIcons.circleCheck,
                                color: Colors.green,
                              )
                            : null,
                        onTap: () async {
                          await Navigator.of(context).push(
                            MaterialPageRoute<void>(
                              builder: (_) => CoursePage(
                                groupId: groupId,
                                courseId: c.id,
                                isOwner: isOwner,
                              ),
                            ),
                          );
                          ref.invalidate(coursesProvider(groupId));
                        },
                      ),
                    ),
                ],
              ),
      ),
    );
  }
}
