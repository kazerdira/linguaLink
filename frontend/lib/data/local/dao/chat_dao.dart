import 'package:hive/hive.dart';
import '../../../domain/entities/chat.dart';
import '../database/app_database.dart';
import '../entities/cached_chat.dart';
import '../entities/cached_message.dart';

/// Data Access Object for cached chats
class ChatDao {
  Box<CachedChat> get _box => AppDatabase.chats;

  /// Get all chats, sorted by last message date (most recent first)
  /// Pinned chats appear at the top
  Future<List<CachedChat>> getAllChats() async {
    final chats = _box.values.toList();

    // Sort: pinned first, then by last message date
    chats.sort((a, b) {
      if (a.isPinned && !b.isPinned) return -1;
      if (!a.isPinned && b.isPinned) return 1;

      final aTime = a.lastMessageAt ?? a.createdAt ?? DateTime(2000);
      final bTime = b.lastMessageAt ?? b.createdAt ?? DateTime(2000);
      return bTime.compareTo(aTime);
    });

    return chats;
  }

  /// Get a single chat by ID
  Future<CachedChat?> getChat(String chatId) async {
    return _box.get(chatId);
  }

  /// Get chat by other user ID (for direct chats)
  Future<CachedChat?> getChatByOtherUserId(String otherUserId) async {
    try {
      return _box.values.firstWhere(
        (c) => c.otherUserId == otherUserId && c.type == 'one_on_one',
      );
    } catch (_) {
      return null;
    }
  }

  /// Save multiple chats (bulk upsert)
  Future<void> saveChats(List<CachedChat> chats) async {
    final entries = <String, CachedChat>{};
    for (final chat in chats) {
      entries[chat.id] = chat;
    }
    await _box.putAll(entries);
  }

  /// Save a single chat
  Future<void> saveChat(CachedChat chat) async {
    await _box.put(chat.id, chat);
  }

  /// Update a chat
  Future<void> updateChat(CachedChat chat) async {
    chat.cachedAt = DateTime.now();
    await _box.put(chat.id, chat);
  }

  /// Delete a chat and its messages
  Future<void> deleteChat(String chatId) async {
    await _box.delete(chatId);
  }

  /// Update unread count for a chat
  Future<void> updateUnreadCount(String chatId, int count) async {
    final chat = _box.get(chatId);
    if (chat != null) {
      chat.unreadCount = count;
      chat.cachedAt = DateTime.now();
      await chat.save();
    }
  }

  /// Increment unread count for a chat
  Future<void> incrementUnreadCount(String chatId) async {
    final chat = _box.get(chatId);
    if (chat != null) {
      chat.unreadCount++;
      chat.cachedAt = DateTime.now();
      await chat.save();
    }
  }

  /// Decrement unread count for a chat (when unread message is deleted)
  Future<void> decrementUnreadCount(String chatId) async {
    final chat = _box.get(chatId);
    if (chat != null && chat.unreadCount > 0) {
      chat.unreadCount--;
      chat.cachedAt = DateTime.now();
      await chat.save();
    }
  }

  /// Update last message from a CachedMessage entity
  /// Passing null clears the preview (if chat becomes empty)
  Future<void> updateLastMessageFromCached(
    String chatId,
    CachedMessage? message,
  ) async {
    final chat = _box.get(chatId);
    if (chat != null) {
      if (message == null) {
        chat.lastMessage = '';
        chat.lastMessageAt = chat.createdAt;
        chat.lastMessageIsEdited = false;
      } else {
        chat.lastMessage = _getMessagePreview(message);
        chat.lastMessageAt = message.createdAt;
        chat.lastMessageIsEdited = message.editedAt != null;
      }
      chat.cachedAt = DateTime.now();
      await chat.save();
    }
  }

  /// Generate preview text based on message type
  String _getMessagePreview(CachedMessage message) {
    switch (message.type) {
      case 'image':
        return '📷 Image';
      case 'video':
        return '🎥 Video';
      case 'audio':
        return '🎵 Audio';
      case 'voice':
        return '🎤 Voice message';
      case 'file':
        return '📎 File';
      default:
        return message.content;
    }
  }

  /// Mark chat as read (set unread to 0)
  Future<void> markChatAsRead(String chatId) async {
    await updateUnreadCount(chatId, 0);
  }

  /// Update last message preview
  Future<void> updateLastMessage(
    String chatId,
    String? message,
    DateTime? timestamp, {
    bool isEdited = false,
  }) async {
    final chat = _box.get(chatId);
    if (chat != null) {
      chat.lastMessage = message;
      chat.lastMessageAt = timestamp;
      chat.lastMessageIsEdited = isEdited;
      chat.cachedAt = DateTime.now();
      await chat.save();
    }
  }

  /// Update mute status
  Future<void> updateMuteStatus(String chatId, bool isMuted) async {
    final chat = _box.get(chatId);
    if (chat != null) {
      chat.isMuted = isMuted;
      chat.cachedAt = DateTime.now();
      await chat.save();
    }
  }

  /// Update pin status
  Future<void> updatePinStatus(String chatId, bool isPinned) async {
    final chat = _box.get(chatId);
    if (chat != null) {
      chat.isPinned = isPinned;
      chat.cachedAt = DateTime.now();
      await chat.save();
    }
  }

  /// Update other user's online status
  Future<void> updateOtherUserOnlineStatus(
    String chatId,
    bool isOnline,
  ) async {
    final chat = _box.get(chatId);
    if (chat != null && chat.type == 'one_on_one') {
      chat.otherUserOnline = isOnline;
      chat.cachedAt = DateTime.now();
      await chat.save();
    }
  }

  /// Get total unread count across all chats
  int getTotalUnreadCount() {
    return _box.values.fold(0, (sum, chat) => sum + chat.unreadCount);
  }

  /// Check if we have any cached chats
  bool hasCachedChats() {
    return _box.isNotEmpty;
  }

  /// Get chat count
  int getChatCount() {
    return _box.length;
  }

  /// Update block status for a chat with a specific user
  /// Used when receiving block/unblock WebSocket events
  Future<void> updateBlockStatusByUserId(
    String otherUserId, {
    required bool isBlocked,
    required bool blockedByMe,
  }) async {
    // Find the chat with this user
    try {
      final chat = _box.values.firstWhere(
        (c) => c.type == 'one_on_one' && c.otherUserId == otherUserId,
      );
      chat.isBlocked = isBlocked;
      chat.blockedByMe = blockedByMe;
      chat.cachedAt = DateTime.now();
      await chat.save();
      print('💾 Updated block status in cache for chat with user $otherUserId');
    } catch (_) {
      // No chat found with this user, which is fine
    }
  }

  /// Clear all cached chats
  Future<void> clearAll() async {
    await _box.clear();
  }
}

// Extension methods to convert between CachedChat and Chat entity
extension CachedChatMapper on CachedChat {
  /// Convert CachedChat to domain Chat entity
  Chat toEntity() {
    // For one-on-one chats, prefer otherUserName over name
    final displayName = type == 'one_on_one' ? (otherUserName ?? name) : name;

    // Debug: Track when displayName is null
    if (displayName == null) {
      print(
          '⚠️ CachedChat.toEntity: displayName is null for chat $id (name: $name, otherUserName: $otherUserName, type: $type)');
    }

    return Chat(
      id: id,
      type: ChatType.fromString(type),
      name: displayName,
      avatarUrl: avatarUrl,
      lastMessage: lastMessage,
      lastMessageAt: lastMessageAt,
      lastMessageIsEdited: lastMessageIsEdited,
      unreadCount: unreadCount,
      isMuted: isMuted,
      isPinned: isPinned,
      otherUserId: otherUserId,
      otherUserOnline: otherUserOnline,
      createdAt: createdAt,
      isBlocked: isBlocked,
      blockedByMe: blockedByMe,
    );
  }
}

extension ChatToCached on Chat {
  /// Convert domain Chat entity to CachedChat
  CachedChat toCached({String? otherUserName}) {
    return CachedChat(
      id: id,
      type: type.toJson(),
      name: name,
      avatarUrl: avatarUrl,
      lastMessage: lastMessage,
      lastMessageAt: lastMessageAt,
      lastMessageIsEdited: lastMessageIsEdited,
      unreadCount: unreadCount,
      isMuted: isMuted,
      isPinned: isPinned,
      otherUserId: otherUserId,
      otherUserOnline: otherUserOnline,
      createdAt: createdAt,
      otherUserName: otherUserName ?? name,
      isBlocked: isBlocked,
      blockedByMe: blockedByMe,
    );
  }
}
