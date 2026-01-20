import '../entities/chat.dart';
import '../entities/message.dart';

/// Typing indicator data from WebSocket
class TypingIndicator {
  final String chatId;
  final String userId;
  final String userName;
  final bool isTyping;

  TypingIndicator({
    required this.chatId,
    required this.userId,
    required this.userName,
    required this.isTyping,
  });
}

/// Reaction event data from WebSocket
class ReactionEvent {
  final String chatId;
  final String messageId;
  final String userId;
  final String emoji;
  final bool isAdded; // true for add, false for remove

  ReactionEvent({
    required this.chatId,
    required this.messageId,
    required this.userId,
    required this.emoji,
    required this.isAdded,
  });
}

/// Message status update event from WebSocket
class MessageStatusEvent {
  final String chatId;
  final String messageId;
  final MessageStatus status;

  MessageStatusEvent({
    required this.chatId,
    required this.messageId,
    required this.status,
  });
}

/// Message deleted event from WebSocket
class MessageDeletedEvent {
  final String chatId;
  final String messageId;

  MessageDeletedEvent({
    required this.chatId,
    required this.messageId,
  });
}

/// Block status change event from WebSocket
class BlockStatusEvent {
  final String blockerId;
  final bool blocked;

  BlockStatusEvent({
    required this.blockerId,
    required this.blocked,
  });
}

abstract class IChatRepository {
  // ========================
  // Chat Operations
  // ========================

  /// Get list of chats with optional filtering
  Future<List<Chat>> getChats({
    String? type,
    int limit = 20,
    int offset = 0,
  });

  /// Get single chat by ID
  /// Set [forceRefresh] to true to bypass cache and get fresh data
  Future<Chat> getChat(String chatId, {bool forceRefresh = false});

  /// Get or create a direct chat with a user
  Future<Chat> getOrCreateDirectChat(String userId);

  /// Delete a chat
  Future<void> deleteChat(String chatId);

  /// Mark chat as read
  Future<void> markChatAsRead(String chatId);

  /// Mute a chat (0 = indefinitely)
  Future<void> muteChat(String chatId, {int durationHours = 0});

  /// Unmute a chat
  Future<void> unmuteChat(String chatId);

  /// Pin a chat
  Future<void> pinChat(String chatId);

  /// Unpin a chat
  Future<void> unpinChat(String chatId);

  // ========================
  // Message Operations
  // ========================

  /// Get messages for a chat
  Future<List<Message>> getMessages(
    String chatId, {
    int limit = 50,
    String? beforeId,
  });

  /// Send a message
  Future<Message> sendMessage(
    String chatId,
    String content,
    MessageType type, {
    String? replyToId,
  });

  /// Edit a message
  Future<Message> editMessage(
    String chatId,
    String messageId,
    String newContent,
  );

  /// Delete a message
  Future<void> deleteMessage(
    String chatId,
    String messageId, {
    bool forEveryone = false,
  });

  // ========================
  // Reaction Operations
  // ========================

  /// Add reaction to a message
  Future<void> addReaction(String chatId, String messageId, String emoji);

  /// Remove reaction from a message
  Future<void> removeReaction(String chatId, String messageId);

  // ========================
  // Pinned Message Operations
  // ========================

  /// Get pinned messages for a chat
  Future<List<Message>> getPinnedMessages(String chatId);

  /// Pin a message (group admin only)
  Future<void> pinMessage(String chatId, String messageId);

  /// Unpin a message (group admin only)
  Future<void> unpinMessage(String chatId, String messageId);

  // ========================
  // Real-time Operations
  // ========================

  /// Send typing status via WebSocket
  Future<void> sendTypingStatus(
      String chatId, bool isTyping, List<String> recipientIds);

  /// Stream of incoming messages from WebSocket
  Stream<Message> get messageStream;

  /// Stream of typing indicators from WebSocket
  Stream<TypingIndicator> get typingStream;

  /// Stream of reaction events from WebSocket
  Stream<ReactionEvent> get reactionStream;

  /// Stream of message status updates from WebSocket
  Stream<MessageStatusEvent> get messageStatusStream;

  /// Stream of message deleted events from WebSocket
  Stream<MessageDeletedEvent> get messageDeletedStream;

  /// Stream of block status changes from WebSocket
  Stream<BlockStatusEvent> get blockStatusStream;

  /// Get the current user ID (if set)
  String? get currentUserId;
}
