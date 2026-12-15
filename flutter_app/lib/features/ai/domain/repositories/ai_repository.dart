import '../entities/class_insights.dart';

abstract class AiRepository {
  Future<ClassInsights> classInsights(String groupId);
  Future<StudentProgress> studentProgress(String groupId, String studentId);
  Future<void> submitQuestionFeedback(
    String questionId, {
    required bool accepted,
  });
  Future<void> recordRecommendationAction(
    String recId, {
    required String status,
    String action,
  });
  Future<String> explainRecommendation(String recId);
  Future<Gamification> myGamification();
}
