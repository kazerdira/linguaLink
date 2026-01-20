import 'dart:ui';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_animate/flutter_animate.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import '../../../core/theme/app_theme.dart';
import '../../../core/widgets/app_widgets.dart';
import '../../../core/network/api_client.dart';
import '../../../data/models/poll_model.dart';
import '../../../data/models/event_model.dart';
import '../../../data/services/websocket_service.dart';
import '../../../domain/entities/message.dart';
import '../../../domain/entities/poll.dart';
import '../../../domain/entities/event.dart';
import '../../../domain/repositories/i_chat_repository.dart'
    show IChatRepository;
import '../../../data/repositories/chat_repository.dart';
import '../../bloc/chat/bloc.dart';
import '../../bloc/auth/auth_bloc.dart';
import '../../bloc/connection/connection_bloc.dart';
import '../../bloc/connection/connection_event.dart';
import '../../bloc/connection/connection_state.dart' as conn;
import '../profile/user_profile_screen.dart';
import 'widgets/widgets.dart';

class ChatScreen extends StatefulWidget {
  final String? chatId;
  final String? userId; // User ID for direct chat (will create/get chat)
  final String? oderId; // ID of the other user for presence tracking
  final String userName;
  final String userAvatar;
  final bool isOnline;
  final String? userLanguage; // Native language of the other user
  final bool isGroupChat; // Whether this is a group chat
  final String? groupId; // Group ID for navigation back to group detail
  final bool isGroupAdmin; // Whether current user is admin of the group

  const ChatScreen({
    super.key,
    this.chatId,
    this.userId,
    this.oderId,
    required this.userName,
    this.userAvatar = '',
    this.isOnline = false,
    this.userLanguage,
    this.isGroupChat = false,
    this.groupId,
    this.isGroupAdmin = false,
  }) : assert(chatId != null || userId != null,
            'Either chatId or userId must be provided');

  @override
  State<ChatScreen> createState() => _ChatScreenState();
}

class _ChatScreenState extends State<ChatScreen> {
  final TextEditingController _messageController = TextEditingController();
  final ScrollController _scrollController = ScrollController();
  final FocusNode _inputFocusNode = FocusNode();
  bool _showSendButton = false;
  bool _isSendingTyping = false; // Track if we're sending typing status
  String? _activeChatId; // Track the actual chat ID once loaded
  Message? _replyingToMessage; // Message being replied to
  Message? _editingMessage; // Message being edited

  // Cache for poll and event data in messages
  final Map<String, Poll> _pollCache = {};
  final Map<String, GroupEvent> _eventCache = {};
  final Set<String> _loadingPollIds = {};
  final Set<String> _loadingEventIds = {};

  // Cache bloc reference to avoid context access in dispose
  late final ChatBloc _chatBloc;

  /// Get the current active chat ID (from state if opened by userId, or from widget)
  String? get _currentChatId =>
      _activeChatId ?? _chatBloc.state.currentChat?.id ?? widget.chatId;

  /// Get the recipient IDs for typing indicator (other participants)
  List<String> get _recipientIds {
    // Try to get from state first (most accurate)
    final chat = _chatBloc.state.currentChat;
    if (chat?.otherUserId != null) {
      return [chat!.otherUserId!];
    }
    // Fall back to widget parameter
    if (widget.oderId != null) {
      return [widget.oderId!];
    }
    if (widget.userId != null) {
      return [widget.userId!];
    }
    return [];
  }

  /// Check if the current user has typing indicator enabled
  bool get _canSendTypingIndicator {
    final user = context.read<AuthBloc>().state.user;
    return user?.privacySettings.sendTypingIndicator ?? true;
  }

  @override
  void initState() {
    super.initState();
    _chatBloc = context.read<ChatBloc>();
    _messageController.addListener(_onTextChanged);

    // Ensure ChatRepository has the current user ID for reaction caching
    final currentUserId = context.read<AuthBloc>().state.user?.id;
    if (currentUserId != null) {
      final chatRepo = context.read<IChatRepository>();
      if (chatRepo is ChatRepository) {
        chatRepo.setCurrentUserId(currentUserId);
      }
    }

    // Set current chat ID in WebSocketService to suppress notifications for this chat
    final wsService =
        RepositoryProvider.of<WebSocketService>(context, listen: false);
    if (widget.chatId != null && widget.chatId!.isNotEmpty) {
      wsService.setCurrentChatId(widget.chatId);
    }

    // Initialize chat - either by chatId or by userId (for direct chats)
    if (widget.chatId != null && widget.chatId!.isNotEmpty) {
      _activeChatId = widget.chatId;
      _chatBloc.add(ChatStarted(widget.chatId!));

      // Load pinned messages for group chats
      if (widget.isGroupChat) {
        _chatBloc.add(LoadPinnedMessages(chatId: widget.chatId!));
      }
    } else if (widget.userId != null && widget.userId!.isNotEmpty) {
      _chatBloc.add(OpenDirectChat(widget.userId!));
    }
  }

  void _onTextChanged() {
    final hasText = _messageController.text.isNotEmpty;
    if (hasText != _showSendButton) {
      setState(() => _showSendButton = hasText);
    }

    // Don't send typing if user has disabled it in privacy settings
    if (!_canSendTypingIndicator) return;

    // Get current chat ID
    final chatId = _currentChatId;
    if (chatId == null) return;

    final recipients = _recipientIds;
    if (recipients.isEmpty) return;

    // Send typing status to server
    if (hasText && !_isSendingTyping) {
      _isSendingTyping = true;
      _chatBloc.add(ChatTypingSent(chatId, true, recipients));
    } else if (!hasText && _isSendingTyping) {
      _isSendingTyping = false;
      _chatBloc.add(ChatTypingSent(chatId, false, recipients));
    }
  }

  @override
  void dispose() {
    // Send stop typing when leaving (use cached bloc reference)
    final chatId = _currentChatId;
    final recipients = _recipientIds;
    if (_isSendingTyping && chatId != null && recipients.isNotEmpty) {
      _chatBloc.add(ChatTypingSent(chatId, false, recipients));
    }
    // Clear current chat ID in WebSocketService to re-enable notifications
    try {
      RepositoryProvider.of<WebSocketService>(context, listen: false)
          .setCurrentChatId(null);
    } catch (_) {
      // Context may not be available during dispose
    }
    // Clear current chat state
    _chatBloc.add(const ChatClosed());
    _messageController.removeListener(_onTextChanged);
    _messageController.dispose();
    _scrollController.dispose();
    _inputFocusNode.dispose();
    super.dispose();
  }

  /// Get the groupId from widget or from currentChat
  String? get _effectiveGroupId =>
      widget.groupId ?? _chatBloc.state.currentChat?.groupId;

  /// Load poll data for a poll message
  Future<void> _loadPollData(String pollId) async {
    final groupId = _effectiveGroupId;
    debugPrint(
        '⏳ _loadPollData called: pollId=$pollId, widget.groupId=${widget.groupId}, currentChat.groupId=${_chatBloc.state.currentChat?.groupId}, effectiveGroupId=$groupId');
    if (_pollCache.containsKey(pollId) || _loadingPollIds.contains(pollId)) {
      debugPrint('⏳ _loadPollData: Already cached or loading, skipping');
      return;
    }
    if (groupId == null) {
      debugPrint('❌ _loadPollData: groupId is NULL! Cannot load poll');
      return;
    }

    _loadingPollIds.add(pollId);
    try {
      debugPrint(
          '🌐 _loadPollData: Fetching poll from API for groupId=$groupId...');
      final apiClient = RepositoryProvider.of<ApiClient>(context);
      final response = await apiClient.getPoll(groupId, pollId);
      debugPrint('✅ _loadPollData: Poll loaded successfully: $response');
      final poll = PollModel.fromJson(response['poll']);
      if (mounted) {
        setState(() {
          _pollCache[pollId] = poll;
        });
      }
    } catch (e) {
      debugPrint('❌ Failed to load poll $pollId: $e');
    } finally {
      _loadingPollIds.remove(pollId);
    }
  }

  /// Load event data for an event message
  Future<void> _loadEventData(String eventId) async {
    final groupId = _effectiveGroupId;
    debugPrint(
        '⏳ _loadEventData called: eventId=$eventId, effectiveGroupId=$groupId');
    if (_eventCache.containsKey(eventId) ||
        _loadingEventIds.contains(eventId)) {
      return;
    }
    if (groupId == null) {
      debugPrint('❌ _loadEventData: groupId is NULL! Cannot load event');
      return;
    }

    _loadingEventIds.add(eventId);
    try {
      debugPrint('🌐 _loadEventData: Fetching event from API...');
      final apiClient = RepositoryProvider.of<ApiClient>(context);
      final response = await apiClient.getEvent(groupId, eventId);
      debugPrint('✅ _loadEventData: Event loaded successfully: $response');
      final event = GroupEventModel.fromJson(response['event']);
      if (mounted) {
        setState(() {
          _eventCache[eventId] = event;
        });
      }
    } catch (e) {
      debugPrint('❌ Failed to load event $eventId: $e');
    } finally {
      _loadingEventIds.remove(eventId);
    }
  }

  void _markMessagesAsRead(List<Message> messages) {
    // Mark the last message as read if it's not from the current user
    if (messages.isEmpty) return;
    final currentUserId = context.read<AuthBloc>().state.user?.id ?? '';
    final chatId = _currentChatId;
    if (chatId == null) return;

    // Find the last message not sent by us
    final unreadMessages = messages
        .where((m) =>
            m.senderId != currentUserId && m.status != MessageStatus.read)
        .toList();
    if (unreadMessages.isNotEmpty) {
      context.read<ChatBloc>().add(ChatMarkedAsRead(chatId));
    }
  }

  void _onLeaveChat() {
    // Clear current chat ID in WebSocketService to re-enable notifications
    try {
      RepositoryProvider.of<WebSocketService>(context, listen: false)
          .setCurrentChatId(null);
    } catch (_) {
      // Context may not be available
    }
    // Clear current chat state immediately when leaving
    _chatBloc.add(const ChatClosed());
  }

  @override
  Widget build(BuildContext context) {
    return PopScope(
      onPopInvokedWithResult: (didPop, result) {
        if (didPop) _onLeaveChat();
      },
      child: MultiBlocListener(
        listeners: [
          BlocListener<ChatBloc, ChatState>(
            listenWhen: (previous, current) =>
                previous.status != current.status &&
                current.status == ChatStatus.success,
            listener: (context, state) {
              _markMessagesAsRead(state.messages);
              // Update currentChatId if it was opened via OpenDirectChat
              if (state.currentChat?.id != null && _activeChatId == null) {
                _activeChatId = state.currentChat!.id;
                RepositoryProvider.of<WebSocketService>(context, listen: false)
                    .setCurrentChatId(state.currentChat!.id);
              }
            },
          ),
          // Listen for errors (e.g., edit/delete failures)
          BlocListener<ChatBloc, ChatState>(
            listenWhen: (previous, current) =>
                previous.errorMessage != current.errorMessage &&
                current.errorMessage != null &&
                current.errorMessage!.isNotEmpty,
            listener: (context, state) {
              ScaffoldMessenger.of(context).showSnackBar(
                SnackBar(
                  content: Text(state.errorMessage!),
                  backgroundColor: AppColors.error,
                  duration: const Duration(seconds: 3),
                ),
              );
            },
          ),
          // Listen for block/unblock events to refresh chat
          BlocListener<ConnectionBloc, conn.ConnectionState>(
            listener: (context, state) {
              if (state is conn.UserBlocked || state is conn.UserUnblocked) {
                // Refresh the chat to get updated block status (force refresh to bypass cache)
                final chatId = _currentChatId;
                if (chatId != null) {
                  debugPrint(
                      '🚫 Block status changed, refreshing chat $chatId with forceRefresh');
                  context
                      .read<ChatBloc>()
                      .add(ChatStarted(chatId, forceRefresh: true));
                }
              }
            },
          ),
        ],
        child: GestureDetector(
          onTap: () => FocusScope.of(context).unfocus(),
          child: Scaffold(
            extendBody: true,
            extendBodyBehindAppBar: true,
            resizeToAvoidBottomInset: true,
            body: Container(
              decoration: const BoxDecoration(
                gradient: AppColors.darkGradient,
              ),
              child: Stack(
                children: [
                  // LAYER 1: Messages List (fills entire screen)
                  Positioned.fill(
                    child: BlocBuilder<ChatBloc, ChatState>(
                      builder: (context, state) {
                        if (state.status == ChatStatus.loading) {
                          return const ChatLoadingState();
                        }
                        if (state.status == ChatStatus.failure) {
                          return ChatErrorState(
                            onRetry: () {
                              if (widget.chatId != null) {
                                context
                                    .read<ChatBloc>()
                                    .add(ChatStarted(widget.chatId!));
                              } else if (widget.userId != null) {
                                context
                                    .read<ChatBloc>()
                                    .add(OpenDirectChat(widget.userId!));
                              }
                            },
                          );
                        }

                        final messages = state.messages;
                        final chatId = state.currentChat?.id ?? '';
                        final isOtherTyping = state.isUserTypingInChat(chatId);

                        if (messages.isEmpty) {
                          return ChatEmptyState(userName: widget.userName);
                        }

                        return _buildMessagesList(
                          messages,
                          isOtherTyping,
                          state.getTypingUserName(chatId),
                        );
                      },
                    ),
                  ),

                  // LAYER 2: Header (Floating Glass at Top)
                  Positioned(
                    top: 0,
                    left: 0,
                    right: 0,
                    child: _buildPremiumHeader(),
                  ),

                  // LAYER 2.5: Pinned Messages Banner (below header)
                  if (widget.isGroupChat)
                    Positioned(
                      top: MediaQuery.of(context).padding.top + 70,
                      left: 0,
                      right: 0,
                      child: BlocBuilder<ChatBloc, ChatState>(
                        buildWhen: (prev, curr) =>
                            prev.pinnedMessages != curr.pinnedMessages,
                        builder: (context, state) {
                          if (state.pinnedMessages.isEmpty) {
                            return const SizedBox.shrink();
                          }
                          return _buildPinnedMessagesBanner(
                              state.pinnedMessages);
                        },
                      ),
                    ),

                  // LAYER 3: Input Area (Floating Glass at Bottom)
                  Positioned(
                    bottom: 0,
                    left: 0,
                    right: 0,
                    child: BlocBuilder<ChatBloc, ChatState>(
                      buildWhen: (prev, curr) {
                        // Rebuild when currentChat changes or block status changes
                        if (prev.currentChat?.id != curr.currentChat?.id)
                          return true;
                        if (prev.currentChat?.isBlocked !=
                            curr.currentChat?.isBlocked) return true;
                        if (prev.currentChat?.blockedByMe !=
                            curr.currentChat?.blockedByMe) return true;
                        return false;
                      },
                      builder: (context, state) {
                        final chat = state.currentChat;
                        debugPrint(
                            '🚫 ChatScreen INPUT: currentChat=${chat?.id}, isBlocked=${chat?.isBlocked}, blockedByMe=${chat?.blockedByMe}');
                        if (chat != null && chat.isBlocked) {
                          return _buildBlockedInputArea(chat.blockedByMe);
                        }
                        return _buildPremiumInputArea();
                      },
                    ),
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }

  /// Build blocked input area with appropriate message
  Widget _buildBlockedInputArea(bool blockedByMe) {
    return ClipRRect(
      borderRadius: const BorderRadius.vertical(top: Radius.circular(32)),
      child: BackdropFilter(
        filter: ImageFilter.blur(sigmaX: 20, sigmaY: 20),
        child: Container(
          decoration: BoxDecoration(
            color: Colors.black.withOpacity(0.3),
            borderRadius: const BorderRadius.vertical(top: Radius.circular(32)),
          ),
          child: SafeArea(
            top: false,
            child: Padding(
              padding: const EdgeInsets.fromLTRB(16, 16, 16, 12),
              child: blockedByMe
                  ? _buildBlockedByMeContent()
                  : _buildBlockedByOtherContent(),
            ),
          ),
        ),
      ),
    );
  }

  /// Content when current user blocked the other user
  Widget _buildBlockedByMeContent() {
    return Row(
      children: [
        Container(
          padding: const EdgeInsets.all(10),
          decoration: BoxDecoration(
            color: AppColors.warning.withOpacity(0.15),
            borderRadius: BorderRadius.circular(12),
          ),
          child: const Icon(
            Icons.block_rounded,
            color: AppColors.warning,
            size: 24,
          ),
        ),
        const SizedBox(width: 12),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            mainAxisSize: MainAxisSize.min,
            children: [
              const Text(
                'You blocked this user',
                style: TextStyle(
                  color: Colors.white,
                  fontSize: 14,
                  fontWeight: FontWeight.w600,
                ),
              ),
              const SizedBox(height: 2),
              Text(
                'Unblock to send messages',
                style: TextStyle(
                  color: Colors.white.withOpacity(0.5),
                  fontSize: 12,
                ),
              ),
            ],
          ),
        ),
        TextButton(
          onPressed: _unblockUser,
          style: TextButton.styleFrom(
            backgroundColor: AppColors.primary.withOpacity(0.15),
            shape: RoundedRectangleBorder(
              borderRadius: BorderRadius.circular(12),
            ),
            padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 10),
          ),
          child: const Text(
            'Unblock',
            style: TextStyle(
              color: AppColors.primary,
              fontWeight: FontWeight.w600,
            ),
          ),
        ),
      ],
    );
  }

  /// Content when the other user blocked current user
  Widget _buildBlockedByOtherContent() {
    return Row(
      children: [
        Container(
          padding: const EdgeInsets.all(10),
          decoration: BoxDecoration(
            color: AppColors.error.withOpacity(0.15),
            borderRadius: BorderRadius.circular(12),
          ),
          child: const Icon(
            Icons.block_rounded,
            color: AppColors.error,
            size: 24,
          ),
        ),
        const SizedBox(width: 12),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            mainAxisSize: MainAxisSize.min,
            children: [
              const Text(
                'You can\'t message this user',
                style: TextStyle(
                  color: Colors.white,
                  fontSize: 14,
                  fontWeight: FontWeight.w600,
                ),
              ),
              const SizedBox(height: 2),
              Text(
                'This conversation has been restricted',
                style: TextStyle(
                  color: Colors.white.withOpacity(0.5),
                  fontSize: 12,
                ),
              ),
            ],
          ),
        ),
      ],
    );
  }

  /// Unblock the user
  void _unblockUser() {
    final chat = _chatBloc.state.currentChat;
    if (chat?.otherUserId != null) {
      context.read<ConnectionBloc>().add(UnblockUser(chat!.otherUserId!));
      // Refresh the chat to update block status
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text('${widget.userName} has been unblocked'),
          backgroundColor: AppColors.success,
          behavior: SnackBarBehavior.floating,
          shape:
              RoundedRectangleBorder(borderRadius: BorderRadius.circular(12)),
        ),
      );
      // The BlocListener for ConnectionBloc will handle the refresh with forceRefresh
    }
  }

  Widget _buildMessagesList(
      List<Message> messages, bool isOtherTyping, String? typingUserName) {
    return ListView.builder(
      controller: _scrollController,
      reverse: true,
      padding: const EdgeInsets.only(
        top: 120,
        left: 20,
        right: 20,
        bottom: 100,
      ),
      itemCount: messages.length + (isOtherTyping ? 1 : 0),
      itemBuilder: (context, index) {
        if (isOtherTyping && index == 0) {
          return TypingIndicator(
            typingUserName: typingUserName ?? widget.userName,
          );
        }

        final messageIndex = isOtherTyping ? index - 1 : index;
        final message = messages[messageIndex];
        final currentUserId = context.read<AuthBloc>().state.user?.id ?? '';
        final isMe = message.senderId == currentUserId;

        bool showDateSeparator = false;
        if (messageIndex < messages.length - 1) {
          final nextMessage = messages[messageIndex + 1];
          showDateSeparator =
              !_isSameDay(message.createdAt, nextMessage.createdAt);
        } else {
          showDateSeparator = true;
        }

        return Column(
          children: [
            if (showDateSeparator) DateSeparator(date: message.createdAt),
            _buildMessageBubble(message, isMe),
          ],
        );
      },
    );
  }

  bool _isSameDay(DateTime a, DateTime b) {
    return a.year == b.year && a.month == b.month && a.day == b.day;
  }

  /// Generate a consistent color for a sender based on their ID
  Color _getSenderColor(String senderId) {
    final colors = [
      const Color(0xFF4FC3F7), // Light blue
      const Color(0xFF81C784), // Light green
      const Color(0xFFFFB74D), // Orange
      const Color(0xFFBA68C8), // Purple
      const Color(0xFF4DD0E1), // Cyan
      const Color(0xFFFF8A65), // Deep orange
      const Color(0xFFAED581), // Light green
      const Color(0xFF7986CB), // Indigo
      const Color(0xFFF06292), // Pink
      const Color(0xFFFFD54F), // Amber
    ];
    final index = senderId.hashCode.abs() % colors.length;
    return colors[index];
  }

  Widget _buildMessageBubble(Message message, bool isMe) {
    final senderDisplayName = message.senderName ?? 'Unknown';

    // Debug: Log message type and metadata for each message
    debugPrint(
        '🔍 Message: type=${message.type}, content="${message.content.substring(0, message.content.length > 30 ? 30 : message.content.length)}", metadata=${message.metadata != null ? "pollId=${message.metadata?.pollId}, eventId=${message.metadata?.eventId}" : "null"}');

    // Handle poll message type
    if (message.type == MessageType.poll && message.metadata?.pollId != null) {
      debugPrint(
          '📊 Rendering POLL bubble for pollId=${message.metadata?.pollId}, groupId=${widget.groupId}');
      return _buildPollMessageBubble(message, isMe, senderDisplayName);
    }

    // Handle event message type
    if (message.type == MessageType.event &&
        message.metadata?.eventId != null) {
      debugPrint(
          '📅 Rendering EVENT bubble for eventId=${message.metadata?.eventId}, groupId=${widget.groupId}');
      return _buildEventMessageBubble(message, isMe, senderDisplayName);
    }

    // Regular text message
    return _buildTextMessageBubble(message, isMe, senderDisplayName);
  }

  Widget _buildPollMessageBubble(
      Message message, bool isMe, String senderDisplayName) {
    final pollId = message.metadata!.pollId!;
    final poll = _pollCache[pollId];

    debugPrint(
        '📊 _buildPollMessageBubble: pollId=$pollId, cached=${poll != null}, loading=${_loadingPollIds.contains(pollId)}, groupId=${widget.groupId}');

    // Trigger loading if not cached
    if (poll == null && !_loadingPollIds.contains(pollId)) {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        _loadPollData(pollId);
      });
    }

    if (poll == null) {
      // Show loading placeholder
      return _buildMessageLoadingPlaceholder(
        message: message,
        isMe: isMe,
        icon: Icons.poll_rounded,
        label: 'Loading poll...',
      );
    }

    return PollMessageBubble(
      poll: poll,
      isMe: isMe,
      senderName: senderDisplayName,
      createdAt: message.createdAt,
      onVote: (optionIndices) =>
          _voteOnPoll(poll.groupId, poll.id, optionIndices),
    );
  }

  Future<void> _voteOnPoll(
      String groupId, String pollId, List<int> optionIndices) async {
    try {
      final apiClient = RepositoryProvider.of<ApiClient>(context);
      final response = await apiClient.votePoll(groupId, pollId,
          optionIndices: optionIndices);
      final updatedPoll = PollModel.fromJson(response['poll']);
      if (mounted) {
        setState(() {
          _pollCache[pollId] = updatedPoll;
        });
      }
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text('Failed to vote: ${e.toString()}'),
            backgroundColor: AppColors.error,
          ),
        );
      }
    }
  }

  Widget _buildEventMessageBubble(
      Message message, bool isMe, String senderDisplayName) {
    final eventId = message.metadata!.eventId!;
    final event = _eventCache[eventId];

    // Trigger loading if not cached
    if (event == null && !_loadingEventIds.contains(eventId)) {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        _loadEventData(eventId);
      });
    }

    if (event == null) {
      // Show loading placeholder
      return _buildMessageLoadingPlaceholder(
        message: message,
        isMe: isMe,
        icon: Icons.event_rounded,
        label: 'Loading event...',
      );
    }

    return EventMessageBubble(
      event: event,
      isMe: isMe,
      senderName: senderDisplayName,
      createdAt: message.createdAt,
      onRsvp: (status) => _rsvpToEvent(event.groupId, event.id, status),
    );
  }

  Future<void> _rsvpToEvent(
      String groupId, String eventId, String status) async {
    try {
      final apiClient = RepositoryProvider.of<ApiClient>(context);
      final response =
          await apiClient.rsvpEvent(groupId, eventId, status: status);
      final updatedEvent = GroupEventModel.fromJson(response);
      if (mounted) {
        setState(() {
          _eventCache[eventId] = updatedEvent;
        });
      }
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text('Failed to RSVP: ${e.toString()}'),
            backgroundColor: AppColors.error,
          ),
        );
      }
    }
  }

  Widget _buildMessageLoadingPlaceholder({
    required Message message,
    required bool isMe,
    required IconData icon,
    required String label,
  }) {
    final time =
        "${message.createdAt.hour.toString().padLeft(2, '0')}:${message.createdAt.minute.toString().padLeft(2, '0')}";

    return Padding(
      padding: const EdgeInsets.only(bottom: 4),
      child: Row(
        mainAxisAlignment:
            isMe ? MainAxisAlignment.end : MainAxisAlignment.start,
        children: [
          Container(
            constraints: BoxConstraints(
              maxWidth: MediaQuery.of(context).size.width * 0.6,
            ),
            padding: const EdgeInsets.all(16),
            decoration: BoxDecoration(
              color: Colors.white.withOpacity(0.08),
              borderRadius: BorderRadius.circular(12),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Icon(icon, color: Colors.white.withOpacity(0.5), size: 20),
                    const SizedBox(width: 8),
                    Text(
                      label,
                      style: TextStyle(
                        color: Colors.white.withOpacity(0.5),
                        fontSize: 13,
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: 8),
                Text(
                  time,
                  style: TextStyle(
                    color: Colors.white.withOpacity(0.4),
                    fontSize: 11,
                  ),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildTextMessageBubble(
      Message message, bool isMe, String senderDisplayName) {
    final time =
        "${message.createdAt.hour.toString().padLeft(2, '0')}:${message.createdAt.minute.toString().padLeft(2, '0')}";
    final hasReactions = message.reactions.isNotEmpty;
    final hasReplyTo = message.replyTo != null;
    final showSenderName = widget.isGroupChat && !isMe;

    return Dismissible(
      key: Key('message_${message.id}'),
      direction: DismissDirection.startToEnd,
      confirmDismiss: (direction) async {
        _replyToMessage(message);
        return false; // Don't actually dismiss
      },
      background: Container(
        alignment: Alignment.centerLeft,
        padding: const EdgeInsets.only(left: 20),
        child: Icon(
          Icons.reply_rounded,
          color: AppColors.primary.withOpacity(0.7),
          size: 24,
        ),
      ),
      child: GestureDetector(
        onLongPress: () => _showMessageOptions(message, isMe),
        onDoubleTap: () => _toggleQuickReaction(message, '❤️'),
        child: Padding(
          padding: const EdgeInsets.only(bottom: 4),
          child: Row(
            mainAxisAlignment:
                isMe ? MainAxisAlignment.end : MainAxisAlignment.start,
            crossAxisAlignment: CrossAxisAlignment.end,
            children: [
              if (!isMe) ...[
                // Avatar for other user (use sender avatar in group chats)
                Container(
                  margin: const EdgeInsets.only(right: 8, bottom: 20),
                  child: UserAvatar(
                    size: 28,
                    name: widget.isGroupChat
                        ? senderDisplayName
                        : widget.userName,
                    imageUrl: widget.isGroupChat
                        ? (message.senderAvatar?.isNotEmpty == true
                            ? message.senderAvatar
                            : null)
                        : (widget.userAvatar.isNotEmpty
                            ? widget.userAvatar
                            : null),
                  ),
                ),
              ],
              Flexible(
                child: Column(
                  crossAxisAlignment:
                      isMe ? CrossAxisAlignment.end : CrossAxisAlignment.start,
                  children: [
                    // Sender name for group chats
                    if (showSenderName)
                      Padding(
                        padding: const EdgeInsets.only(left: 4, bottom: 2),
                        child: Text(
                          senderDisplayName,
                          style: TextStyle(
                            color: _getSenderColor(message.senderId),
                            fontSize: 12,
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                      ),
                    Stack(
                      clipBehavior: Clip.none,
                      children: [
                        Container(
                          constraints: BoxConstraints(
                            maxWidth: MediaQuery.of(context).size.width * 0.75,
                          ),
                          decoration: BoxDecoration(
                            gradient: isMe ? AppColors.primaryGradient : null,
                            color: isMe ? null : Colors.white.withOpacity(0.08),
                            borderRadius: BorderRadius.only(
                              topLeft: const Radius.circular(10),
                              topRight: const Radius.circular(10),
                              bottomLeft: Radius.circular(isMe ? 10 : 0),
                              bottomRight: Radius.circular(isMe ? 0 : 10),
                            ),
                            boxShadow: isMe
                                ? [
                                    BoxShadow(
                                      color: AppColors.primary.withOpacity(0.3),
                                      blurRadius: 8,
                                      offset: const Offset(0, 2),
                                    ),
                                  ]
                                : null,
                          ),
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              // Reply reference
                              if (hasReplyTo)
                                ReplyReference(
                                  replyTo: message.replyTo!,
                                  isMe: isMe,
                                  otherUserName: widget.userName,
                                ),
                              // Message content
                              Padding(
                                padding: const EdgeInsets.symmetric(
                                    horizontal: 6, vertical: 6),
                                child: Text(
                                  message.content,
                                  style: TextStyle(
                                    color: Colors.white
                                        .withOpacity(isMe ? 1.0 : 0.9),
                                    fontSize: 15,
                                    height: 1.4,
                                  ),
                                ),
                              ),
                            ],
                          ),
                        ),
                        // Reactions badge
                        if (hasReactions)
                          Positioned(
                            bottom: -10,
                            right: isMe ? null : 1,
                            left: isMe ? 1 : null,
                            child: GestureDetector(
                              onTap: () => _showReactionDetails(message),
                              child:
                                  ReactionsBadge(reactions: message.reactions),
                            ),
                          ),
                      ],
                    ),
                    const SizedBox(height: 4),
                    Row(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        Text(
                          time,
                          style: TextStyle(
                            color: Colors.white.withOpacity(0.4),
                            fontSize: 11,
                          ),
                        ),
                        if (message.isEdited) ...[
                          const SizedBox(width: 4),
                          Text(
                            'edited',
                            style: TextStyle(
                              color: Colors.white.withOpacity(0.3),
                              fontSize: 10,
                              fontStyle: FontStyle.italic,
                            ),
                          ),
                        ],
                        if (isMe) ...[
                          const SizedBox(width: 4),
                          Icon(
                            message.status == MessageStatus.read
                                ? Icons.done_all_rounded
                                : message.status == MessageStatus.delivered
                                    ? Icons.done_all_rounded
                                    : Icons.done_rounded,
                            size: 14,
                            color: message.status == MessageStatus.read
                                ? AppColors.primary
                                : Colors.white.withOpacity(0.4),
                          ),
                        ],
                      ],
                    ),
                  ],
                ),
              ),
              if (isMe) const SizedBox(width: 8),
            ],
          ),
        ),
      ),
    ).animate().fadeIn(duration: 200.ms).slideY(begin: 0.05);
  }

  void _showMessageOptions(Message message, bool isMe) {
    final currentUserId = context.read<AuthBloc>().state.user?.id ?? '';

    showMessageOptionsSheet(
      context: context,
      message: message,
      isMe: isMe,
      currentUserId: currentUserId,
      isGroupChat: widget.isGroupChat,
      isGroupAdmin: widget.isGroupAdmin,
      onReply: () => _replyToMessage(message),
      onCopy: () {
        // Copy is handled in the bottom sheet already
      },
      onEdit: () => _startEditingMessage(message),
      onDelete: () {
        if (message.canDeleteForEveryone) {
          _showDeleteConfirmation(message);
        } else {
          _deleteMessage(message, forEveryone: false);
        }
      },
      onPin: widget.isGroupChat && widget.isGroupAdmin
          ? () => _togglePinMessage(message)
          : null,
      onReaction: (emoji) => _toggleReaction(message, emoji),
    );
  }

  void _showReactionDetails(Message message) {
    showReactionDetailsSheet(context: context, message: message);
  }

  void _toggleQuickReaction(Message message, String emoji) {
    _toggleReaction(message, emoji);
  }

  void _toggleReaction(Message message, String emoji) {
    final currentUserId = context.read<AuthBloc>().state.user?.id ?? '';
    final hasReacted = message.reactions.any(
      (r) => r.userId == currentUserId && r.emoji == emoji,
    );

    if (hasReacted) {
      context.read<ChatBloc>().add(
            ChatReactionRemoved(
              chatId: _currentChatId ?? '',
              messageId: message.id,
              userId: currentUserId,
              emoji: emoji,
            ),
          );
    } else {
      context.read<ChatBloc>().add(
            ChatReactionAdded(
              chatId: _currentChatId ?? '',
              messageId: message.id,
              emoji: emoji,
              userId: currentUserId,
            ),
          );
    }
  }

  Widget _buildPremiumHeader() {
    return ChatHeader(
      userName: widget.userName,
      userAvatar: widget.userAvatar,
      userLanguage: widget.userLanguage,
      otherUserId: widget.oderId,
      isOnline: widget.isOnline,
      onBackPressed: () => Navigator.pop(context),
      onUserProfileTap: widget.isGroupChat ? _showGroupInfo : _showUserProfile,
      onVideoCallTap: () {},
      isGroupChat: widget.isGroupChat,
    );
  }

  Widget _buildPinnedMessagesBanner(List<Message> pinnedMessages) {
    final message = pinnedMessages.first;

    return GestureDetector(
      onTap: () => _showPinnedMessagesSheet(pinnedMessages),
      child: Container(
        margin: const EdgeInsets.symmetric(horizontal: 16),
        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
        decoration: BoxDecoration(
          color: AppColors.primary.withOpacity(0.15),
          borderRadius: BorderRadius.circular(12),
          border: Border.all(color: AppColors.primary.withOpacity(0.3)),
        ),
        child: Row(
          children: [
            Icon(
              Icons.push_pin_rounded,
              size: 18,
              color: AppColors.primary,
            ),
            const SizedBox(width: 8),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                mainAxisSize: MainAxisSize.min,
                children: [
                  Text(
                    'Pinned Message',
                    style: TextStyle(
                      color: AppColors.primary,
                      fontSize: 11,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                  Text(
                    message.content,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: TextStyle(
                      color: Colors.white.withOpacity(0.8),
                      fontSize: 13,
                    ),
                  ),
                ],
              ),
            ),
            if (pinnedMessages.length > 1)
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
                decoration: BoxDecoration(
                  color: AppColors.primary.withOpacity(0.2),
                  borderRadius: BorderRadius.circular(10),
                ),
                child: Text(
                  '${pinnedMessages.length}',
                  style: TextStyle(
                    color: AppColors.primary,
                    fontSize: 11,
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ),
            const SizedBox(width: 4),
            Icon(
              Icons.chevron_right_rounded,
              size: 18,
              color: Colors.white.withOpacity(0.5),
            ),
          ],
        ),
      ),
    );
  }

  void _showPinnedMessagesSheet(List<Message> pinnedMessages) {
    showModalBottomSheet(
      context: context,
      backgroundColor: Colors.transparent,
      isScrollControlled: true,
      builder: (context) => Container(
        height: MediaQuery.of(context).size.height * 0.6,
        decoration: BoxDecoration(
          color: AppColors.darkCard,
          borderRadius: const BorderRadius.vertical(top: Radius.circular(24)),
        ),
        child: Column(
          children: [
            Padding(
              padding: const EdgeInsets.all(16),
              child: Row(
                children: [
                  Icon(Icons.push_pin_rounded, color: AppColors.primary),
                  const SizedBox(width: 8),
                  Text(
                    'Pinned Messages (${pinnedMessages.length})',
                    style: const TextStyle(
                      color: Colors.white,
                      fontSize: 18,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ],
              ),
            ),
            Divider(color: Colors.white.withOpacity(0.1)),
            Expanded(
              child: ListView.builder(
                padding: const EdgeInsets.all(16),
                itemCount: pinnedMessages.length,
                itemBuilder: (context, index) {
                  final msg = pinnedMessages[index];
                  return Container(
                    margin: const EdgeInsets.only(bottom: 12),
                    padding: const EdgeInsets.all(12),
                    decoration: BoxDecoration(
                      color: Colors.white.withOpacity(0.05),
                      borderRadius: BorderRadius.circular(12),
                    ),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Row(
                          children: [
                            Text(
                              msg.senderName ?? 'Unknown',
                              style: TextStyle(
                                color: AppColors.primary,
                                fontSize: 13,
                                fontWeight: FontWeight.w600,
                              ),
                            ),
                            const Spacer(),
                            Text(
                              _formatPinnedDate(msg.createdAt),
                              style: TextStyle(
                                color: Colors.white.withOpacity(0.4),
                                fontSize: 11,
                              ),
                            ),
                          ],
                        ),
                        const SizedBox(height: 6),
                        Text(
                          msg.content,
                          style: TextStyle(
                            color: Colors.white.withOpacity(0.9),
                            fontSize: 14,
                          ),
                        ),
                      ],
                    ),
                  );
                },
              ),
            ),
          ],
        ),
      ),
    );
  }

  String _formatPinnedDate(DateTime date) {
    final now = DateTime.now();
    final diff = now.difference(date);
    if (diff.inDays == 0) {
      return '${date.hour.toString().padLeft(2, '0')}:${date.minute.toString().padLeft(2, '0')}';
    } else if (diff.inDays < 7) {
      return '${diff.inDays}d ago';
    } else {
      return '${date.day}/${date.month}';
    }
  }

  void _showGroupInfo() {
    // Navigate back to group detail screen (already in stack)
    Navigator.pop(context);
  }

  Widget _buildPremiumInputArea() {
    final hasPreviewBar = _replyingToMessage != null || _editingMessage != null;

    return ClipRRect(
      borderRadius: const BorderRadius.vertical(top: Radius.circular(32)),
      child: BackdropFilter(
        filter: ImageFilter.blur(sigmaX: 20, sigmaY: 20),
        child: Container(
          decoration: BoxDecoration(
            color: Colors.black.withOpacity(0.2),
            borderRadius: const BorderRadius.vertical(top: Radius.circular(32)),
          ),
          child: SafeArea(
            top: false,
            child: Padding(
              padding: const EdgeInsets.fromLTRB(4, 0.3, 4, 6),
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  // Reply or Edit preview bar
                  if (_replyingToMessage != null) _buildReplyPreview(),
                  if (_editingMessage != null) _buildEditPreview(),
                  // Input field
                  Container(
                    constraints: const BoxConstraints(maxHeight: 100),
                    decoration: BoxDecoration(
                      color: Colors.black.withOpacity(0.03),
                      borderRadius: BorderRadius.only(
                        topLeft: Radius.circular(hasPreviewBar ? 0 : 33),
                        topRight: Radius.circular(hasPreviewBar ? 0 : 33),
                        bottomLeft: const Radius.circular(32),
                        bottomRight: const Radius.circular(32),
                      ),
                      border: Border.all(
                        color: Colors.white.withOpacity(0.05),
                        width: 1,
                      ),
                    ),
                    child: Row(
                      crossAxisAlignment: CrossAxisAlignment.end,
                      children: [
                        Expanded(
                          child: TextField(
                            controller: _messageController,
                            focusNode: _inputFocusNode,
                            style: const TextStyle(
                              color: Colors.white,
                              fontSize: 15,
                            ),
                            maxLines: 4,
                            minLines: 1,
                            cursorColor: AppColors.primary,
                            textCapitalization: TextCapitalization.sentences,
                            decoration: InputDecoration(
                              hintText: 'Message...',
                              hintStyle: TextStyle(
                                color: Colors.white.withOpacity(0.3),
                                fontSize: 15,
                              ),
                              border: InputBorder.none,
                              focusedBorder: InputBorder.none,
                              enabledBorder: InputBorder.none,
                              filled: false,
                              isDense: true,
                              contentPadding: const EdgeInsets.symmetric(
                                horizontal: 16,
                                vertical: 12,
                              ),
                            ),
                            onChanged: (text) {
                              if (!_canSendTypingIndicator) return;
                              final chatId = _currentChatId;
                              final recipients = _recipientIds;
                              if (chatId != null && recipients.isNotEmpty) {
                                context.read<ChatBloc>().add(ChatTypingSent(
                                    chatId, text.isNotEmpty, recipients));
                              }
                            },
                          ),
                        ),
                        Padding(
                          padding: const EdgeInsets.only(right: 6, bottom: 6),
                          child: Row(
                            mainAxisSize: MainAxisSize.min,
                            children: [
                              _buildGlassIconButton(
                                icon: Icons.attach_file_rounded,
                                onTap: _showAttachmentOptions,
                                color: Colors.white.withOpacity(0.6),
                              ),
                              const SizedBox(width: 4),
                              AnimatedSwitcher(
                                duration: const Duration(milliseconds: 200),
                                transitionBuilder: (child, animation) =>
                                    ScaleTransition(
                                        scale: animation, child: child),
                                child: _showSendButton
                                    ? _buildGlassSendButton()
                                    : _buildGlassIconButton(
                                        key: const ValueKey('mic'),
                                        icon: Icons.mic_rounded,
                                        onTap: () {},
                                        color: Colors.white.withOpacity(0.6),
                                      ),
                              ),
                            ],
                          ),
                        ),
                      ],
                    ),
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }

  Widget _buildReplyPreview() {
    final message = _replyingToMessage!;
    final currentUserId = context.read<AuthBloc>().state.user?.id ?? '';
    final isMyMessage = message.senderId == currentUserId;
    // For group chats, use the sender name from the message; for direct chats, use widget.userName
    final senderName = isMyMessage
        ? 'You'
        : (widget.isGroupChat
            ? (message.senderName ?? 'Unknown')
            : widget.userName);

    return Container(
      padding: const EdgeInsets.fromLTRB(12, 10, 8, 10),
      decoration: BoxDecoration(
        color: Colors.black.withOpacity(0.1),
        borderRadius: const BorderRadius.only(
          topLeft: Radius.circular(33),
          topRight: Radius.circular(33),
        ),
        border: Border(
          bottom: BorderSide(
            color: Colors.white.withOpacity(0.05),
            width: 1,
          ),
        ),
      ),
      child: Row(
        children: [
          // Reply indicator line
          Container(
            width: 3,
            height: 36,
            decoration: BoxDecoration(
              color: AppColors.primary,
              borderRadius: BorderRadius.circular(2),
            ),
          ),
          const SizedBox(width: 10),
          // Reply content
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              mainAxisSize: MainAxisSize.min,
              children: [
                Text(
                  'Replying to $senderName',
                  style: const TextStyle(
                    color: AppColors.primary,
                    fontSize: 12,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                const SizedBox(height: 2),
                Text(
                  message.content,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: TextStyle(
                    color: Colors.white.withOpacity(0.6),
                    fontSize: 13,
                  ),
                ),
              ],
            ),
          ),
          // Close button
          GestureDetector(
            onTap: _cancelReply,
            child: Container(
              padding: const EdgeInsets.all(6),
              decoration: BoxDecoration(
                color: Colors.white.withOpacity(0.1),
                shape: BoxShape.circle,
              ),
              child: Icon(
                Icons.close_rounded,
                color: Colors.white.withOpacity(0.6),
                size: 16,
              ),
            ),
          ),
        ],
      ),
    ).animate().fadeIn(duration: 150.ms).slideY(begin: 0.1);
  }

  Widget _buildEditPreview() {
    final message = _editingMessage!;

    return Container(
      padding: const EdgeInsets.fromLTRB(12, 10, 8, 10),
      decoration: BoxDecoration(
        color: Colors.black.withOpacity(0.1),
        borderRadius: const BorderRadius.only(
          topLeft: Radius.circular(33),
          topRight: Radius.circular(33),
        ),
        border: Border(
          bottom: BorderSide(
            color: Colors.white.withOpacity(0.05),
            width: 1,
          ),
        ),
      ),
      child: Row(
        children: [
          // Edit indicator line
          Container(
            width: 3,
            height: 36,
            decoration: BoxDecoration(
              color: Colors.amber,
              borderRadius: BorderRadius.circular(2),
            ),
          ),
          const SizedBox(width: 10),
          // Edit icon and content
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              mainAxisSize: MainAxisSize.min,
              children: [
                const Row(
                  children: [
                    Icon(
                      Icons.edit_rounded,
                      color: Colors.amber,
                      size: 14,
                    ),
                    SizedBox(width: 4),
                    Text(
                      'Editing message',
                      style: TextStyle(
                        color: Colors.amber,
                        fontSize: 12,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: 2),
                Text(
                  message.content,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: TextStyle(
                    color: Colors.white.withOpacity(0.6),
                    fontSize: 13,
                  ),
                ),
              ],
            ),
          ),
          // Close button
          GestureDetector(
            onTap: () {
              _cancelEditing();
              _messageController.clear();
            },
            child: Container(
              padding: const EdgeInsets.all(6),
              decoration: BoxDecoration(
                color: Colors.white.withOpacity(0.1),
                shape: BoxShape.circle,
              ),
              child: Icon(
                Icons.close_rounded,
                color: Colors.white.withOpacity(0.6),
                size: 16,
              ),
            ),
          ),
        ],
      ),
    ).animate().fadeIn(duration: 150.ms).slideY(begin: 0.1);
  }

  Widget _buildGlassIconButton({
    required IconData icon,
    required VoidCallback onTap,
    required Color color,
    Key? key,
  }) {
    return GestureDetector(
      key: key,
      onTap: onTap,
      child: Padding(
        padding: const EdgeInsets.all(8),
        child: Icon(icon, color: color, size: 22),
      ),
    );
  }

  Widget _buildGlassSendButton() {
    return GestureDetector(
      key: const ValueKey('send'),
      onTap: _sendMessage,
      child: Container(
        padding: const EdgeInsets.all(8),
        decoration: BoxDecoration(
          gradient: const LinearGradient(
            begin: Alignment.topLeft,
            end: Alignment.bottomRight,
            colors: [
              AppColors.primary,
              AppColors.accent,
            ],
          ),
          shape: BoxShape.circle,
          boxShadow: [
            BoxShadow(
              color: AppColors.primary.withOpacity(0.5),
              blurRadius: 10,
              offset: const Offset(0, 2),
            ),
          ],
        ),
        child: const Icon(
          Icons.send_rounded,
          color: Colors.white,
          size: 18,
        ),
      ),
    );
  }

  void _showUserProfile() {
    // Get the other user's ID - prefer from widget, fallback to chat
    String? otherUserId = widget.userId;

    if ((otherUserId == null || otherUserId.isEmpty) && widget.oderId != null) {
      otherUserId = widget.oderId;
    }

    // Try to get from chat state if still not found
    if (otherUserId == null || otherUserId.isEmpty) {
      final chatState = context.read<ChatBloc>().state;
      final currentChat = chatState.currentChat;
      if (currentChat != null && currentChat.otherUserId != null) {
        otherUserId = currentChat.otherUserId;
      }
    }

    if (otherUserId == null || otherUserId.isEmpty) return;

    Navigator.push(
      context,
      MaterialPageRoute(
        builder: (_) => UserProfileScreen(
          userId: otherUserId!,
          initialDisplayName: widget.userName,
          initialAvatarUrl: widget.userAvatar,
        ),
      ),
    );
  }

  void _showAttachmentOptions() {
    showAttachmentOptionsSheet(context: context);
  }

  void _sendMessage() {
    if (_messageController.text.trim().isEmpty) return;
    final chatId = _currentChatId;
    if (chatId == null) return;

    final content = _messageController.text;

    // If editing, update the message instead
    if (_editingMessage != null) {
      context.read<ChatBloc>().add(ChatMessageEdited(
            chatId: chatId,
            messageId: _editingMessage!.id,
            newContent: content,
          ));
      _cancelEditing();
    } else {
      context.read<ChatBloc>().add(ChatMessageSent(
            chatId: chatId,
            content: content,
            replyToId: _replyingToMessage?.id,
          ));
      _cancelReply();
    }

    _messageController.clear();
  }

  void _replyToMessage(Message message) {
    _cancelEditing(); // Cancel editing if replying
    setState(() {
      _replyingToMessage = message;
    });
  }

  void _cancelReply() {
    setState(() {
      _replyingToMessage = null;
    });
  }

  void _startEditingMessage(Message message) {
    _cancelReply(); // Cancel reply if editing
    // Use a microtask to set text without triggering immediate keyboard focus
    Future.microtask(() {
      if (!mounted) return;
      _messageController.text = message.content;
      _messageController.selection = TextSelection.fromPosition(
        TextPosition(offset: message.content.length),
      );
    });
    setState(() {
      _editingMessage = message;
      _showSendButton = true;
    });
  }

  void _cancelEditing() {
    setState(() {
      _editingMessage = null;
    });
  }

  void _showDeleteConfirmation(Message message) {
    // Unfocus keyboard before showing delete confirmation
    _inputFocusNode.unfocus();

    // Use microtask to ensure keyboard is dismissed before showing sheet
    Future.microtask(() {
      if (!mounted) return;
      showDeleteConfirmationSheet(
        context: context,
        message: message,
        onDeleteForEveryone: () => _deleteMessage(message, forEveryone: true),
        onDeleteForMe: () => _deleteMessage(message, forEveryone: false),
      );
    });
  }

  void _deleteMessage(Message message, {required bool forEveryone}) {
    final chatId = _currentChatId;
    if (chatId == null) return;

    context.read<ChatBloc>().add(ChatMessageDeleted(
          chatId: chatId,
          messageId: message.id,
          forEveryone: forEveryone,
        ));

    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(
        content: Text(forEveryone ? 'Message deleted' : 'Message hidden'),
        backgroundColor: AppColors.darkCard,
        duration: const Duration(seconds: 2),
      ),
    );
  }

  void _togglePinMessage(Message message) {
    final chatId = _currentChatId;
    if (chatId == null) return;

    if (message.isPinned) {
      context.read<ChatBloc>().add(UnpinMessage(
            chatId: chatId,
            messageId: message.id,
          ));
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(
          content: Text('Message unpinned'),
          backgroundColor: AppColors.darkCard,
          duration: Duration(seconds: 2),
        ),
      );
    } else {
      context.read<ChatBloc>().add(PinMessage(
            chatId: chatId,
            messageId: message.id,
          ));
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(
          content: Text('Message pinned'),
          backgroundColor: AppColors.darkCard,
          duration: Duration(seconds: 2),
        ),
      );
    }
  }
}
