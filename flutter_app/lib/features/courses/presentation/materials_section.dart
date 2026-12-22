import 'package:file_picker/file_picker.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:lucide_icons_flutter/lucide_icons.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../../core/localization/l10n.dart';
import '../../../core/network/error_message.dart';
import '../domain/course.dart';
import 'courses_providers.dart';
import 'text_dialog.dart';

/// «Материалы» под видео: ученик открывает файлы урока, репетитор ещё и
/// прикрепляет (фото, PDF, Word, PowerPoint до 20 МБ) и убирает их.
class MaterialsSection extends ConsumerStatefulWidget {
  const MaterialsSection({
    super.key,
    required this.groupId,
    required this.courseId,
    required this.lessonId,
    required this.files,
    required this.isOwner,
    required this.onChanged,
  });

  final String groupId;
  final String courseId;
  final String lessonId;
  final List<LessonMaterial> files;
  final bool isOwner;

  /// Файлы урока после прикрепления или удаления.
  final ValueChanged<List<LessonMaterial>> onChanged;

  @override
  ConsumerState<MaterialsSection> createState() => _MaterialsSectionState();
}

class _MaterialsSectionState extends ConsumerState<MaterialsSection> {
  bool _busy = false;

  /// Действие и свежий список файлов урока с сервера (с новыми ссылками).
  Future<void> _change(Future<void> Function() action) async {
    final messenger = ScaffoldMessenger.of(context);
    setState(() => _busy = true);
    try {
      await action();
      final api = ref.read(coursesApiProvider);
      final course = await api.get(widget.groupId, widget.courseId);
      final lesson = [
        for (final m in course.modules) ...m.lessons,
      ].where((l) => l.id == widget.lessonId).firstOrNull;
      widget.onChanged(lesson?.files ?? const []);
    } catch (e) {
      messenger.showSnackBar(SnackBar(content: Text(userErrorMessage(e))));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _attach() async {
    final res = await FilePicker.pickFiles(
      type: FileType.custom,
      allowedExtensions: const [
        'pdf',
        'doc',
        'docx',
        'pptx',
        'jpg',
        'jpeg',
        'png',
      ],
      withData: kIsWeb,
    );
    final f = res?.files.single;
    if (f == null) return;
    final api = ref.read(coursesApiProvider);
    await _change(() async {
      final id = await api.uploadMaterial(
        path: kIsWeb ? null : f.path,
        bytes: kIsWeb ? f.bytes : null,
        name: f.name,
      );
      await api.attachFile(
        widget.groupId,
        widget.courseId,
        widget.lessonId,
        id,
      );
    });
  }

  Future<void> _detach(LessonMaterial m) async {
    if (!await confirmDelete(context, m.name)) return;
    final api = ref.read(coursesApiProvider);
    await _change(
      () => api.detachFile(
        widget.groupId,
        widget.courseId,
        widget.lessonId,
        m.id,
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    if (widget.files.isEmpty && !widget.isOwner) return const SizedBox.shrink();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          l10n.lessonMaterials,
          style: Theme.of(context).textTheme.titleMedium,
        ),
        for (final m in widget.files)
          Semantics(
            container: true,
            identifier: 'lesson.material',
            child: ListTile(
              contentPadding: EdgeInsets.zero,
              leading: Icon(_icon(m.mimeType)),
              title: Text(m.name),
              subtitle: Text(formatSize(l10n, m.sizeBytes)),
              trailing: widget.isOwner
                  ? IconButton(
                      tooltip: l10n.delete,
                      icon: const Icon(LucideIcons.x, size: 20),
                      onPressed: _busy ? null : () => _detach(m),
                    )
                  : const Icon(LucideIcons.download, size: 20),
              onTap: m.url == null
                  ? null
                  : () => launchUrl(
                      Uri.parse(m.url!),
                      mode: LaunchMode.externalApplication,
                    ),
            ),
          ),
        if (widget.isOwner)
          Semantics(
            container: true,
            identifier: 'lesson.attach',
            child: OutlinedButton.icon(
              icon: _busy
                  ? const SizedBox(
                      width: 16,
                      height: 16,
                      child: CircularProgressIndicator(strokeWidth: 2),
                    )
                  : const Icon(LucideIcons.paperclip, size: 18),
              label: Text(l10n.lessonAttach),
              onPressed: _busy ? null : _attach,
            ),
          ),
      ],
    );
  }
}

IconData _icon(String mime) => switch (mime) {
  'application/pdf' => LucideIcons.fileText,
  'image/jpeg' || 'image/png' => LucideIcons.image,
  'application/vnd.openxmlformats-officedocument.presentationml.presentation' =>
    LucideIcons.presentation,
  _ => LucideIcons.file,
};

/// 1 536 → «2 КБ», 3 400 000 → «3,2 МБ».
String formatSize(AppLocalizations l10n, int bytes) {
  if (bytes < 1 << 20) return l10n.fileSizeKb((bytes / 1024).ceil());
  final mb = (bytes / (1 << 20) * 10).round() / 10;
  return l10n.fileSizeMb(mb);
}
