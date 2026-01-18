import 'package:hive/hive.dart';

part 'cached_chat.g.dart';

/// Cached chat entity for local storage
/// Mirrors the Chat domain entity with additional cache metadata
@HiveType(typeId: 1)
class CachedChat extends HiveObject {
  @HiveField(0)
  String id;

  /// ChatType as string: one_on_one, group
  @HiveField(1)
  String type;

  /// Display name (for groups) or null for direct chats
  @HiveField(2)
  String? name;

  /// Avatar URL (group avatar or other user's avatar)
  @HiveField(3)
  String? avatarUrl;

  /// Last message preview text
  @HiveField(4)
  String? lastMessage;

  /// Timestamp of last message
  @HiveField(5)
  DateTime? lastMessageAt;

  /// Number of unread messages
  @HiveField(6)
  int unreadCount;

  /// Whether notifications are muted for this chat
  @HiveField(7)
  bool isMuted;

  /// Whether chat is pinned to top
  @HiveField(8)
  bool isPinned;

  /// Other user's ID (for direct chats)
  @HiveField(9)
  String? otherUserId;

  /// Other user's online status (for direct chats)
  @HiveField(10)
  bool otherUserOnline;

  /// Chat creation timestamp
  @HiveField(11)
  DateTime? createdAt;

  /// Timestamp when this was cached
  @HiveField(12)
  DateTime cachedAt;

  /// Other user's display name (cached for quick display)
  @HiveField(13)
  String? otherUserName;

  /// Whether the last message was edited
  @HiveField(14)
  bool lastMessageIsEdited;

  /// True if either user has blocked the other (for one-on-one chats)
  @HiveField(15)
  bool isBlocked;

  /// True if current user blocked the other user (for one-on-one chats)
  @HiveField(16)
  bool blockedByMe;

  CachedChat({
    required this.id,
    required this.type,
    this.name,
    this.avatarUrl,
    this.lastMessage,
    this.lastMessageAt,
    this.lastMessageIsEdited = false,
    this.unreadCount = 0,
    this.isMuted = false,
    this.isPinned = false,
    this.otherUserId,
    this.otherUserOnline = false,
    this.createdAt,
    DateTime? cachedAt,
    this.otherUserName,
    this.isBlocked = false,
    this.blockedByMe = false,
  }) : cachedAt = cachedAt ?? DateTime.now();

  /// Check if cache is stale
  bool isStale(Duration maxAge) {
    return DateTime.now().difference(cachedAt) > maxAge;
  }

  @override
  String toString() =>
      'CachedChat(id: $id, type: $type, name: $name, unread: $unreadCount, isBlocked: $isBlocked)';
}
