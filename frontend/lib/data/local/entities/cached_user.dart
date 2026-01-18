import 'package:hive/hive.dart';

part 'cached_user.g.dart';

/// Cached user entity for local storage
/// Mirrors the User domain entity with cache metadata
@HiveType(typeId: 2)
class CachedUser extends HiveObject {
  @HiveField(0)
  String id;

  @HiveField(1)
  String username;

  @HiveField(2)
  String email;

  @HiveField(3)
  String displayName;

  @HiveField(4)
  String? bio;

  @HiveField(5)
  String? profilePictureUrl;

  @HiveField(6)
  String? nativeLanguage;

  /// JSON serialized list of learning languages
  @HiveField(7)
  String? learningLanguagesJson;

  /// JSON serialized map of fluency levels
  @HiveField(8)
  String? fluencyLevelsJson;

  /// JSON serialized list of interests
  @HiveField(9)
  String? interestsJson;

  @HiveField(10)
  bool emailVerified;

  @HiveField(11)
  bool ageVerified;

  @HiveField(12)
  bool phoneVerified;

  @HiveField(13)
  int profileCompletion;

  @HiveField(14)
  DateTime createdAt;

  @HiveField(15)
  bool isOnline;

  /// JSON serialized NotificationPrefs
  @HiveField(16)
  String? notificationPrefsJson;

  /// JSON serialized PrivacySettings
  @HiveField(17)
  String? privacySettingsJson;

  /// Connection status with current user: none, pending, connected, blocked
  @HiveField(18)
  String? connectionStatus;

  /// Chat ID if chat exists with this user
  @HiveField(19)
  String? chatId;

  /// Timestamp when this was cached
  @HiveField(20)
  DateTime cachedAt;

  /// Whether this is the current logged-in user's profile
  @HiveField(21)
  bool isCurrentUser;

  CachedUser({
    required this.id,
    required this.username,
    required this.email,
    required this.displayName,
    this.bio,
    this.profilePictureUrl,
    this.nativeLanguage,
    this.learningLanguagesJson,
    this.fluencyLevelsJson,
    this.interestsJson,
    this.emailVerified = false,
    this.ageVerified = false,
    this.phoneVerified = false,
    this.profileCompletion = 0,
    required this.createdAt,
    this.isOnline = false,
    this.notificationPrefsJson,
    this.privacySettingsJson,
    this.connectionStatus,
    this.chatId,
    DateTime? cachedAt,
    this.isCurrentUser = false,
  }) : cachedAt = cachedAt ?? DateTime.now();

  /// Check if cache is stale
  bool isStale(Duration maxAge) {
    return DateTime.now().difference(cachedAt) > maxAge;
  }

  /// Key for current user (special constant)
  static const String currentUserKey = 'current_user';

  @override
  String toString() =>
      'CachedUser(id: $id, username: $username, isCurrentUser: $isCurrentUser)';
}
