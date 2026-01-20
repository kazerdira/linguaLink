import 'dart:async';
import 'package:flutter_bloc/flutter_bloc.dart';
import '../../../data/repositories/chat_repository.dart';
import '../../../domain/entities/chat.dart';
import '../../../domain/entities/message.dart';
import '../../../domain/repositories/i_chat_repository.dart';
import 'chat_event.dart';
import 'chat_state.dart';

class ChatBloc extends Bloc<ChatEvent, ChatState> {
  final IChatRepository _chatRepository;
  StreamSubscription<Message>?
      _messageSubscription; // For current chat messages
  StreamSubscription<Message>?
      _globalMessageSubscription; // For chat list updates
  StreamSubscription<TypingIndicator>? _typingSubscription;
  StreamSubscription<ReactionEvent>? _reactionSubscription;
  StreamSubscription<MessageStatusEvent>? _statusSubscription;
  StreamSubscription<MessageDeletedEvent>? _deleteSubscription;
  StreamSubscription<BlockStatusEvent>? _blockStatusSubscription;
  StreamSubscription<List<Chat>>? _chatsRefreshedSubscription;
  String? _currentChatId;
  Timer? _typingTimer;

  // Track pending sends (chatId:content) to prevent duplicates from WebSocket
  final Set<String> _pendingSends = {};
  // Track recently sent message IDs as backup deduplication
  final Set<String> _recentlySentMessageIds = {};

  ChatBloc({required IChatRepository chatRepository})
      : _chatRepository = chatRepository,
        super(const ChatState()) {
    // Chat list events
    on<LoadChats>(_onLoadChats);
    on<RefreshChats>(_onRefreshChats);
    on<ChatsRefreshedFromBackground>(_onChatsRefreshedFromBackground);
    on<ChatListMessageReceived>(_onChatListMessageReceived);
    on<ChatListReactionReceived>(_onChatListReactionReceived);

    // Single chat events
    on<ChatStarted>(_onChatStarted);
    on<OpenDirectChat>(_onOpenDirectChat);
    on<ChatClosed>(_onChatClosed);
    on<ChatDeleted>(_onChatDeleted);
    on<ChatMuted>(_onChatMuted);
    on<ChatUnmuted>(_onChatUnmuted);
    on<ChatPinned>(_onChatPinned);
    on<ChatUnpinned>(_onChatUnpinned);
    on<ChatMarkedAsRead>(_onChatMarkedAsRead);

    // Message events
    on<LoadMessages>(_onLoadMessages);
    on<ChatMessageSent>(_onChatMessageSent);
    on<ChatMessageReceived>(_onChatMessageReceived);
    on<ChatMessageEdited>(_onChatMessageEdited);
    on<ChatMessageDeleted>(_onChatMessageDeleted);
    on<ChatMessageDeletedRemote>(_onChatMessageDeletedRemote);
    on<ChatMessageStatusChanged>(_onChatMessageStatusChanged);

    // Pinned message events
    on<PinMessage>(_onPinMessage);
    on<UnpinMessage>(_onUnpinMessage);
    on<LoadPinnedMessages>(_onLoadPinnedMessages);

    // Typing events
    on<ChatTypingSent>(_onChatTypingSent);
    on<ChatTypingReceived>(_onChatTypingReceived);

    // Reaction events
    on<ChatReactionAdded>(_onChatReactionAdded);
    on<ChatReactionRemoved>(_onChatReactionRemoved);
    on<ChatReactionReceived>(_onChatReactionReceived);

    // Block status events
    on<ChatBlockStatusChanged>(_onChatBlockStatusChanged);

    _initializeStreams();
  }

  void _initializeStreams() {
    // Subscribe to background chat refreshes (for cache-first updates)
    if (_chatRepository is ChatRepository) {
      _chatsRefreshedSubscription = (_chatRepository as ChatRepository)
          .chatsRefreshedStream
          .listen((chats) {
        add(ChatsRefreshedFromBackground(chats));
      });
    }

    // Subscribe to messages globally for chat list updates (unread count, last message)
    _globalMessageSubscription =
        _chatRepository.messageStream.listen((message) {
      add(ChatListMessageReceived(message));
    });

    // Subscribe to typing events globally
    _typingSubscription = _chatRepository.typingStream.listen((indicator) {
      add(ChatTypingReceived(indicator));
    });

    // Subscribe to reaction events globally
    _reactionSubscription = _chatRepository.reactionStream.listen((event) {
      add(ChatReactionReceived(event));
      // Also update chat list to show reaction notification
      if (event.isAdded) {
        add(ChatListReactionReceived(event));
      }
    });

    // Subscribe to message status events
    _statusSubscription = _chatRepository.messageStatusStream.listen((event) {
      add(ChatMessageStatusChanged(event));
    });

    // Subscribe to message deleted events
    _deleteSubscription = _chatRepository.messageDeletedStream.listen((event) {
      add(ChatMessageDeletedRemote(event));
    });

    // Subscribe to block status changes
    _blockStatusSubscription =
        _chatRepository.blockStatusStream.listen((event) {
      print(
          '🚫 ChatBloc: Block status changed - blockerId: ${event.blockerId}, blocked: ${event.blocked}');
      add(ChatBlockStatusChanged(event));
    });
  }

  // ============================================================================
  // Chat List Handlers
  // ============================================================================

  Future<void> _onLoadChats(
    LoadChats event,
    Emitter<ChatState> emit,
  ) async {
    emit(const ChatLoading());
    try {
      final chats = await _chatRepository.getChats(
        type: event.type,
        limit: event.limit,
        offset: event.offset,
      );
      emit(ChatsLoaded(chats: chats));
    } catch (e) {
      emit(ChatError(e.toString()));
    }
  }

  Future<void> _onRefreshChats(
    RefreshChats event,
    Emitter<ChatState> emit,
  ) async {
    try {
      final chats = await _chatRepository.getChats();
      emit(state.copyWith(
        status: ChatStatus.success,
        chats: chats,
      ));
    } catch (e) {
      emit(ChatError(e.toString()));
    }
  }

  /// Handles background refresh of chats (cache-first strategy)
  void _onChatsRefreshedFromBackground(
    ChatsRefreshedFromBackground event,
    Emitter<ChatState> emit,
  ) {
    // Only update if we have chats loaded (don't interrupt loading state)
    if (state.status == ChatStatus.success ||
        state.status == ChatStatus.initial) {
      // Sort chats by pinned first, then by lastMessageAt
      final sortedChats = List<Chat>.from(event.chats);
      sortedChats.sort((a, b) {
        final aPinned = a.isPinned ? 1 : 0;
        final bPinned = b.isPinned ? 1 : 0;
        if (aPinned != bPinned) return bPinned - aPinned;
        return (b.lastMessageAt ?? DateTime(0))
            .compareTo(a.lastMessageAt ?? DateTime(0));
      });
      emit(state.copyWith(chats: sortedChats, status: ChatStatus.success));
    }
  }

  /// Handles incoming messages to update chat list (unread count, last message)
  /// This runs globally regardless of which chat is open
  void _onChatListMessageReceived(
    ChatListMessageReceived event,
    Emitter<ChatState> emit,
  ) {
    final message = event.message;
    final currentUserId = _chatRepository.currentUserId;

    // Skip if this is our own message
    final isOwnMessage = message.senderId == currentUserId;

    // Skip if this is our own pending message (for new messages only)
    if (!message.isEdited && !isOwnMessage) {
      final pendingKey = '${message.chatId}:${message.content}';
      if (_pendingSends.contains(pendingKey)) return;
      if (_recentlySentMessageIds.contains(message.id)) return;
    }

    // Check if we're currently viewing this chat
    final isCurrentChat = _currentChatId == message.chatId;

    // Update the chat in the list
    final chatExists = state.chats.any((c) => c.id == message.chatId);
    if (!chatExists) return; // Chat not in list, nothing to update

    final updatedChats = state.chats.map((chat) {
      if (chat.id == message.chatId) {
        // For edited messages: update content, mark as edited
        if (message.isEdited) {
          // Only increment unread if it's from someone else AND not viewing the chat
          final shouldIncrementUnread = !isOwnMessage && !isCurrentChat;
          return chat.copyWith(
            lastMessage: message.content,
            lastMessageIsEdited: true,
            unreadCount:
                shouldIncrementUnread ? chat.unreadCount + 1 : chat.unreadCount,
          );
        }
        // For new messages: update everything
        // Only increment unread if it's from someone else AND not viewing the chat
        final shouldIncrementUnread = !isOwnMessage && !isCurrentChat;
        return chat.copyWith(
          lastMessage: message.content,
          lastMessageAt: message.createdAt,
          lastMessageIsEdited: false,
          unreadCount:
              shouldIncrementUnread ? chat.unreadCount + 1 : chat.unreadCount,
        );
      }
      return chat;
    }).toList();

    // Re-sort chats by lastMessageAt (pinned first, then by time)
    updatedChats.sort((a, b) {
      final aPinned = a.isPinned ? 1 : 0;
      final bPinned = b.isPinned ? 1 : 0;
      if (aPinned != bPinned) return bPinned - aPinned;
      return (b.lastMessageAt ?? DateTime(0))
          .compareTo(a.lastMessageAt ?? DateTime(0));
    });

    emit(state.copyWith(chats: updatedChats));
  }

  /// Handles incoming reactions to update chat list (show "😀 reacted to your message")
  void _onChatListReactionReceived(
    ChatListReactionReceived event,
    Emitter<ChatState> emit,
  ) {
    final reactionEvent = event.event;

    // Check if we're currently viewing this chat - if so, don't show notification
    final isCurrentChat = _currentChatId == reactionEvent.chatId;
    if (isCurrentChat) return;

    // Update the chat in the list
    final chatExists = state.chats.any((c) => c.id == reactionEvent.chatId);
    if (!chatExists) return;

    final updatedChats = state.chats.map((chat) {
      if (chat.id == reactionEvent.chatId) {
        return chat.copyWith(
          lastMessage: '${reactionEvent.emoji} to your message',
          lastMessageAt: DateTime.now(),
          unreadCount: chat.unreadCount + 1,
        );
      }
      return chat;
    }).toList();

    // Re-sort chats by lastMessageAt (pinned first, then by time)
    updatedChats.sort((a, b) {
      final aPinned = a.isPinned ? 1 : 0;
      final bPinned = b.isPinned ? 1 : 0;
      if (aPinned != bPinned) return bPinned - aPinned;
      return (b.lastMessageAt ?? DateTime(0))
          .compareTo(a.lastMessageAt ?? DateTime(0));
    });

    emit(state.copyWith(chats: updatedChats));
  }

  // ============================================================================
  // Single Chat Handlers
  // ============================================================================

  Future<void> _onChatStarted(
    ChatStarted event,
    Emitter<ChatState> emit,
  ) async {
    _currentChatId = event.chatId;

    // Clear messages immediately to prevent ghost messages from previous chat
    emit(state.copyWith(
      status: ChatStatus.loading,
      messages: [],
      typingUsers: {},
      currentChat: null,
    ));

    try {
      // Get chat info and messages in parallel
      final results = await Future.wait([
        _chatRepository.getChat(event.chatId, forceRefresh: event.forceRefresh),
        _chatRepository.getMessages(event.chatId),
      ]);

      final chat = results[0] as Chat;
      final messages = results[1] as List<Message>;
      _currentChatId = event.chatId;

      // Mark chat as read and update local unread count
      _chatRepository.markChatAsRead(event.chatId);
      final updatedChats = state.chats.map((c) {
        if (c.id == event.chatId) {
          return c.copyWith(unreadCount: 0);
        }
        return c;
      }).toList();

      // Messages are sorted newest-first by repository
      emit(state.copyWith(
        status: ChatStatus.success,
        messages: messages,
        currentChat: chat,
        hasMoreMessages: messages.length >= 50,
        chats: updatedChats,
      ));

      // Subscribe to real-time messages
      await _messageSubscription?.cancel();
      _messageSubscription = _chatRepository.messageStream.listen((message) {
        if (message.chatId == event.chatId) {
          add(ChatMessageReceived(message));
        }
      });
    } catch (e) {
      emit(ChatError(e.toString()));
    }
  }

  Future<void> _onOpenDirectChat(
    OpenDirectChat event,
    Emitter<ChatState> emit,
  ) async {
    emit(state.copyWith(
      status: ChatStatus.loading,
      messages: [],
      typingUsers: {},
      currentChat: null,
    ));

    try {
      // Get or create the direct chat with this user
      final chat = await _chatRepository.getOrCreateDirectChat(event.userId);
      _currentChatId = chat.id;

      // Now load messages for this chat
      final messages = await _chatRepository.getMessages(chat.id);

      // Mark chat as read and update local unread count
      _chatRepository.markChatAsRead(chat.id);

      // Check if this chat already exists in our list
      final chatExists = state.chats.any((c) => c.id == chat.id);
      List<Chat> updatedChats;
      if (chatExists) {
        // Update existing chat
        updatedChats = state.chats.map((c) {
          if (c.id == chat.id) {
            return c.copyWith(unreadCount: 0);
          }
          return c;
        }).toList();
      } else {
        // Add new chat to the list
        updatedChats = [chat.copyWith(unreadCount: 0), ...state.chats];
      }

      emit(state.copyWith(
        status: ChatStatus.success,
        messages: messages,
        currentChat: chat,
        hasMoreMessages: messages.length >= 50,
        chats: updatedChats,
      ));

      // Subscribe to real-time messages
      await _messageSubscription?.cancel();
      _messageSubscription = _chatRepository.messageStream.listen((message) {
        if (message.chatId == chat.id) {
          add(ChatMessageReceived(message));
        }
      });
    } catch (e) {
      emit(ChatError(e.toString()));
    }
  }

  void _onChatClosed(
    ChatClosed event,
    Emitter<ChatState> emit,
  ) {
    _currentChatId = null;
    _messageSubscription?.cancel();
    _messageSubscription = null;
    emit(state.copyWith(
      currentChat: null,
      messages: [],
    ));
  }

  Future<void> _onChatDeleted(
    ChatDeleted event,
    Emitter<ChatState> emit,
  ) async {
    emit(state.copyWith(isPerformingAction: true));
    try {
      await _chatRepository.deleteChat(event.chatId);
      final updatedChats =
          state.chats.where((c) => c.id != event.chatId).toList();
      emit(state.copyWith(
        isPerformingAction: false,
        chats: updatedChats,
      ));
    } catch (e) {
      emit(state.copyWith(
        isPerformingAction: false,
        errorMessage: e.toString(),
      ));
    }
  }

  Future<void> _onChatMuted(
    ChatMuted event,
    Emitter<ChatState> emit,
  ) async {
    emit(state.copyWith(isPerformingAction: true));
    try {
      await _chatRepository.muteChat(event.chatId,
          durationHours: event.durationHours);
      final updatedChats = state.chats.map((c) {
        if (c.id == event.chatId) {
          return c.copyWith(isMuted: true);
        }
        return c;
      }).toList();
      emit(state.copyWith(
        isPerformingAction: false,
        chats: updatedChats,
      ));
    } catch (e) {
      emit(state.copyWith(
        isPerformingAction: false,
        errorMessage: e.toString(),
      ));
    }
  }

  Future<void> _onChatUnmuted(
    ChatUnmuted event,
    Emitter<ChatState> emit,
  ) async {
    emit(state.copyWith(isPerformingAction: true));
    try {
      await _chatRepository.unmuteChat(event.chatId);
      final updatedChats = state.chats.map((c) {
        if (c.id == event.chatId) {
          return c.copyWith(isMuted: false);
        }
        return c;
      }).toList();
      emit(state.copyWith(
        isPerformingAction: false,
        chats: updatedChats,
      ));
    } catch (e) {
      emit(state.copyWith(
        isPerformingAction: false,
        errorMessage: e.toString(),
      ));
    }
  }

  Future<void> _onChatPinned(
    ChatPinned event,
    Emitter<ChatState> emit,
  ) async {
    emit(state.copyWith(isPerformingAction: true));
    try {
      await _chatRepository.pinChat(event.chatId);
      final updatedChats = state.chats.map((c) {
        if (c.id == event.chatId) {
          return c.copyWith(isPinned: true);
        }
        return c;
      }).toList();
      // Sort: pinned first
      updatedChats.sort((a, b) {
        if (a.isPinned && !b.isPinned) return -1;
        if (!a.isPinned && b.isPinned) return 1;
        return (b.lastMessageAt ?? DateTime(0))
            .compareTo(a.lastMessageAt ?? DateTime(0));
      });
      emit(state.copyWith(
        isPerformingAction: false,
        chats: updatedChats,
      ));
    } catch (e) {
      emit(state.copyWith(
        isPerformingAction: false,
        errorMessage: e.toString(),
      ));
    }
  }

  Future<void> _onChatUnpinned(
    ChatUnpinned event,
    Emitter<ChatState> emit,
  ) async {
    emit(state.copyWith(isPerformingAction: true));
    try {
      await _chatRepository.unpinChat(event.chatId);
      final updatedChats = state.chats.map((c) {
        if (c.id == event.chatId) {
          return c.copyWith(isPinned: false);
        }
        return c;
      }).toList();
      // Re-sort
      updatedChats.sort((a, b) {
        if (a.isPinned && !b.isPinned) return -1;
        if (!a.isPinned && b.isPinned) return 1;
        return (b.lastMessageAt ?? DateTime(0))
            .compareTo(a.lastMessageAt ?? DateTime(0));
      });
      emit(state.copyWith(
        isPerformingAction: false,
        chats: updatedChats,
      ));
    } catch (e) {
      emit(state.copyWith(
        isPerformingAction: false,
        errorMessage: e.toString(),
      ));
    }
  }

  Future<void> _onChatMarkedAsRead(
    ChatMarkedAsRead event,
    Emitter<ChatState> emit,
  ) async {
    try {
      await _chatRepository.markChatAsRead(event.chatId);
      // Update local chat unread count
      final updatedChats = state.chats.map((c) {
        if (c.id == event.chatId) {
          return c.copyWith(unreadCount: 0);
        }
        return c;
      }).toList();
      emit(state.copyWith(chats: updatedChats));
    } catch (e) {
      // Silently fail - read receipts are not critical
    }
  }

  // ============================================================================
  // Message Handlers
  // ============================================================================

  Future<void> _onLoadMessages(
    LoadMessages event,
    Emitter<ChatState> emit,
  ) async {
    if (event.beforeId == null) {
      // Initial load - clear messages first
      emit(state.copyWith(status: ChatStatus.loading, messages: []));
    } else {
      // Load more (pagination)
      emit(state.copyWith(isLoadingMoreMessages: true));
    }

    try {
      final messages = await _chatRepository.getMessages(
        event.chatId,
        limit: event.limit,
        beforeId: event.beforeId,
      );

      if (event.beforeId == null) {
        // Initial load: messages already sorted newest-first by repository
        emit(state.copyWith(
          status: ChatStatus.success,
          messages: messages,
          hasMoreMessages: messages.length >= event.limit,
        ));
      } else {
        // Pagination: append older messages to the END (newest-first order)
        // state.messages = [newest, ..., oldest_so_far]
        // new messages = [older_than_oldest_so_far, ..., even_older]
        final allMessages = [...state.messages, ...messages];
        emit(state.copyWith(
          isLoadingMoreMessages: false,
          messages: allMessages,
          hasMoreMessages: messages.length >= event.limit,
        ));
      }
    } catch (e) {
      emit(state.copyWith(
        status: ChatStatus.failure,
        isLoadingMoreMessages: false,
        errorMessage: e.toString(),
      ));
    }
  }

  Future<void> _onChatMessageSent(
    ChatMessageSent event,
    Emitter<ChatState> emit,
  ) async {
    emit(state.copyWith(isSending: true));

    // Track pending send BEFORE HTTP request to catch fast WebSocket messages
    final pendingKey = '${event.chatId}:${event.content}';
    _pendingSends.add(pendingKey);

    try {
      final message = await _chatRepository.sendMessage(
        event.chatId,
        event.content,
        event.type,
        replyToId: event.replyToId,
      );

      // Remove pending key now that we have the real message
      _pendingSends.remove(pendingKey);

      // Track this message ID to prevent duplicate from WebSocket
      _recentlySentMessageIds.add(message.id);
      // Clean up old IDs after a delay
      Future.delayed(const Duration(seconds: 5), () {
        _recentlySentMessageIds.remove(message.id);
      });

      // Insert new message at the beginning (newest-first order)
      final currentMessages = List<Message>.from(state.messages)
        ..insert(0, message);

      // Update the chat list with new last message
      final updatedChats = state.chats.map((chat) {
        if (chat.id == event.chatId) {
          return chat.copyWith(
            lastMessage: message.content,
            lastMessageAt: message.createdAt,
          );
        }
        return chat;
      }).toList();
      // Re-sort chats by lastMessageAt
      updatedChats.sort((a, b) {
        final aPinned = a.isPinned ? 1 : 0;
        final bPinned = b.isPinned ? 1 : 0;
        if (aPinned != bPinned) return bPinned - aPinned;
        return (b.lastMessageAt ?? DateTime(0))
            .compareTo(a.lastMessageAt ?? DateTime(0));
      });

      emit(state.copyWith(
        isSending: false,
        messages: currentMessages,
        chats: updatedChats,
      ));
    } catch (e) {
      _pendingSends.remove(pendingKey);
      emit(state.copyWith(
        isSending: false,
        errorMessage: e.toString(),
      ));
    }
  }

  void _onChatMessageReceived(
    ChatMessageReceived event,
    Emitter<ChatState> emit,
  ) {
    final message = event.message;
    final existingMessageIndex =
        state.messages.indexWhere((m) => m.id == message.id);

    // Handle edited messages - update existing message
    if (message.isEdited && existingMessageIndex != -1) {
      final currentMessages = List<Message>.from(state.messages);
      currentMessages[existingMessageIndex] = message;

      // Update the chat list with edited content
      final updatedChats = state.chats.map((chat) {
        if (chat.id == message.chatId) {
          // Check if this edited message is the last message
          if (currentMessages.isNotEmpty &&
              currentMessages.first.id == message.id) {
            return chat.copyWith(
              lastMessage: '✏️ ${message.content}',
            );
          }
        }
        return chat;
      }).toList();

      emit(state.copyWith(
        messages: currentMessages,
        chats: updatedChats,
      ));
      return;
    }

    // For new messages - avoid duplicates
    if (existingMessageIndex != -1) return;
    if (_recentlySentMessageIds.contains(message.id)) return;

    // Check if this is our own message that's still being processed
    final pendingKey = '${message.chatId}:${message.content}';
    if (_pendingSends.contains(pendingKey)) return;

    // Insert new message at the beginning (newest-first order)
    final currentMessages = List<Message>.from(state.messages)
      ..insert(0, message);

    // Clear typing indicator when message is received
    final updatedTyping = Map<String, String>.from(state.typingUsers);
    updatedTyping.remove(message.chatId);

    // Update the chat list with new last message and increment unread count
    // (only increment unread if we're not currently viewing that chat)
    final isCurrentChat = _currentChatId == message.chatId;
    final updatedChats = state.chats.map((chat) {
      if (chat.id == message.chatId) {
        return chat.copyWith(
          lastMessage: message.content,
          lastMessageAt: message.createdAt,
          // Only increment unread if not currently viewing this chat
          unreadCount: isCurrentChat ? chat.unreadCount : chat.unreadCount + 1,
        );
      }
      return chat;
    }).toList();
    // Re-sort chats by lastMessageAt (pinned first, then by time)
    updatedChats.sort((a, b) {
      final aPinned = a.isPinned ? 1 : 0;
      final bPinned = b.isPinned ? 1 : 0;
      if (aPinned != bPinned) return bPinned - aPinned;
      return (b.lastMessageAt ?? DateTime(0))
          .compareTo(a.lastMessageAt ?? DateTime(0));
    });

    emit(state.copyWith(
      messages: currentMessages,
      typingUsers: updatedTyping,
      chats: updatedChats,
    ));
  }

  Future<void> _onChatMessageEdited(
    ChatMessageEdited event,
    Emitter<ChatState> emit,
  ) async {
    emit(state.copyWith(isPerformingAction: true));
    try {
      final editedMessage = await _chatRepository.editMessage(
        event.chatId,
        event.messageId,
        event.newContent,
      );

      final updatedMessages = state.messages.map((m) {
        if (m.id == event.messageId) {
          return editedMessage;
        }
        return m;
      }).toList();

      // Update chat list if this was the last message
      final updatedChats = _updateChatListAfterEdit(
        event.chatId,
        event.messageId,
        event.newContent,
      );

      emit(state.copyWith(
        isPerformingAction: false,
        messages: updatedMessages,
        chats: updatedChats,
      ));
    } catch (e) {
      emit(state.copyWith(
        isPerformingAction: false,
        errorMessage: e.toString(),
      ));
    }
  }

  /// Helper to update chat list after a message edit
  List<Chat> _updateChatListAfterEdit(
    String chatId,
    String editedMessageId,
    String newContent,
  ) {
    return state.chats.map((chat) {
      if (chat.id != chatId) return chat;

      // Check if the edited message is the most recent one (first in messages list)
      if (state.messages.isNotEmpty &&
          state.messages.first.id == editedMessageId) {
        return chat.copyWith(lastMessage: newContent);
      }

      return chat;
    }).toList();
  }

  Future<void> _onChatMessageDeleted(
    ChatMessageDeleted event,
    Emitter<ChatState> emit,
  ) async {
    emit(state.copyWith(isPerformingAction: true));
    try {
      await _chatRepository.deleteMessage(
        event.chatId,
        event.messageId,
        forEveryone: event.forEveryone,
      );

      final updatedMessages =
          state.messages.where((m) => m.id != event.messageId).toList();

      // Update the chat list's last message if the deleted message was the last one
      final updatedChats = _updateChatListAfterDeletion(
        event.chatId,
        event.messageId,
        updatedMessages,
      );

      emit(state.copyWith(
        isPerformingAction: false,
        messages: updatedMessages,
        chats: updatedChats,
      ));
    } catch (e) {
      emit(state.copyWith(
        isPerformingAction: false,
        errorMessage: e.toString(),
      ));
    }
  }

  /// Handle remote message deletion from WebSocket
  void _onChatMessageDeletedRemote(
    ChatMessageDeletedRemote event,
    Emitter<ChatState> emit,
  ) {
    final deletedEvent = event.event;

    // Remove the message from the messages list (if we're viewing this chat)
    final updatedMessages = state.currentChat?.id == deletedEvent.chatId
        ? state.messages.where((m) => m.id != deletedEvent.messageId).toList()
        : state.messages;

    // Update the chat list's last message
    final updatedChats = _updateChatListAfterDeletion(
      deletedEvent.chatId,
      deletedEvent.messageId,
      state.currentChat?.id == deletedEvent.chatId ? updatedMessages : null,
    );

    emit(state.copyWith(messages: updatedMessages, chats: updatedChats));
  }

  /// Helper to update chat list after a message deletion
  List<Chat> _updateChatListAfterDeletion(
    String chatId,
    String deletedMessageId,
    List<Message>? currentMessages,
  ) {
    // Check if we're currently viewing this chat
    final isCurrentChat = _currentChatId == chatId;

    return state.chats.map((chat) {
      if (chat.id != chatId) return chat;

      // If we have the messages for this chat, use the new last message
      if (currentMessages != null && currentMessages.isNotEmpty) {
        final lastMsg =
            currentMessages.first; // Messages are sorted newest first
        return chat.copyWith(
          lastMessage: lastMsg.content,
          lastMessageAt: lastMsg.createdAt,
        );
      }

      // If the deleted message was likely the last message, show placeholder
      // Also increment unread if not viewing this chat (to show the red indicator)
      return chat.copyWith(
        lastMessage: '🗑️ Message deleted',
        unreadCount: isCurrentChat ? chat.unreadCount : chat.unreadCount + 1,
      );
    }).toList();
  }

  void _onChatMessageStatusChanged(
    ChatMessageStatusChanged event,
    Emitter<ChatState> emit,
  ) {
    final statusEvent = event.event;

    // If this is a "read" status update, update all messages in this chat
    // that are not yet read. The backend sends the last message ID, but
    // when the recipient reads a chat, ALL messages become "seen".
    final updatedMessages = state.messages.map((m) {
      // If this is the specific message
      if (m.id == statusEvent.messageId) {
        return m.copyWith(status: statusEvent.status);
      }
      // For "read" status, update all unread messages in the same chat
      // that were sent by the current user (we're viewing the chat, so these
      // are the messages the other person is marking as read)
      if (statusEvent.status == MessageStatus.read &&
          statusEvent.chatId == state.currentChat?.id &&
          m.status != MessageStatus.read) {
        return m.copyWith(status: MessageStatus.read);
      }
      return m;
    }).toList();

    emit(state.copyWith(messages: updatedMessages));
  }

  // ============================================================================
  // Pinned Message Handlers
  // ============================================================================

  Future<void> _onPinMessage(
    PinMessage event,
    Emitter<ChatState> emit,
  ) async {
    try {
      emit(state.copyWith(isPerformingAction: true));

      await _chatRepository.pinMessage(event.chatId, event.messageId);

      // Update the message in the list to show as pinned
      final updatedMessages = state.messages.map((m) {
        if (m.id == event.messageId) {
          return m.copyWith(isPinned: true, pinnedAt: DateTime.now());
        }
        return m;
      }).toList();

      // Reload pinned messages
      final pinnedMessages =
          await _chatRepository.getPinnedMessages(event.chatId);

      emit(state.copyWith(
        isPerformingAction: false,
        messages: updatedMessages,
        pinnedMessages: pinnedMessages,
      ));
    } catch (e) {
      emit(state.copyWith(
        isPerformingAction: false,
        errorMessage: 'Failed to pin message: $e',
      ));
    }
  }

  Future<void> _onUnpinMessage(
    UnpinMessage event,
    Emitter<ChatState> emit,
  ) async {
    try {
      emit(state.copyWith(isPerformingAction: true));

      await _chatRepository.unpinMessage(event.chatId, event.messageId);

      // Update the message in the list to show as unpinned
      final updatedMessages = state.messages.map((m) {
        if (m.id == event.messageId) {
          return m.copyWith(isPinned: false);
        }
        return m;
      }).toList();

      // Update pinned messages list
      final pinnedMessages =
          state.pinnedMessages.where((m) => m.id != event.messageId).toList();

      emit(state.copyWith(
        isPerformingAction: false,
        messages: updatedMessages,
        pinnedMessages: pinnedMessages,
      ));
    } catch (e) {
      emit(state.copyWith(
        isPerformingAction: false,
        errorMessage: 'Failed to unpin message: $e',
      ));
    }
  }

  Future<void> _onLoadPinnedMessages(
    LoadPinnedMessages event,
    Emitter<ChatState> emit,
  ) async {
    try {
      final pinnedMessages =
          await _chatRepository.getPinnedMessages(event.chatId);
      emit(state.copyWith(pinnedMessages: pinnedMessages));
    } catch (e) {
      // Silently fail - pinned messages are not critical
    }
  }

  // ============================================================================
  // Typing Handlers
  // ============================================================================

  void _onChatTypingSent(
    ChatTypingSent event,
    Emitter<ChatState> emit,
  ) {
    _chatRepository.sendTypingStatus(
        event.chatId, event.isTyping, event.recipientIds);
  }

  void _onChatTypingReceived(
    ChatTypingReceived event,
    Emitter<ChatState> emit,
  ) {
    final indicator = event.indicator;

    // Cancel previous timer
    _typingTimer?.cancel();

    final updatedTyping = Map<String, String>.from(state.typingUsers);

    if (indicator.isTyping) {
      // Try to get a better name if the WebSocket sent "Someone" or empty
      String typingUserName = indicator.userName;
      if (typingUserName.isEmpty || typingUserName == 'Someone') {
        // Look up the chat name from our chat list
        final chat =
            state.chats.where((c) => c.id == indicator.chatId).firstOrNull;
        if (chat != null && chat.name != null && chat.name!.isNotEmpty) {
          typingUserName = chat.name!;
        }
      }

      updatedTyping[indicator.chatId] = typingUserName;
      emit(state.copyWith(typingUsers: updatedTyping));

      // Auto-hide typing indicator after 5 seconds if no update
      _typingTimer = Timer(const Duration(seconds: 5), () {
        add(ChatTypingReceived(TypingIndicator(
          chatId: indicator.chatId,
          userId: indicator.userId,
          userName: typingUserName,
          isTyping: false,
        )));
      });
    } else {
      updatedTyping.remove(indicator.chatId);
      emit(state.copyWith(typingUsers: updatedTyping));
    }
  }

  // ============================================================================
  // Reaction Handlers
  // ============================================================================

  Future<void> _onChatReactionAdded(
    ChatReactionAdded event,
    Emitter<ChatState> emit,
  ) async {
    // Optimistic update - add reaction to UI immediately
    final messageIndex =
        state.messages.indexWhere((m) => m.id == event.messageId);
    if (messageIndex != -1) {
      final message = state.messages[messageIndex];
      final updatedReactions = List<Reaction>.from(message.reactions)
        ..add(Reaction(
          userId: event.userId,
          emoji: event.emoji,
          createdAt: DateTime.now(),
        ));
      final updatedMessage = message.copyWith(reactions: updatedReactions);
      final updatedMessages = List<Message>.from(state.messages);
      updatedMessages[messageIndex] = updatedMessage;
      emit(state.copyWith(messages: updatedMessages));
    }

    try {
      await _chatRepository.addReaction(
          event.chatId, event.messageId, event.emoji);
    } catch (e) {
      // Revert on error
      if (messageIndex != -1) {
        final message = state.messages[messageIndex];
        final revertedReactions = List<Reaction>.from(message.reactions)
          ..removeWhere(
              (r) => r.userId == event.userId && r.emoji == event.emoji);
        final revertedMessage = message.copyWith(reactions: revertedReactions);
        final revertedMessages = List<Message>.from(state.messages);
        revertedMessages[messageIndex] = revertedMessage;
        emit(state.copyWith(
            messages: revertedMessages, errorMessage: e.toString()));
      }
    }
  }

  Future<void> _onChatReactionRemoved(
    ChatReactionRemoved event,
    Emitter<ChatState> emit,
  ) async {
    // Store original reactions for potential revert
    final messageIndex =
        state.messages.indexWhere((m) => m.id == event.messageId);
    Reaction? removedReaction;

    if (messageIndex != -1) {
      final message = state.messages[messageIndex];
      removedReaction = message.reactions.firstWhere(
        (r) => r.userId == event.userId && r.emoji == event.emoji,
        orElse: () => Reaction(userId: event.userId, emoji: event.emoji),
      );

      // Optimistic update - remove reaction from UI immediately
      final updatedReactions = List<Reaction>.from(message.reactions)
        ..removeWhere(
            (r) => r.userId == event.userId && r.emoji == event.emoji);
      final updatedMessage = message.copyWith(reactions: updatedReactions);
      final updatedMessages = List<Message>.from(state.messages);
      updatedMessages[messageIndex] = updatedMessage;
      emit(state.copyWith(messages: updatedMessages));
    }

    try {
      await _chatRepository.removeReaction(event.chatId, event.messageId);
    } catch (e) {
      // Revert on error
      if (messageIndex != -1 && removedReaction != null) {
        final message = state.messages[messageIndex];
        final revertedReactions = List<Reaction>.from(message.reactions)
          ..add(removedReaction);
        final revertedMessage = message.copyWith(reactions: revertedReactions);
        final revertedMessages = List<Message>.from(state.messages);
        revertedMessages[messageIndex] = revertedMessage;
        emit(state.copyWith(
            messages: revertedMessages, errorMessage: e.toString()));
      }
    }
  }

  void _onChatReactionReceived(
    ChatReactionReceived event,
    Emitter<ChatState> emit,
  ) {
    final reactionEvent = event.event;

    // Find the message and update its reactions
    final messageIndex =
        state.messages.indexWhere((m) => m.id == reactionEvent.messageId);
    if (messageIndex == -1) return;

    final message = state.messages[messageIndex];
    List<Reaction> updatedReactions = List.from(message.reactions);

    if (reactionEvent.isAdded) {
      // Check if reaction already exists (from optimistic update)
      final alreadyExists = message.reactions.any(
        (r) =>
            r.userId == reactionEvent.userId && r.emoji == reactionEvent.emoji,
      );
      if (alreadyExists) return; // Skip - already added via optimistic update

      // Add the reaction
      updatedReactions.add(Reaction(
        userId: reactionEvent.userId,
        emoji: reactionEvent.emoji,
        createdAt: DateTime.now(),
      ));
    } else {
      // Check if reaction exists before trying to remove
      final exists = message.reactions.any(
        (r) =>
            r.userId == reactionEvent.userId && r.emoji == reactionEvent.emoji,
      );
      if (!exists) return; // Skip - already removed via optimistic update

      // Remove the reaction
      updatedReactions.removeWhere(
        (r) =>
            r.userId == reactionEvent.userId && r.emoji == reactionEvent.emoji,
      );
    }

    // Update the message with new reactions
    final updatedMessage = message.copyWith(reactions: updatedReactions);
    final updatedMessages = List<Message>.from(state.messages);
    updatedMessages[messageIndex] = updatedMessage;

    emit(state.copyWith(messages: updatedMessages));
  }

  // ============================================================================
  // Block Status Handlers
  // ============================================================================

  void _onChatBlockStatusChanged(
    ChatBlockStatusChanged event,
    Emitter<ChatState> emit,
  ) {
    final blockEvent = event.event;
    final currentChat = state.currentChat;

    print(
        '🚫 ChatBloc _onChatBlockStatusChanged: currentChat=${currentChat?.id}, otherUserId=${currentChat?.otherUserId}, blockerId=${blockEvent.blockerId}, blocked=${blockEvent.blocked}');

    // Check if the current chat is affected by this block status change
    if (currentChat == null) return;

    // If the blocker is the other user in the current chat
    if (currentChat.otherUserId == blockEvent.blockerId) {
      // Update the current chat's block status
      final updatedChat = currentChat.copyWith(
        isBlocked: blockEvent.blocked,
        blockedByMe: false, // The other user blocked/unblocked us
      );

      print(
          '🚫 ChatBloc: Updating chat block status - isBlocked: ${updatedChat.isBlocked}, blockedByMe: ${updatedChat.blockedByMe}');

      emit(state.copyWith(currentChat: updatedChat));
    }
  }

  @override
  Future<void> close() {
    _messageSubscription?.cancel();
    _globalMessageSubscription?.cancel();
    _typingSubscription?.cancel();
    _reactionSubscription?.cancel();
    _statusSubscription?.cancel();
    _deleteSubscription?.cancel();
    _blockStatusSubscription?.cancel();
    _chatsRefreshedSubscription?.cancel();
    _typingTimer?.cancel();
    return super.close();
  }
}
