import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/network/api_client.dart';
import '../data/courses_api.dart';
import '../domain/course.dart';

final coursesApiProvider = Provider<CoursesApi>(
  (ref) => CoursesApi(ref.watch(dioProvider)),
);

final coursesProvider = FutureProvider.autoDispose
    .family<List<CourseSummary>, String>(
      (ref, groupId) => ref.watch(coursesApiProvider).list(groupId),
    );

final courseProvider = FutureProvider.autoDispose
    .family<CourseDetail, ({String groupId, String courseId})>(
      (ref, k) => ref.watch(coursesApiProvider).get(k.groupId, k.courseId),
    );

final courseProgressProvider = FutureProvider.autoDispose
    .family<List<StudentProgress>, ({String groupId, String courseId})>(
      (ref, k) =>
          ref.watch(coursesApiProvider).studentsProgress(k.groupId, k.courseId),
    );
