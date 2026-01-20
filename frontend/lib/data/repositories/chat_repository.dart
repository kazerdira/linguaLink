import 'dart:async';
import 'package:flutter/foundation.dart';
import '../../core/network/api_client.dart';
import '../../domain/entities/chat.dart';
import '../../domain/entities/message.dart';
import '../../domain/repositories/i_chat_repository.dart';
import '../local/dao/chat_dao.dart';
import '../local/dao/message_dao.dart';
import '../models/chat_model.dart';
import '../services/websocket_service.dart';

class ChatRepository implements IChatRepository {
  final ApiClient _apiClient;
  final WebSocketService _webSocketService;
  final ChatDao _chatDao;
  final MessageDao _messageDao;
  String? _currentUserId;

  final StreamController<Message> _messageStreamController =
      StreamController.broadcast();
  final StreamController<TypingIndicator> _typingStreamController =
      StreamController.broadcast();
  final StreamController<ReactionEvent> _reactionStreamController =
      StreamController.broadcast();
  final StreamController<MessageStatusEvent> _messageStatusStreamController =
      StreamController.broadcast();
  final StreamController<MessageDeletedEvent> _messageDeletedStreamController =
      StreamController.broadcast();
  final StreamController<BlockStatusEvent> _blockStatusStreamController =
      StreamController.broadcast();
  final StreamController<List<Chat>> _chatsRefreshedStreamController =
      StreamController.broadcast();

  ChatRepository({
    required ApiClient apiClient,
    required WebSocketService webSocketService,
    ChatDao? chatDao,
    MessageDao? messageDao,
  })  : _apiClient = apiClient,
        _webSocketService = webSocketService,
        _chatDao = chatDao ?? ChatDao(),
        _messageDao = messageDao ?? MessageDao() {
    _initializeWebSocketListeners();
  }

  void _initializeWebSocketListeners() {
    // Listen to WebSocket messages and forward them
    _webSocketService.messageStream.listen((wsMessage) async {
      if (wsMessage.type == WebSocketMessageType.message) {
        final data = wsMessage.data;
        final action = data['action'] as String?;
        final chatId = data['chat_id'] as String? ?? '';

        print(
            '📨 WebSocket message received - action: $action, data keys: ${data.keys}');

        if (action == 'deleted') {
          final messageId = data['message_id'] as String? ?? '';
          print('🗑️ Processing delete: chatId=$chatId, messageId=$messageId');

          // Step 1: Get message BEFORE deleting to check if it affects unread count
          final messageToDelete = await _messageDao.getMessage(messageId);

          if (messageToDelete != null) {
            // If message was incoming and unread, decrement the badge
            final isIncoming = messageToDelete.senderId != _currentUserId;
            final isUnread = messageToDelete.status != 'read';

            if (isIncoming && isUnread) {
              await _chatDao.decrementUnreadCount(chatId);
              print('📉 Decremented unread count for chat $chatId');
            }
          }

          // Step 2: Delete the message from cache
          await _messageDao.deleteMessage(chatId, messageId);

          // Step 3: Update chat preview with the new last message
          final newLastMessage =
              await _messageDao.getLastMessageForChat(chatId);
          await _chatDao.updateLastMessageFromCached(chatId, newLastMessage);
          print(
              '📝 Updated chat preview: ${newLastMessage?.content ?? "(empty)"}');

          // Step 4: Notify UI
          _messageDeletedStreamController.add(MessageDeletedEvent(
            chatId: chatId,
            messageId: messageId,
          ));
        } else if (action == 'edited') {
          // Handle edited message - message is nested under 'message' key from backend
          final messageData = data['message'] as Map<String, dynamic>?;
          if (messageData == null) {
            print('⚠️ Edited message data is null, skipping');
            return;
          }

          final editedData = Map<String, dynamic>.from(messageData);
          editedData['edited_at'] ??= DateTime.now().toIso8601String();

          final message = MessageModel.fromJson(editedData);
          print(
              '✏️ Processing edit: id=${message.id}, content=${message.content}, isEdited=${message.isEdited}');
          await _messageDao.saveMessage(message.toCached());

          // Smart edit: Only update chat preview if this IS the latest message
          // Editing an old message shouldn't change the chat list preview
          final currentLatest =
              await _messageDao.getLastMessageForChat(message.chatId);

          if (currentLatest != null && currentLatest.id == message.id) {
            await _chatDao.updateLastMessage(
              message.chatId,
              message.content,
              message.createdAt, // Keep original timestamp
              isEdited: true,
            );
            print('📝 Updated chat preview with edited content');
          }

          // Increment unread count if it's from someone else (they edited, we haven't seen it)
          if (message.senderId != _currentUserId) {
            await _chatDao.incrementUnreadCount(message.chatId);
            print('🔢 Incremented unread count for edited message');
          }

          _messageStreamController.add(message);
        } else {
          // Normal new message - cache it
          final message = MessageModel.fromJson(data);
          print(
              '💬 Processing new message: id=${message.id}, isEdited=${message.isEdited}, editedAt=${message.editedAt}');
          await _messageDao.saveMessage(message.toCached());

          // Update chat's last message (new message, not edited)
          await _chatDao.updateLastMessage(
            message.chatId,
            message.content,
            message.createdAt,
            isEdited: false,
          );

          // Increment unread count for incoming messages
          if (message.senderId != _currentUserId) {
            await _chatDao.incrementUnreadCount(message.chatId);
          }

          _messageStreamController.add(message);
        }
      }
    });

    // Listen to typing indicators
    _webSocketService.typingStream.listen((data) {
      print('📝 Typing indicator received: $data');
      final indicator = TypingIndicator(
        chatId: data['chat_id'] ?? '',
        userId: data['user_id'] ?? '',
        userName: data['user_name'] ?? 'Someone',
        isTyping: data['is_typing'] ?? false,
      );
      _typingStreamController.add(indicator);
    });

    // Listen to reaction events
    _webSocketService.reactionStream.listen((data) async {
      final chatId = data['chat_id'] ?? '';
      final messageId = data['message_id'] ?? '';
      final userId = data['user_id'] ?? '';
      final emoji = data['emoji'] ?? '';
      final isRemoved = data['removed'] == true;

      // Update cache with the reaction
      if (isRemoved) {
        await _messageDao.removeReactionFromMessage(chatId, messageId, userId);
      } else {
        await _messageDao.addReactionToMessage(
            chatId, messageId, userId, emoji);
      }

      final event = ReactionEvent(
        chatId: chatId,
        messageId: messageId,
        userId: userId,
        emoji: emoji,
        isAdded: !isRemoved,
      );
      _reactionStreamController.add(event);
    });

    // Listen to message status updates
    _webSocketService.messageStatusStream.listen((data) {
      final statusStr = data['status'] ?? 'sent';
      // Use MessageStatus.fromString which handles both "seen" and "read"
      final status = MessageStatus.fromString(statusStr);
      final event = MessageStatusEvent(
        chatId: data['chat_id'] ?? '',
        messageId: data['message_id'] ?? '',
        status: status,
      );
      _messageStatusStreamController.add(event);
    });

    // Listen to block status changes
    _webSocketService.blockStatusStream.listen((data) async {
      print('🚫 Block status event in repository: $data');
      final blockerId = data['blocker_id'] as String? ?? '';
      final blocked = data['blocked'] == true;

      // Update cached chat's block status
      // When someone blocks us: isBlocked=true, blockedByMe=false
      // (When we block someone, we handle it in the block API call, not here)
      await _chatDao.updateBlockStatusByUserId(
        blockerId,
        isBlocked: blocked,
        blockedByMe: false,
      );

      final event = BlockStatusEvent(
        blockerId: blockerId,
        blocked: blocked,
      );
      _blockStatusStreamController.add(event);
    });
  }

  // ========================
  // Streams
  // ========================

  @override
  Stream<Message> get messageStream => _messageStreamController.stream;

  @override
  Stream<TypingIndicator> get typingStream => _typingStreamController.stream;

  @override
  Stream<ReactionEvent> get reactionStream => _reactionStreamController.stream;

  @override
  Stream<MessageStatusEvent> get messageStatusStream =>
      _messageStatusStreamController.stream;

  @override
  Stream<MessageDeletedEvent> get messageDeletedStream =>
      _messageDeletedStreamController.stream;

  @override
  Stream<BlockStatusEvent> get blockStatusStream =>
      _blockStatusStreamController.stream;

  /// Stream of refreshed chat lists (for background refresh notifications)
  Stream<List<Chat>> get chatsRefreshedStream =>
      _chatsRefreshedStreamController.stream;

  // ========================
  // Chat Operations
  // ========================

  @override
  Future<List<Chat>> getChats({
    String? type,
    int limit = 20,
    int offset = 0,
  }) async {
    // CACHE-FIRST strategy for first page
    if (offset == 0 && type == null) {
      final cachedChats = await _chatDao.getAllChats();
      if (cachedChats.isNotEmpty) {
        // Debug: Log what we're returning from cache
        for (final c in cachedChats) {
          print('📦 CACHE chat: id=${c.id}, lastMessage="${c.lastMessage}"');
        }
        // Update muted chats in WebSocketService for notification filtering
        final mutedIds =
            cachedChats.where((c) => c.isMuted).map((c) => c.id).toSet();
        _webSocketService.updateMutedChats(mutedIds);
        // Return cached data immediately, refresh in background
        _refreshChatsInBackground(type: type, limit: limit);
        return cachedChats.map((c) => c.toEntity()).toList();
      }
    }

    // Fetch from network
    return _fetchAndCacheChats(type: type, limit: limit, offset: offset);
  }

  /// Fetch chats from network and cache them
  Future<List<Chat>> _fetchAndCacheChats({
    String? type,
    int limit = 20,
    int offset = 0,
  }) async {
    try {
      final response = await _apiClient.getMyChats(
        type: type,
        limit: limit,
        offset: offset,
      );
      final List<dynamic> data = response['chats'] ?? [];

      // Debug: Log raw API response for each chat
      for (final chatJson in data) {
        print(
            '📋 API chat: id=${chatJson['id']}, last_message="${chatJson['last_message']}"');
      }

      final chats = data.map((e) => ChatModel.fromJson(e)).toList();

      // Cache the results
      if (chats.isNotEmpty) {
        await _chatDao.saveChats(chats.map((c) => c.toCached()).toList());
        // Update muted chats in WebSocketService for notification filtering
        final mutedIds = chats.where((c) => c.isMuted).map((c) => c.id).toSet();
        _webSocketService.updateMutedChats(mutedIds);
      }

      return chats;
    } catch (e) {
      throw Exception('Failed to fetch chats: $e');
    }
  }

  /// Refresh chats in background (for cache-first strategy)
  void _refreshChatsInBackground({String? type, int limit = 20}) {
    _fetchAndCacheChats(type: type, limit: limit, offset: 0).then((chats) {
      // Notify listeners that chats have been refreshed
      if (chats.isNotEmpty) {
        _chatsRefreshedStreamController.add(chats);
      }
    }).catchError((e) {
      print('⚠️ Background chat refresh failed: $e');
    });
  }

  @override
  Future<Chat> getChat(String chatId, {bool forceRefresh = false}) async {
    // Check cache first (unless forcing refresh)
    if (!forceRefresh) {
      final cached = await _chatDao.getChat(chatId);
      if (cached != null) {
        // Return cached and refresh in background
        _refreshChatInBackground(chatId);
        return cached.toEntity();
      }
    }

    // Fetch from network
    try {
      final response = await _apiClient.getChat(chatId: chatId);
      debugPrint(
          '🚫 getChat API response: isBlocked=${response['chat']['is_blocked']}, blockedByMe=${response['chat']['blocked_by_me']}');
      final chat = ChatModel.fromJson(response['chat']);

      // Cache the result
      await _chatDao.saveChat(chat.toCached());

      return chat;
    } catch (e) {
      // Fallback to cache if network fails
      final cached = await _chatDao.getChat(chatId);
      if (cached != null) {
        debugPrint('🚫 Using cached chat (network failed)');
        return cached.toEntity();
      }
      throw Exception('Failed to get chat: $e');
    }
  }

  /// Refresh a single chat in background
  void _refreshChatInBackground(String chatId) async {
    try {
      final response = await _apiClient.getChat(chatId: chatId);
      final chat = ChatModel.fromJson(response['chat']);
      await _chatDao.saveChat(chat.toCached());
    } catch (e) {
      print('⚠️ Background chat refresh failed: $e');
    }
  }

  @override
  Future<Chat> getOrCreateDirectChat(String userId) async {
    // Check if we have a cached chat with this user
    final cached = await _chatDao.getChatByOtherUserId(userId);
    if (cached != null) {
      return cached.toEntity();
    }

    try {
      final response = await _apiClient.getOrCreateDirectChat(userId: userId);
      final chat = ChatModel.fromJson(response['chat']);

      // Cache the new/existing chat
      await _chatDao.saveChat(chat.toCached());

      return chat;
    } catch (e) {
      throw Exception('Failed to get or create direct chat: $e');
    }
  }

  @override
  Future<void> deleteChat(String chatId) async {
    try {
      await _apiClient.deleteChat(chatId: chatId);

      // Remove from cache
      await _chatDao.deleteChat(chatId);
      await _messageDao.deleteMessagesForChat(chatId);
    } catch (e) {
      throw Exception('Failed to delete chat: $e');
    }
  }

  @override
  Future<void> markChatAsRead(String chatId) async {
    try {
      await _apiClient.markChatAsRead(chatId: chatId);

      // Update cache
      await _chatDao.markChatAsRead(chatId);
    } catch (e) {
      throw Exception('Failed to mark chat as read: $e');
    }
  }

  @override
  Future<void> muteChat(String chatId, {int durationHours = 0}) async {
    try {
      await _apiClient.muteChat(chatId: chatId, durationHours: durationHours);

      // Update cache
      await _chatDao.updateMuteStatus(chatId, true);

      // Update WebSocketService muted set
      _webSocketService.muteChat(chatId);
    } catch (e) {
      throw Exception('Failed to mute chat: $e');
    }
  }

  @override
  Future<void> unmuteChat(String chatId) async {
    try {
      await _apiClient.unmuteChat(chatId: chatId);

      // Update cache
      await _chatDao.updateMuteStatus(chatId, false);

      // Update WebSocketService muted set
      _webSocketService.unmuteChat(chatId);
    } catch (e) {
      throw Exception('Failed to unmute chat: $e');
    }
  }

  @override
  Future<void> pinChat(String chatId) async {
    try {
      await _apiClient.pinChat(chatId: chatId);

      // Update cache
      await _chatDao.updatePinStatus(chatId, true);
    } catch (e) {
      throw Exception('Failed to pin chat: $e');
    }
  }

  @override
  Future<void> unpinChat(String chatId) async {
    try {
      await _apiClient.unpinChat(chatId: chatId);

      // Update cache
      await _chatDao.updatePinStatus(chatId, false);
    } catch (e) {
      throw Exception('Failed to unpin chat: $e');
    }
  }

  // ========================
  // Message Operations
  // ========================

  @override
  Future<List<Message>> getMessages(
    String chatId, {
    int limit = 50,
    String? beforeId,
  }) async {
    // Always fetch from server first for consistency (API-first)
    // This ensures edits and deletes are always reflected
    try {
      return await _fetchAndCacheMessages(chatId,
          limit: limit, beforeId: beforeId, clearCache: beforeId == null);
    } catch (e) {
      // Fallback to cache only on network error
      print('⚠️ Network fetch failed, using cache: $e');
      final cachedMessages = await _messageDao.getMessagesForChat(
        chatId,
        limit: limit,
        beforeId: beforeId,
      );
      if (cachedMessages.isNotEmpty) {
        return cachedMessages.map((m) => m.toEntity()).toList();
      }
      rethrow;
    }
  }

  /// Fetch messages from network and cache them
  Future<List<Message>> _fetchAndCacheMessages(
    String chatId, {
    int limit = 50,
    String? beforeId,
    bool clearCache = false,
  }) async {
    try {
      final response = await _apiClient.getChatMessages(
        chatId: chatId,
        limit: limit,
        before: beforeId,
      );
      final List<dynamic> data = response['messages'] ?? [];
      final messages = data.map((e) => MessageModel.fromJson(e)).toList();

      // Debug: Log what we got from API
      for (final msg in messages) {
        print(
            '📥 API returned message: id=${msg.id}, content="${msg.content}", editedAt=${msg.editedAt}, isEdited=${msg.isEdited}');
      }

      // Always sort newest-first for consistent ordering
      messages.sort((a, b) => b.createdAt.compareTo(a.createdAt));

      // Clear existing cache for this chat before saving new messages
      // This ensures deleted messages don't persist in cache
      if (clearCache) {
        print(
            '🗑️ Clearing cache for chat $chatId before saving ${messages.length} messages');
        await _messageDao.deleteMessagesForChat(chatId);
      }

      // Cache the results
      if (messages.isNotEmpty) {
        await _messageDao.saveMessages(
          messages.map((m) => m.toCached()).toList(),
        );
        print('💾 Cached ${messages.length} messages for chat $chatId');
      }

      return messages;
    } catch (e) {
      throw Exception('Failed to fetch messages: $e');
    }
  }

  @override
  Future<Message> sendMessage(
    String chatId,
    String content,
    MessageType type, {
    String? replyToId,
  }) async {
    try {
      final response = await _apiClient.sendMessage(
        chatId: chatId,
        content: content,
        type: type.toJson(),
        replyToId: replyToId,
      );
      final message = MessageModel.fromJson(response['message']);

      // Cache the sent message
      await _messageDao.saveMessage(message.toCached());

      // Update chat's last message
      await _chatDao.updateLastMessage(chatId, content, message.createdAt);

      return message;
    } catch (e) {
      throw Exception('Failed to send message: $e');
    }
  }

  @override
  Future<Message> editMessage(
    String chatId,
    String messageId,
    String newContent,
  ) async {
    try {
      final response = await _apiClient.editMessage(
        chatId: chatId,
        messageId: messageId,
        content: newContent,
      );
      final message = MessageModel.fromJson(response['message']);

      // Update cached message
      await _messageDao.saveMessage(message.toCached());

      return message;
    } catch (e) {
      throw Exception('Failed to edit message: $e');
    }
  }

  @override
  Future<void> deleteMessage(
    String chatId,
    String messageId, {
    bool forEveryone = false,
  }) async {
    try {
      await _apiClient.deleteMessage(
        chatId: chatId,
        messageId: messageId,
        forEveryone: forEveryone,
      );

      // Remove from cache
      await _messageDao.deleteMessage(chatId, messageId);
    } catch (e) {
      throw Exception('Failed to delete message: $e');
    }
  }

  // ========================
  // Reaction Operations
  // ========================

  /// Set current user ID (needed for reaction caching)
  void setCurrentUserId(String userId) {
    _currentUserId = userId;
    print('🔑 ChatRepository: currentUserId set to $userId');
  }

  @override
  String? get currentUserId => _currentUserId;

  @override
  Future<void> addReaction(
    String chatId,
    String messageId,
    String emoji,
  ) async {
    try {
      await _apiClient.addReaction(
        chatId: chatId,
        messageId: messageId,
        emoji: emoji,
      );

      // Update cache immediately for instant feedback
      if (_currentUserId != null) {
        await _messageDao.addReactionToMessage(
          chatId,
          messageId,
          _currentUserId!,
          emoji,
        );
      } else {
        print('⚠️ Cannot cache reaction - currentUserId not set');
      }

      // Also send via WebSocket for real-time update
      _webSocketService.sendReaction(
        chatId: chatId,
        messageId: messageId,
        emoji: emoji,
      );
    } catch (e) {
      throw Exception('Failed to add reaction: $e');
    }
  }

  @override
  Future<void> removeReaction(String chatId, String messageId) async {
    try {
      await _apiClient.removeReaction(chatId: chatId, messageId: messageId);

      // Update cache immediately
      if (_currentUserId != null) {
        await _messageDao.removeReactionFromMessage(
          chatId,
          messageId,
          _currentUserId!,
        );
      }

      // Also send via WebSocket for real-time update
      _webSocketService.sendReaction(
        chatId: chatId,
        messageId: messageId,
        emoji: '',
        remove: true,
      );
    } catch (e) {
      throw Exception('Failed to remove reaction: $e');
    }
  }

  // ========================
  // Pinned Message Operations
  // ========================

  @override
  Future<List<Message>> getPinnedMessages(String chatId) async {
    try {
      return await _apiClient.getPinnedMessages(chatId);
    } catch (e) {
      throw Exception('Failed to get pinned messages: $e');
    }
  }

  @override
  Future<void> pinMessage(String chatId, String messageId) async {
    try {
      await _apiClient.pinMessage(chatId: chatId, messageId: messageId);
    } catch (e) {
      throw Exception('Failed to pin message: $e');
    }
  }

  @override
  Future<void> unpinMessage(String chatId, String messageId) async {
    try {
      await _apiClient.unpinMessage(chatId: chatId, messageId: messageId);
    } catch (e) {
      throw Exception('Failed to unpin message: $e');
    }
  }

  // ========================
  // Real-time Operations
  // ========================

  @override
  Future<void> sendTypingStatus(
      String chatId, bool isTyping, List<String> recipientIds) async {
    print(
        '📝 Sending typing: chatId=$chatId, isTyping=$isTyping, recipients=$recipientIds');
    _webSocketService.sendTyping(
        chatId: chatId, isTyping: isTyping, recipientIds: recipientIds);
  }

  // ========================
  // Cleanup
  // ========================

  void dispose() {
    _messageStreamController.close();
    _typingStreamController.close();
    _reactionStreamController.close();
    _messageStatusStreamController.close();
    _chatsRefreshedStreamController.close();
  }
}
