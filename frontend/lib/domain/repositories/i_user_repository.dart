import '../entities/user.dart';

abstract class IUserRepository {
  Future<User> getProfile(String userId);
  Future<User> updateProfile({
    String? displayName,
    String? bio,
    String? nativeLanguage,
    List<String>? learningLanguages,
    Map<String, String>? fluencyLevels,
    List<String>? interests,
  });
  Future<List<User>> searchUsers(String query,
      {int limit = 20, int offset = 0});
}
