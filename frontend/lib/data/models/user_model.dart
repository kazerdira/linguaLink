import '../../domain/entities/user.dart';

class UserModel extends User {
  const UserModel({
    required super.id,
    required super.username,
    required super.email,
    super.displayName,
    super.bio,
    super.profilePictureUrl,
    super.nativeLanguage,
    super.learningLanguages,
    super.fluencyLevels,
    super.interests,
    super.emailVerified,
    super.ageVerified,
    super.phoneVerified,
    super.profileCompletion,
    required super.createdAt,
    super.isOnline,
    super.notificationPrefs,
    super.privacySettings,
    super.connectionStatus,
    super.chatId,
  });

  factory UserModel.fromJson(Map<String, dynamic> json) {
    return UserModel(
      id: json['id'] ?? '',
      username: json['username'] ?? '',
      email: json['email'] ?? '',
      displayName: json['display_name'] ?? '',
      bio: json['bio'] ?? '',
      profilePictureUrl: json['profile_picture_url'] ?? '',
      nativeLanguage: json['native_language'],
      learningLanguages: json['learning_languages'] != null
          ? List<String>.from(json['learning_languages'])
          : [],
      fluencyLevels: json['fluency_levels'] != null
          ? Map<String, String>.from(json['fluency_levels'])
          : {},
      interests:
          json['interests'] != null ? List<String>.from(json['interests']) : [],
      emailVerified: json['email_verified'] ?? false,
      ageVerified: json['age_verified'] ?? false,
      phoneVerified: json['phone_verified'] ?? false,
      profileCompletion: json['profile_completion'] ?? 0,
      createdAt: json['created_at'] != null
          ? DateTime.parse(json['created_at'])
          : DateTime.now(),
      isOnline: json['online'] ?? false,
      notificationPrefs: NotificationPrefs.fromJson(json['notification_prefs']),
      privacySettings: PrivacySettings.fromJson(json['privacy_settings']),
      connectionStatus: json['connection_status'],
      chatId: json['chat_id'],
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'id': id,
      'username': username,
      'email': email,
      'display_name': displayName,
      'bio': bio,
      'profile_picture_url': profilePictureUrl,
      'native_language': nativeLanguage,
      'learning_languages': learningLanguages,
      'fluency_levels': fluencyLevels,
      'interests': interests,
      'email_verified': emailVerified,
      'age_verified': ageVerified,
      'phone_verified': phoneVerified,
      'profile_completion': profileCompletion,
      'created_at': createdAt.toIso8601String(),
      'notification_prefs': notificationPrefs.toJson(),
      'privacy_settings': privacySettings.toJson(),
    };
  }
}
