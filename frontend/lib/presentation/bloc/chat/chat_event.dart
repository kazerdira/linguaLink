import 'package:equatable/equatable.dart';
import '../../../domain/entities/chat.dart';
import '../../../domain/entities/message.dart';
import '../../../domain/repositories/i_chat_repository.dart';

abstract class ChatEvent extends Equatable {
  const ChatEvent();

  @override
  List<Object?> get props => [];
}

// ============================================================================
// Chat List Events
// ============================================================================

class LoadChats extends ChatEvent {
  final String? type;
  final int limit;
  final int offset;

  const LoadChats({this.type, this.limit = 20, this.offset = 0});

  @override
  List<Object?> get props => [type, limit, offset];
}

class RefreshChats extends ChatEvent {
  const RefreshChats();
}

/// Updates chat list when background refresh completes
class ChatsRefreshedFromBackground extends ChatEvent {
  final List<Chat> chats;
  const ChatsRefreshedFromBackground(this.chats);

  @override
  List<Object?> get props => [chats];
}

/// Updates chat list when a new message arrives (for unread count, last message)
class ChatListMessageReceived extends ChatEvent {
  final Message message;
  const ChatListMessageReceived(this.message);

  @override
  List<Object?> get props => [message];
}

/// Updates chat list when a reaction is received (to show "😀 reacted to your message")
class ChatListReactionReceived extends ChatEvent {
  final ReactionEvent event;
  const ChatListReactionReceived(this.event);

  @override
  List<Object?> get props => [event];
}

// ============================================================================
// Single Chat Events
// ============================================================================

class ChatStarted extends ChatEvent {
  final String chatId;
  final bool forceRefresh;
  const ChatStarted(this.chatId, {this.forceRefresh = false});

  @override
  List<Object?> get props => [chatId, forceRefresh];
}

/// Opens a direct chat with a user (creates if doesn't exist)
class OpenDirectChat extends ChatEvent {
  final String userId;
  const OpenDirectChat(this.userId);

  @override
  List<Object?> get props => [userId];
}

/// Called when leaving a chat screen to clear current chat state
class ChatClosed extends ChatEvent {
  const ChatClosed();
}

class ChatDeleted extends ChatEvent {
  final String chatId;
  const ChatDeleted(this.chatId);

  @override
  List<Object?> get props => [chatId];
}

class ChatMuted extends ChatEvent {
  final String chatId;
  final int durationHours;

  const ChatMuted({required this.chatId, this.durationHours = 0});

  @override
  List<Object?> get props => [chatId, durationHours];
}

class ChatUnmuted extends ChatEvent {
  final String chatId;
  const ChatUnmuted(this.chatId);

  @override
  List<Object?> get props => [chatId];
}

class ChatPinned extends ChatEvent {
  final String chatId;
  const ChatPinned(this.chatId);

  @override
  List<Object?> get props => [chatId];
}

class ChatUnpinned extends ChatEvent {
  final String chatId;
  const ChatUnpinned(this.chatId);

  @override
  List<Object?> get props => [chatId];
}

class ChatMarkedAsRead extends ChatEvent {
  final String chatId;
  const ChatMarkedAsRead(this.chatId);

  @override
  List<Object?> get props => [chatId];
}

// ============================================================================
// Message Events
// ============================================================================

class LoadMessages extends ChatEvent {
  final String chatId;
  final int limit;
  final String? beforeId;

  const LoadMessages({
    required this.chatId,
    this.limit = 50,
    this.beforeId,
  });

  @override
  List<Object?> get props => [chatId, limit, beforeId];
}

class ChatMessageSent extends ChatEvent {
  final String chatId;
  final String content;
  final MessageType type;
  final String? replyToId;

  const ChatMessageSent({
    required this.chatId,
    required this.content,
    this.type = MessageType.text,
    this.replyToId,
  });

  @override
  List<Object?> get props => [chatId, content, type, replyToId];
}

class ChatMessageReceived extends ChatEvent {
  final Message message;
  const ChatMessageReceived(this.message);

  @override
  List<Object?> get props => [message];
}

class ChatMessageEdited extends ChatEvent {
  final String chatId;
  final String messageId;
  final String newContent;

  const ChatMessageEdited({
    required this.chatId,
    required this.messageId,
    required this.newContent,
  });

  @override
  List<Object?> get props => [chatId, messageId, newContent];
}

class ChatMessageDeleted extends ChatEvent {
  final String chatId;
  final String messageId;
  final bool forEveryone;

  const ChatMessageDeleted({
    required this.chatId,
    required this.messageId,
    this.forEveryone = false,
  });

  @override
  List<Object?> get props => [chatId, messageId, forEveryone];
}

class ChatMessageStatusChanged extends ChatEvent {
  final MessageStatusEvent event;
  const ChatMessageStatusChanged(this.event);

  @override
  List<Object?> get props => [event];
}

/// Event triggered when a message is deleted remotely via WebSocket
class ChatMessageDeletedRemote extends ChatEvent {
  final MessageDeletedEvent event;
  const ChatMessageDeletedRemote(this.event);

  @override
  List<Object?> get props => [event];
}

// ============================================================================
// Pinned Message Events
// ============================================================================

/// Pin a message (group admin only)
class PinMessage extends ChatEvent {
  final String chatId;
  final String messageId;

  const PinMessage({
    required this.chatId,
    required this.messageId,
  });

  @override
  List<Object?> get props => [chatId, messageId];
}

/// Unpin a message (group admin only)
class UnpinMessage extends ChatEvent {
  final String chatId;
  final String messageId;

  const UnpinMessage({
    required this.chatId,
    required this.messageId,
  });

  @override
  List<Object?> get props => [chatId, messageId];
}

/// Load pinned messages for a chat
class LoadPinnedMessages extends ChatEvent {
  final String chatId;

  const LoadPinnedMessages({required this.chatId});

  @override
  List<Object?> get props => [chatId];
}

// ============================================================================
// Typing Events
// ============================================================================

class ChatTypingSent extends ChatEvent {
  final String chatId;
  final bool isTyping;
  final List<String> recipientIds;

  const ChatTypingSent(this.chatId, this.isTyping, this.recipientIds);

  @override
  List<Object?> get props => [chatId, isTyping, recipientIds];
}

class ChatTypingReceived extends ChatEvent {
  final TypingIndicator indicator;

  const ChatTypingReceived(this.indicator);

  @override
  List<Object?> get props => [indicator];
}

// ============================================================================
// Reaction Events
// ============================================================================

class ChatReactionAdded extends ChatEvent {
  final String chatId;
  final String messageId;
  final String emoji;
  final String userId;

  const ChatReactionAdded({
    required this.chatId,
    required this.messageId,
    required this.emoji,
    required this.userId,
  });

  @override
  List<Object?> get props => [chatId, messageId, emoji, userId];
}

class ChatReactionRemoved extends ChatEvent {
  final String chatId;
  final String messageId;
  final String userId;
  final String emoji;

  const ChatReactionRemoved({
    required this.chatId,
    required this.messageId,
    required this.userId,
    required this.emoji,
  });

  @override
  List<Object?> get props => [chatId, messageId, userId, emoji];
}

class ChatReactionReceived extends ChatEvent {
  final ReactionEvent event;

  const ChatReactionReceived(this.event);

  @override
  List<Object?> get props => [event];
}

// ============================================================================
// Block Status Events
// ============================================================================

/// Event triggered when block status changes via WebSocket
class ChatBlockStatusChanged extends ChatEvent {
  final BlockStatusEvent event;
  const ChatBlockStatusChanged(this.event);

  @override
  List<Object?> get props => [event];
}
