import 'dart:convert';
import 'package:hive/hive.dart';
import '../../../domain/entities/user.dart';
import '../database/app_database.dart';
import '../entities/cached_user.dart';

/// Data Access Object for cached users
class UserDao {
  Box<CachedUser> get _box => AppDatabase.users;

  /// TTL for other users' profiles (24 hours)
  static const Duration otherUserTtl = Duration(hours: 24);

  /// Get the current logged-in user's profile
  Future<CachedUser?> getCurrentUser() async {
    return _box.get(CachedUser.currentUserKey);
  }

  /// Save the current user's profile
  Future<void> saveCurrentUser(CachedUser user) async {
    user.isCurrentUser = true;
    await _box.put(CachedUser.currentUserKey, user);
  }

  /// Get a user by ID
  Future<CachedUser?> getUser(String userId) async {
    return _box.get(userId);
  }

  /// Get a user if not stale (within TTL)
  Future<CachedUser?> getUserIfFresh(String userId, {Duration? ttl}) async {
    final user = _box.get(userId);
    if (user == null) return null;
    if (user.isStale(ttl ?? otherUserTtl)) return null;
    return user;
  }

  /// Save a user (other user's profile)
  Future<void> saveUser(CachedUser user) async {
    await _box.put(user.id, user);
  }

  /// Save multiple users
  Future<void> saveUsers(List<CachedUser> users) async {
    final entries = <String, CachedUser>{};
    for (final user in users) {
      entries[user.id] = user;
    }
    await _box.putAll(entries);
  }

  /// Update a user's online status
  Future<void> updateOnlineStatus(String userId, bool isOnline) async {
    final user = _box.get(userId);
    if (user != null) {
      user.isOnline = isOnline;
      user.cachedAt = DateTime.now();
      await user.save();
    }
  }

  /// Update connection status with a user
  Future<void> updateConnectionStatus(
    String userId,
    String? connectionStatus,
    String? chatId,
  ) async {
    final user = _box.get(userId);
    if (user != null) {
      user.connectionStatus = connectionStatus;
      user.chatId = chatId;
      user.cachedAt = DateTime.now();
      await user.save();
    }
  }

  /// Delete a user from cache
  Future<void> deleteUser(String userId) async {
    await _box.delete(userId);
  }

  /// Clear expired user caches (older than TTL)
  Future<int> clearExpiredUsers({Duration? ttl}) async {
    final maxAge = ttl ?? otherUserTtl;
    final keysToDelete = <dynamic>[];

    for (final entry in _box.toMap().entries) {
      // Don't delete current user
      if (entry.key == CachedUser.currentUserKey) continue;
      if (entry.value.isStale(maxAge)) {
        keysToDelete.add(entry.key);
      }
    }

    await _box.deleteAll(keysToDelete);
    return keysToDelete.length;
  }

  /// Clear current user (on logout)
  Future<void> clearCurrentUser() async {
    await _box.delete(CachedUser.currentUserKey);
  }

  /// Clear all users
  Future<void> clearAll() async {
    await _box.clear();
  }

  /// Get cached user count (excluding current user)
  int getCachedUserCount() {
    return _box.length - (_box.containsKey(CachedUser.currentUserKey) ? 1 : 0);
  }
}

// Extension methods to convert between CachedUser and User entity
extension CachedUserMapper on CachedUser {
  /// Convert CachedUser to domain User entity
  User toEntity() {
    return User(
      id: id,
      username: username,
      email: email,
      displayName: displayName,
      bio: bio ?? '',
      profilePictureUrl: profilePictureUrl ?? '',
      nativeLanguage: nativeLanguage,
      learningLanguages: _parseLearningLanguages(),
      fluencyLevels: _parseFluencyLevels(),
      interests: _parseInterests(),
      emailVerified: emailVerified,
      ageVerified: ageVerified,
      phoneVerified: phoneVerified,
      profileCompletion: profileCompletion,
      createdAt: createdAt,
      isOnline: isOnline,
      notificationPrefs: _parseNotificationPrefs(),
      privacySettings: _parsePrivacySettings(),
      connectionStatus: connectionStatus,
      chatId: chatId,
    );
  }

  List<String> _parseLearningLanguages() {
    if (learningLanguagesJson == null || learningLanguagesJson!.isEmpty) {
      return [];
    }
    try {
      return List<String>.from(jsonDecode(learningLanguagesJson!));
    } catch (_) {
      return [];
    }
  }

  Map<String, String> _parseFluencyLevels() {
    if (fluencyLevelsJson == null || fluencyLevelsJson!.isEmpty) return {};
    try {
      return Map<String, String>.from(jsonDecode(fluencyLevelsJson!));
    } catch (_) {
      return {};
    }
  }

  List<String> _parseInterests() {
    if (interestsJson == null || interestsJson!.isEmpty) return [];
    try {
      return List<String>.from(jsonDecode(interestsJson!));
    } catch (_) {
      return [];
    }
  }

  NotificationPrefs _parseNotificationPrefs() {
    if (notificationPrefsJson == null || notificationPrefsJson!.isEmpty) {
      return const NotificationPrefs();
    }
    try {
      return NotificationPrefs.fromJson(jsonDecode(notificationPrefsJson!));
    } catch (_) {
      return const NotificationPrefs();
    }
  }

  PrivacySettings _parsePrivacySettings() {
    if (privacySettingsJson == null || privacySettingsJson!.isEmpty) {
      return const PrivacySettings();
    }
    try {
      return PrivacySettings.fromJson(jsonDecode(privacySettingsJson!));
    } catch (_) {
      return const PrivacySettings();
    }
  }
}

extension UserToCached on User {
  /// Convert domain User entity to CachedUser
  CachedUser toCached({bool isCurrentUser = false}) {
    return CachedUser(
      id: id,
      username: username,
      email: email,
      displayName: displayName.isNotEmpty ? displayName : username,
      bio: bio,
      profilePictureUrl: profilePictureUrl,
      nativeLanguage: nativeLanguage,
      learningLanguagesJson:
          learningLanguages.isNotEmpty ? jsonEncode(learningLanguages) : null,
      fluencyLevelsJson:
          fluencyLevels.isNotEmpty ? jsonEncode(fluencyLevels) : null,
      interestsJson: interests.isNotEmpty ? jsonEncode(interests) : null,
      emailVerified: emailVerified,
      ageVerified: ageVerified,
      phoneVerified: phoneVerified,
      profileCompletion: profileCompletion,
      createdAt: createdAt,
      isOnline: isOnline,
      notificationPrefsJson: jsonEncode(notificationPrefs.toJson()),
      privacySettingsJson: jsonEncode(privacySettings.toJson()),
      connectionStatus: connectionStatus,
      chatId: chatId,
      isCurrentUser: isCurrentUser,
    );
  }
}
