import 'child_summary.dart';

/// Что с заданием у ребёнка — одно состояние, без противоречий.
enum ChildAssignmentState { graded, submitted, overdue, pending }

ChildAssignmentState childAssignmentStatus(ChildAssignment a) {
  if (a.grade != null) return ChildAssignmentState.graded;
  if (a.submittedAt != null) return ChildAssignmentState.submitted;
  if (a.overdue) return ChildAssignmentState.overdue;
  return ChildAssignmentState.pending;
}
