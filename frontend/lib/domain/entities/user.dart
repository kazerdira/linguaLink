import 'package:equatable/equatable.dart';

/// Visibility options for privacy settings
enum ProfileVisibility {
  everyone,
  connections,
  nobody;

  String toJson() => name;

  static ProfileVisibility fromJson(String? json) {
    switch (json) {
      case 'connections':
        return ProfileVisibility.connections;
      case 'nobody':
        return ProfileVisibility.nobody;
      default:
        return ProfileVisibility.everyone;
    }
  }

  String get displayName {
    switch (this) {
      case ProfileVisibility.everyone:
        return 'Everyone';
      case ProfileVisibility.connections:
        return 'Connections Only';
      case ProfileVisibility.nobody:
        return 'Nobody';
    }
  }
}

/// Notification preferences for a user
class NotificationPrefs extends Equatable {
  final bool pushEnabled;
  final bool emailEnabled;
  final bool messageSound;
  final bool mentionSound;
  final bool connectionReqs;
  final bool groupInvites;

  const NotificationPrefs({
    this.pushEnabled = true,
    this.emailEnabled = true,
    this.messageSound = true,
    this.mentionSound = true,
    this.connectionReqs = true,
    this.groupInvites = true,
  });

  factory NotificationPrefs.fromJson(Map<String, dynamic>? json) {
    if (json == null) return const NotificationPrefs();
    return NotificationPrefs(
      pushEnabled: json['push_enabled'] ?? true,
      emailEnabled: json['email_enabled'] ?? true,
      messageSound: json['message_sound'] ?? true,
      mentionSound: json['mention_sound'] ?? true,
      connectionReqs: json['connection_reqs'] ?? true,
      groupInvites: json['group_invites'] ?? true,
    );
  }

  Map<String, dynamic> toJson() => {
        'push_enabled': pushEnabled,
        'email_enabled': emailEnabled,
        'message_sound': messageSound,
        'mention_sound': mentionSound,
        'connection_reqs': connectionReqs,
        'group_invites': groupInvites,
      };

  NotificationPrefs copyWith({
    bool? pushEnabled,
    bool? emailEnabled,
    bool? messageSound,
    bool? mentionSound,
    bool? connectionReqs,
    bool? groupInvites,
  }) {
    return NotificationPrefs(
      pushEnabled: pushEnabled ?? this.pushEnabled,
      emailEnabled: emailEnabled ?? this.emailEnabled,
      messageSound: messageSound ?? this.messageSound,
      mentionSound: mentionSound ?? this.mentionSound,
      connectionReqs: connectionReqs ?? this.connectionReqs,
      groupInvites: groupInvites ?? this.groupInvites,
    );
  }

  @override
  List<Object?> get props => [
        pushEnabled,
        emailEnabled,
        messageSound,
        mentionSound,
        connectionReqs,
        groupInvites,
      ];
}

/// Privacy settings for a user
class PrivacySettings extends Equatable {
  final ProfileVisibility profileVisibility;
  final ProfileVisibility onlineStatusVisibility;
  final ProfileVisibility lastSeenVisibility;
  final ProfileVisibility availabilityVisibility;
  final ProfileVisibility connectionsVisibility;
  final bool sendSeenReceipts;
  final bool sendTypingIndicator;
  final bool allowMessageForwarding;

  const PrivacySettings({
    this.profileVisibility = ProfileVisibility.everyone,
    this.onlineStatusVisibility = ProfileVisibility.everyone,
    this.lastSeenVisibility = ProfileVisibility.everyone,
    this.availabilityVisibility = ProfileVisibility.connections,
    this.connectionsVisibility = ProfileVisibility.connections,
    this.sendSeenReceipts = true,
    this.sendTypingIndicator = true,
    this.allowMessageForwarding = true,
  });

  factory PrivacySettings.fromJson(Map<String, dynamic>? json) {
    if (json == null) return const PrivacySettings();
    return PrivacySettings(
      profileVisibility: ProfileVisibility.fromJson(json['profile_visibility']),
      onlineStatusVisibility:
          ProfileVisibility.fromJson(json['online_status_visibility']),
      lastSeenVisibility:
          ProfileVisibility.fromJson(json['last_seen_visibility']),
      availabilityVisibility:
          ProfileVisibility.fromJson(json['availability_visibility']),
      connectionsVisibility:
          ProfileVisibility.fromJson(json['connections_visibility']),
      sendSeenReceipts: json['send_seen_receipts'] ?? true,
      sendTypingIndicator: json['send_typing_indicator'] ?? true,
      allowMessageForwarding: json['allow_message_forwarding'] ?? true,
    );
  }

  Map<String, dynamic> toJson() => {
        'profile_visibility': profileVisibility.toJson(),
        'online_status_visibility': onlineStatusVisibility.toJson(),
        'last_seen_visibility': lastSeenVisibility.toJson(),
        'availability_visibility': availabilityVisibility.toJson(),
        'connections_visibility': connectionsVisibility.toJson(),
        'send_seen_receipts': sendSeenReceipts,
        'send_typing_indicator': sendTypingIndicator,
        'allow_message_forwarding': allowMessageForwarding,
      };

  PrivacySettings copyWith({
    ProfileVisibility? profileVisibility,
    ProfileVisibility? onlineStatusVisibility,
    ProfileVisibility? lastSeenVisibility,
    ProfileVisibility? availabilityVisibility,
    ProfileVisibility? connectionsVisibility,
    bool? sendSeenReceipts,
    bool? sendTypingIndicator,
    bool? allowMessageForwarding,
  }) {
    return PrivacySettings(
      profileVisibility: profileVisibility ?? this.profileVisibility,
      onlineStatusVisibility:
          onlineStatusVisibility ?? this.onlineStatusVisibility,
      lastSeenVisibility: lastSeenVisibility ?? this.lastSeenVisibility,
      availabilityVisibility:
          availabilityVisibility ?? this.availabilityVisibility,
      connectionsVisibility:
          connectionsVisibility ?? this.connectionsVisibility,
      sendSeenReceipts: sendSeenReceipts ?? this.sendSeenReceipts,
      sendTypingIndicator: sendTypingIndicator ?? this.sendTypingIndicator,
      allowMessageForwarding:
          allowMessageForwarding ?? this.allowMessageForwarding,
    );
  }

  @override
  List<Object?> get props => [
        profileVisibility,
        onlineStatusVisibility,
        lastSeenVisibility,
        availabilityVisibility,
        connectionsVisibility,
        sendSeenReceipts,
        sendTypingIndicator,
        allowMessageForwarding,
      ];
}

/// User entity representing a user in the domain layer
class User extends Equatable {
  final String id;
  final String username;
  final String email;
  final String displayName;
  final String bio;
  final String profilePictureUrl;
  final String? nativeLanguage;
  final List<String> learningLanguages;
  final Map<String, String>
      fluencyLevels; // language -> level (beginner/intermediate/advanced)
  final List<String> interests;
  final bool emailVerified;
  final bool ageVerified;
  final bool phoneVerified;
  final int profileCompletion;
  final DateTime createdAt;
  final bool isOnline; // For presence tracking
  final NotificationPrefs notificationPrefs;
  final PrivacySettings privacySettings;
  // Connection status from search results: "none", "pending_sent", "pending_received", "connected"
  final String? connectionStatus;
  // Chat ID if connected (for "Say Hi" feature)
  final String? chatId;

  const User({
    required this.id,
    required this.username,
    required this.email,
    this.displayName = '',
    this.bio = '',
    this.profilePictureUrl = '',
    this.nativeLanguage,
    this.learningLanguages = const [],
    this.fluencyLevels = const {},
    this.interests = const [],
    this.emailVerified = false,
    this.ageVerified = false,
    this.phoneVerified = false,
    this.profileCompletion = 0,
    required this.createdAt,
    this.isOnline = false,
    this.notificationPrefs = const NotificationPrefs(),
    this.privacySettings = const PrivacySettings(),
    this.connectionStatus,
    this.chatId,
  });

  User copyWith({
    String? id,
    String? username,
    String? email,
    String? displayName,
    String? bio,
    String? profilePictureUrl,
    String? nativeLanguage,
    List<String>? learningLanguages,
    Map<String, String>? fluencyLevels,
    List<String>? interests,
    bool? emailVerified,
    bool? ageVerified,
    bool? phoneVerified,
    int? profileCompletion,
    DateTime? createdAt,
    bool? isOnline,
    NotificationPrefs? notificationPrefs,
    PrivacySettings? privacySettings,
    String? connectionStatus,
    String? chatId,
  }) {
    return User(
      id: id ?? this.id,
      username: username ?? this.username,
      email: email ?? this.email,
      displayName: displayName ?? this.displayName,
      bio: bio ?? this.bio,
      profilePictureUrl: profilePictureUrl ?? this.profilePictureUrl,
      nativeLanguage: nativeLanguage ?? this.nativeLanguage,
      learningLanguages: learningLanguages ?? this.learningLanguages,
      fluencyLevels: fluencyLevels ?? this.fluencyLevels,
      interests: interests ?? this.interests,
      emailVerified: emailVerified ?? this.emailVerified,
      ageVerified: ageVerified ?? this.ageVerified,
      phoneVerified: phoneVerified ?? this.phoneVerified,
      profileCompletion: profileCompletion ?? this.profileCompletion,
      createdAt: createdAt ?? this.createdAt,
      isOnline: isOnline ?? this.isOnline,
      notificationPrefs: notificationPrefs ?? this.notificationPrefs,
      privacySettings: privacySettings ?? this.privacySettings,
      connectionStatus: connectionStatus ?? this.connectionStatus,
      chatId: chatId ?? this.chatId,
    );
  }

  @override
  List<Object?> get props => [
        id,
        username,
        email,
        displayName,
        bio,
        profilePictureUrl,
        nativeLanguage,
        learningLanguages,
        fluencyLevels,
        interests,
        emailVerified,
        ageVerified,
        phoneVerified,
        profileCompletion,
        createdAt,
        isOnline,
        notificationPrefs,
        privacySettings,
        connectionStatus,
        chatId,
      ];
}
