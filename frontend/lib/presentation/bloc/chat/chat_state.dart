import 'package:equatable/equatable.dart';
import '../../../domain/entities/chat.dart';
import '../../../domain/entities/message.dart';

enum ChatStatus { initial, loading, success, failure }

class ChatState extends Equatable {
  final ChatStatus status;
  final List<Chat> chats;
  final Chat? currentChat;
  final List<Message> messages;
  final List<Message> pinnedMessages;
  final bool hasMoreMessages;
  final bool isLoadingMoreMessages;
  final bool isSending;
  final String? errorMessage;
  // Typing indicator state
  final Map<String, String> typingUsers; // chatId -> userName
  // Action states
  final bool isPerformingAction;

  const ChatState({
    this.status = ChatStatus.initial,
    this.chats = const [],
    this.currentChat,
    this.messages = const [],
    this.pinnedMessages = const [],
    this.hasMoreMessages = true,
    this.isLoadingMoreMessages = false,
    this.isSending = false,
    this.errorMessage,
    this.typingUsers = const {},
    this.isPerformingAction = false,
  });

  ChatState copyWith({
    ChatStatus? status,
    List<Chat>? chats,
    Chat? currentChat,
    List<Message>? messages,
    List<Message>? pinnedMessages,
    bool? hasMoreMessages,
    bool? isLoadingMoreMessages,
    bool? isSending,
    String? errorMessage,
    Map<String, String>? typingUsers,
    bool? isPerformingAction,
  }) {
    return ChatState(
      status: status ?? this.status,
      chats: chats ?? this.chats,
      currentChat: currentChat ?? this.currentChat,
      messages: messages ?? this.messages,
      pinnedMessages: pinnedMessages ?? this.pinnedMessages,
      hasMoreMessages: hasMoreMessages ?? this.hasMoreMessages,
      isLoadingMoreMessages:
          isLoadingMoreMessages ?? this.isLoadingMoreMessages,
      isSending: isSending ?? this.isSending,
      errorMessage: errorMessage,
      typingUsers: typingUsers ?? this.typingUsers,
      isPerformingAction: isPerformingAction ?? this.isPerformingAction,
    );
  }

  /// Check if a specific user is typing in a specific chat
  bool isUserTypingInChat(String chatId) => typingUsers.containsKey(chatId);

  /// Get the name of the user typing in a chat
  String? getTypingUserName(String chatId) => typingUsers[chatId];

  @override
  List<Object?> get props => [
        status,
        chats,
        currentChat,
        messages,
        pinnedMessages,
        hasMoreMessages,
        isLoadingMoreMessages,
        isSending,
        errorMessage,
        typingUsers,
        isPerformingAction,
      ];
}

// Additional state classes for cleaner state checking
class ChatInitial extends ChatState {
  const ChatInitial() : super();
}

class ChatLoading extends ChatState {
  const ChatLoading() : super(status: ChatStatus.loading);
}

class ChatsLoaded extends ChatState {
  const ChatsLoaded({
    required List<Chat> chats,
  }) : super(status: ChatStatus.success, chats: chats);
}

class ChatMessagesLoaded extends ChatState {
  const ChatMessagesLoaded({
    required List<Message> messages,
    required Chat? currentChat,
    bool hasMore = true,
  }) : super(
          status: ChatStatus.success,
          messages: messages,
          currentChat: currentChat,
          hasMoreMessages: hasMore,
        );
}

class ChatError extends ChatState {
  final String message;

  const ChatError(this.message)
      : super(status: ChatStatus.failure, errorMessage: message);

  @override
  List<Object?> get props => [message];
}

class ChatActionSuccess extends ChatState {
  final String actionMessage;

  const ChatActionSuccess(this.actionMessage)
      : super(status: ChatStatus.success);

  @override
  List<Object?> get props => [actionMessage];
}
