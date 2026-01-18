import 'package:equatable/equatable.dart';

/// Chat type enum matching backend
enum ChatType {
  oneOnOne,
  group;

  static ChatType fromString(String type) {
    switch (type) {
      case 'one_on_one':
      case 'oneOnOne':
      case 'direct':
        return ChatType.oneOnOne;
      case 'group':
        return ChatType.group;
      default:
        return ChatType.oneOnOne;
    }
  }

  String toJson() => name;
}

/// Chat entity matching backend ChatOutput
class Chat extends Equatable {
  final String id;
  final ChatType type;
  final String? name;
  final String? avatarUrl;
  final String? lastMessage;
  final DateTime? lastMessageAt;
  final bool lastMessageIsEdited;
  final int unreadCount;
  final bool isMuted;
  final bool isPinned;
  final String? otherUserId;
  final bool otherUserOnline;
  final DateTime? createdAt;
  final bool isBlocked; // True if either user has blocked the other
  final bool blockedByMe; // True if current user blocked the other user

  const Chat({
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
    this.isBlocked = false,
    this.blockedByMe = false,
  });

  Chat copyWith({
    String? id,
    ChatType? type,
    String? name,
    String? avatarUrl,
    String? lastMessage,
    DateTime? lastMessageAt,
    bool? lastMessageIsEdited,
    int? unreadCount,
    bool? isMuted,
    bool? isPinned,
    String? otherUserId,
    bool? otherUserOnline,
    DateTime? createdAt,
    bool? isBlocked,
    bool? blockedByMe,
  }) {
    return Chat(
      id: id ?? this.id,
      type: type ?? this.type,
      name: name ?? this.name,
      avatarUrl: avatarUrl ?? this.avatarUrl,
      lastMessage: lastMessage ?? this.lastMessage,
      lastMessageAt: lastMessageAt ?? this.lastMessageAt,
      lastMessageIsEdited: lastMessageIsEdited ?? this.lastMessageIsEdited,
      unreadCount: unreadCount ?? this.unreadCount,
      isMuted: isMuted ?? this.isMuted,
      isPinned: isPinned ?? this.isPinned,
      otherUserId: otherUserId ?? this.otherUserId,
      otherUserOnline: otherUserOnline ?? this.otherUserOnline,
      createdAt: createdAt ?? this.createdAt,
      isBlocked: isBlocked ?? this.isBlocked,
      blockedByMe: blockedByMe ?? this.blockedByMe,
    );
  }

  /// Display name for the chat
  String get displayName => name ?? 'Chat';

  @override
  List<Object?> get props => [
        id,
        type,
        name,
        avatarUrl,
        lastMessage,
        lastMessageAt,
        lastMessageIsEdited,
        unreadCount,
        isMuted,
        isPinned,
        otherUserId,
        otherUserOnline,
        createdAt,
        isBlocked,
        blockedByMe,
      ];
}
