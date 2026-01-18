import '../../core/network/api_client.dart';
import '../../core/network/api_exception.dart';
import '../../domain/entities/user.dart';
import '../../domain/repositories/i_user_repository.dart';
import '../local/dao/user_dao.dart';
import '../models/user_model.dart';

class UserRepository implements IUserRepository {
  final ApiClient _apiClient;
  final UserDao _userDao;

  UserRepository({
    ApiClient? apiClient,
    UserDao? userDao,
  })  : _apiClient = apiClient ?? ApiClient(),
        _userDao = userDao ?? UserDao();

  @override
  Future<User> getProfile(String userId) async {
    // Check if it's the current user
    final currentUser = await _userDao.getCurrentUser();
    if (currentUser != null && currentUser.id == userId) {
      // Return cached current user, refresh in background
      _refreshProfileInBackground(userId, isCurrentUser: true);
      return currentUser.toEntity();
    }

    // Check cache for other users (with TTL)
    final cached = await _userDao.getUserIfFresh(userId);
    if (cached != null) {
      // Refresh in background to catch if user has blocked us
      _refreshProfileInBackground(userId, isCurrentUser: false);
      return cached.toEntity();
    }

    // Fetch from network
    try {
      final data = await _apiClient.getUserProfile(userId);
      final user = UserModel.fromJson(data);

      // Cache the result
      await _userDao.saveUser(user.toCached());

      return user;
    } on ApiException catch (e) {
      // If user not found (could be blocked or deleted), clear from cache
      if (e.statusCode == 404) {
        await _userDao.deleteUser(userId);
      }
      rethrow;
    }
  }

  /// Refresh profile in background
  void _refreshProfileInBackground(String userId,
      {bool isCurrentUser = false}) async {
    try {
      final data = await _apiClient.getUserProfile(userId);
      final user = UserModel.fromJson(data);
      if (isCurrentUser) {
        await _userDao.saveCurrentUser(user.toCached(isCurrentUser: true));
      } else {
        await _userDao.saveUser(user.toCached());
      }
    } on ApiException catch (e) {
      // If user not found (blocked or deleted), clear from cache
      if (e.statusCode == 404 && !isCurrentUser) {
        await _userDao.deleteUser(userId);
        print('🚫 User $userId no longer accessible, removed from cache');
      }
    } catch (e) {
      print('⚠️ Background profile refresh failed: $e');
    }
  }

  @override
  Future<User> updateProfile({
    String? displayName,
    String? bio,
    String? nativeLanguage,
    List<String>? learningLanguages,
    Map<String, String>? fluencyLevels,
    List<String>? interests,
  }) async {
    final data = await _apiClient.updateProfile(
      displayName: displayName,
      bio: bio,
      nativeLanguage: nativeLanguage,
      learningLanguages: learningLanguages,
      fluencyLevels: fluencyLevels,
      interests: interests,
    );
    final user = UserModel.fromJson(data);

    // Update current user cache
    await _userDao.saveCurrentUser(user.toCached(isCurrentUser: true));

    return user;
  }

  @override
  Future<List<User>> searchUsers(
    String query, {
    int? limit,
    int? offset,
  }) async {
    // Search is always from network (no caching for search results)
    final data = await _apiClient.searchUsers(
      query: query,
      limit: limit ?? 20,
      offset: offset ?? 0,
    );
    final users = data['users'] as List? ?? [];
    final result = users.map((json) => UserModel.fromJson(json)).toList();

    // Cache users from search results for quick profile viewing later
    if (result.isNotEmpty) {
      await _userDao.saveUsers(result.map((u) => u.toCached()).toList());
    }

    return result;
  }

  /// Get cached current user (synchronous check for local data)
  Future<User?> getCachedCurrentUser() async {
    final cached = await _userDao.getCurrentUser();
    return cached?.toEntity();
  }

  /// Save current user to cache (called after login)
  Future<void> cacheCurrentUser(User user) async {
    await _userDao.saveCurrentUser(user.toCached(isCurrentUser: true));
  }

  /// Clear current user cache (called on logout)
  Future<void> clearCurrentUserCache() async {
    await _userDao.clearCurrentUser();
  }
}
