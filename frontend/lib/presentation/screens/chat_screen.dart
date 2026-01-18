import 'dart:ui';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_animate/flutter_animate.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:provider/provider.dart';
import '../../core/theme/app_theme.dart';
import '../../core/utils/language_utils.dart';
import '../../core/widgets/app_widgets.dart';
import '../../data/services/presence_service.dart';
import '../../domain/entities/message.dart';
import '../bloc/chat/bloc.dart';
import '../bloc/auth/auth_bloc.dart';
import 'profile/user_profile_screen.dart';

class ChatScreen extends StatefulWidget {
  final String? chatId;
  final String? userId; // User ID for direct chat (will create/get chat)
  final String? oderId; // ID of the other user for presence tracking
  final String userName;
  final String userAvatar;
  final bool isOnline;
  final String? userLanguage; // Native language of the other user

  const ChatScreen({
    super.key,
    this.chatId,
    this.userId,
    this.oderId,
    required this.userName,
    this.userAvatar = '',
    this.isOnline = false,
    this.userLanguage,
  }) : assert(chatId != null || userId != null,
            'Either chatId or userId must be provided');

  @override
  State<ChatScreen> createState() => _ChatScreenState();
}

class _ChatScreenState extends State<ChatScreen> {
  final TextEditingController _messageController = TextEditingController();
  final ScrollController _scrollController = ScrollController();
  bool _showSendButton = false;
  bool _isSendingTyping = false; // Track if we're sending typing status
  String? _activeChatId; // Track the actual chat ID once loaded
  Message? _replyingToMessage; // Message being replied to
  Message? _editingMessage; // Message being edited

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
    // Initialize chat - either by chatId or by userId (for direct chats)
    if (widget.chatId != null && widget.chatId!.isNotEmpty) {
      _activeChatId = widget.chatId;
      _chatBloc.add(ChatStarted(widget.chatId!));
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
    // Clear current chat state
    _chatBloc.add(const ChatClosed());
    _messageController.removeListener(_onTextChanged);
    _messageController.dispose();
    _scrollController.dispose();
    super.dispose();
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
                          return _buildLoadingMessages();
                        }
                        if (state.status == ChatStatus.failure) {
                          return _buildErrorState();
                        }

                        final messages = state.messages;
                        final chatId = state.currentChat?.id ?? '';
                        final isOtherTyping = state.isUserTypingInChat(chatId);

                        if (messages.isEmpty) {
                          return _buildEmptyState();
                        }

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
                              return _buildTypingIndicator(
                                  state.getTypingUserName(chatId) ??
                                      widget.userName);
                            }

                            final messageIndex =
                                isOtherTyping ? index - 1 : index;
                            final message = messages[messageIndex];
                            final currentUserId =
                                context.read<AuthBloc>().state.user?.id ?? '';
                            final isMe = message.senderId == currentUserId;

                            bool showDateSeparator = false;
                            if (messageIndex < messages.length - 1) {
                              final nextMessage = messages[messageIndex + 1];
                              showDateSeparator = !_isSameDay(
                                  message.createdAt, nextMessage.createdAt);
                            } else {
                              showDateSeparator = true;
                            }

                            return Column(
                              children: [
                                if (showDateSeparator)
                                  _buildDateSeparator(message.createdAt),
                                _buildMessageBubble(message, isMe),
                              ],
                            );
                          },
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

                  // LAYER 3: Input Area (Floating Glass at Bottom)
                  Positioned(
                    bottom: 0,
                    left: 0,
                    right: 0,
                    child: _buildPremiumInputArea(),
                  ),
                ],
              ),
            ),
          ), // Scaffold
        ), // GestureDetector
      ),
    );
  }

  bool _isSameDay(DateTime a, DateTime b) {
    return a.year == b.year && a.month == b.month && a.day == b.day;
  }

  Widget _buildDateSeparator(DateTime date) {
    String dateText;
    final now = DateTime.now();
    final today = DateTime(now.year, now.month, now.day);
    final yesterday = today.subtract(const Duration(days: 1));
    final messageDate = DateTime(date.year, date.month, date.day);

    if (messageDate == today) {
      dateText = 'Today';
    } else if (messageDate == yesterday) {
      dateText = 'Yesterday';
    } else {
      dateText = '${date.day}/${date.month}/${date.year}';
    }

    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 16),
      child: Row(
        children: [
          Expanded(
            child: Divider(
              color: Colors.white.withOpacity(0.1),
            ),
          ),
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 16),
            child: Text(
              dateText,
              style: TextStyle(
                color: Colors.white.withOpacity(0.4),
                fontSize: 12,
                fontWeight: FontWeight.w500,
              ),
            ),
          ),
          Expanded(
            child: Divider(
              color: Colors.white.withOpacity(0.1),
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildMessageBubble(Message message, bool isMe) {
    final time =
        "${message.createdAt.hour.toString().padLeft(2, '0')}:${message.createdAt.minute.toString().padLeft(2, '0')}";
    final hasReactions = message.reactions.isNotEmpty;
    final hasReplyTo = message.replyTo != null;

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
                // Avatar for other user
                Container(
                  margin: const EdgeInsets.only(right: 8, bottom: 20),
                  child: UserAvatar(
                    size: 28,
                    name: widget.userName,
                    imageUrl:
                        widget.userAvatar.isNotEmpty ? widget.userAvatar : null,
                  ),
                ),
              ],
              Flexible(
                child: Column(
                  crossAxisAlignment:
                      isMe ? CrossAxisAlignment.end : CrossAxisAlignment.start,
                  children: [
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
                                _buildReplyReference(message.replyTo!, isMe),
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
                              child: _buildReactionsBadge(message.reactions),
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

  Widget _buildReplyReference(MessagePreview replyTo, bool isMe) {
    final currentUserId = context.read<AuthBloc>().state.user?.id ?? '';
    final isReplyToMe = replyTo.senderId == currentUserId;
    final senderName = isReplyToMe ? 'You' : widget.userName;

    return GestureDetector(
      onTap: () {
        // TODO: Scroll to original message
      },
      child: Container(
        margin: const EdgeInsets.fromLTRB(6, 6, 6, 0),
        padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 6),
        decoration: BoxDecoration(
          color: isMe
              ? Colors.white.withOpacity(0.15)
              : Colors.white.withOpacity(0.05),
          borderRadius: BorderRadius.circular(6),
        ),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Container(
              width: 2,
              height: 28,
              decoration: BoxDecoration(
                color: isMe ? Colors.white.withOpacity(0.6) : AppColors.primary,
                borderRadius: BorderRadius.circular(1),
              ),
            ),
            const SizedBox(width: 8),
            Flexible(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                mainAxisSize: MainAxisSize.min,
                children: [
                  Text(
                    senderName,
                    style: TextStyle(
                      color: isMe
                          ? Colors.white.withOpacity(0.9)
                          : AppColors.primary,
                      fontSize: 11,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                  const SizedBox(height: 1),
                  Text(
                    replyTo.content,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: TextStyle(
                      color: Colors.white.withOpacity(isMe ? 0.7 : 0.5),
                      fontSize: 12,
                    ),
                  ),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }

  void _showMessageOptions(Message message, bool isMe) {
    final currentUserId = context.read<AuthBloc>().state.user?.id ?? '';

    showModalBottomSheet(
      context: context,
      backgroundColor: Colors.transparent,
      isScrollControlled: true,
      builder: (context) => Container(
        margin: const EdgeInsets.all(16),
        child: ClipRRect(
          borderRadius: BorderRadius.circular(20),
          child: BackdropFilter(
            filter: ImageFilter.blur(sigmaX: 25, sigmaY: 25),
            child: Container(
              padding: const EdgeInsets.fromLTRB(16, 12, 16, 16),
              decoration: BoxDecoration(
                gradient: LinearGradient(
                  begin: Alignment.topLeft,
                  end: Alignment.bottomRight,
                  colors: [
                    AppColors.darkCard.withOpacity(0.95),
                    AppColors.darkBackground.withOpacity(0.98),
                  ],
                ),
                borderRadius: BorderRadius.circular(20),
                border: Border.all(color: Colors.white.withOpacity(0.1)),
                boxShadow: [
                  BoxShadow(
                    color: AppColors.primary.withOpacity(0.1),
                    blurRadius: 20,
                    spreadRadius: -5,
                  ),
                ],
              ),
              child: SafeArea(
                top: false,
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    // Handle
                    Container(
                      width: 36,
                      height: 4,
                      decoration: BoxDecoration(
                        color: Colors.white.withOpacity(0.2),
                        borderRadius: BorderRadius.circular(2),
                      ),
                    ),
                    const SizedBox(height: 16),

                    // Action icons row
                    Row(
                      mainAxisAlignment: MainAxisAlignment.center,
                      children: [
                        _buildActionIcon(
                          icon: Icons.reply_rounded,
                          label: 'Reply',
                          onTap: () {
                            FocusScope.of(context).unfocus();
                            Navigator.pop(context);
                            _replyToMessage(message);
                          },
                        ),
                        _buildActionIcon(
                          icon: Icons.copy_rounded,
                          label: 'Copy',
                          onTap: () {
                            FocusScope.of(context).unfocus();
                            Navigator.pop(context);
                            Clipboard.setData(
                                ClipboardData(text: message.content));
                            ScaffoldMessenger.of(context).showSnackBar(
                              const SnackBar(
                                content: Text('Message copied'),
                                backgroundColor: AppColors.darkCard,
                                duration: Duration(seconds: 1),
                              ),
                            );
                          },
                        ),
                        if (isMe && message.canEdit)
                          _buildActionIcon(
                            icon: Icons.edit_rounded,
                            label: 'Edit',
                            onTap: () {
                              FocusScope.of(context).unfocus();
                              Navigator.pop(context);
                              _startEditingMessage(message);
                            },
                          ),
                        if (isMe)
                          _buildActionIcon(
                            icon: Icons.delete_rounded,
                            label: message.canDeleteForEveryone
                                ? 'Delete'
                                : 'Delete',
                            isDestructive: true,
                            onTap: () {
                              FocusScope.of(context).unfocus();
                              Navigator.pop(context);
                              if (message.canDeleteForEveryone) {
                                _showDeleteConfirmation(message);
                              } else {
                                _deleteMessage(message, forEveryone: false);
                              }
                            },
                          ),
                      ],
                    ),

                    const SizedBox(height: 12),
                    Divider(color: Colors.white.withOpacity(0.08), height: 1),
                    const SizedBox(height: 12),

                    // Quick reactions row
                    Row(
                      mainAxisAlignment: MainAxisAlignment.spaceEvenly,
                      children:
                          ['❤️', '😂', '😮', '😢', '😡', '👍'].map((emoji) {
                        final hasReacted = message.reactions.any(
                          (r) => r.userId == currentUserId && r.emoji == emoji,
                        );
                        return GestureDetector(
                          onTap: () {
                            FocusScope.of(context).unfocus();
                            Navigator.pop(context);
                            _toggleReaction(message, emoji);
                          },
                          child: Padding(
                            padding: const EdgeInsets.symmetric(horizontal: 4),
                            child: Text(
                              emoji,
                              style: TextStyle(
                                fontSize: 26,
                                shadows: hasReacted
                                    ? [
                                        Shadow(
                                          color: AppColors.primary,
                                          blurRadius: 12,
                                        ),
                                      ]
                                    : null,
                              ),
                            ),
                          ),
                        );
                      }).toList(),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }

  Widget _buildActionIcon({
    required IconData icon,
    required String label,
    required VoidCallback onTap,
    bool isDestructive = false,
  }) {
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 12),
      child: GestureDetector(
        onTap: onTap,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Container(
              padding: const EdgeInsets.all(12),
              decoration: BoxDecoration(
                color: isDestructive
                    ? AppColors.error.withOpacity(0.15)
                    : Colors.white.withOpacity(0.08),
                borderRadius: BorderRadius.circular(14),
              ),
              child: Icon(
                icon,
                color: isDestructive ? AppColors.error : Colors.white70,
                size: 22,
              ),
            ),
            const SizedBox(height: 6),
            Text(
              label,
              style: TextStyle(
                color: isDestructive ? AppColors.error : Colors.white60,
                fontSize: 11,
                fontWeight: FontWeight.w500,
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildReactionsBadge(List<Reaction> reactions) {
    // Group reactions by emoji
    final reactionCounts = <String, int>{};
    for (final reaction in reactions) {
      reactionCounts[reaction.emoji] =
          (reactionCounts[reaction.emoji] ?? 0) + 1;
    }

    return Row(
      mainAxisSize: MainAxisSize.min,
      children: reactionCounts.entries.take(4).map((entry) {
        return Text(
          entry.value > 1 ? '${entry.key}${entry.value}' : entry.key,
          style: const TextStyle(fontSize: 13),
        );
      }).toList(),
    );
  }

  void _showReactionDetails(Message message) {
    // Group reactions by emoji with user info
    final reactionGroups = <String, List<Reaction>>{};
    for (final reaction in message.reactions) {
      reactionGroups.putIfAbsent(reaction.emoji, () => []).add(reaction);
    }

    showModalBottomSheet(
      context: context,
      backgroundColor: Colors.transparent,
      builder: (context) => Container(
        padding: const EdgeInsets.all(20),
        decoration: const BoxDecoration(
          color: AppColors.darkSurface,
          borderRadius: BorderRadius.vertical(top: Radius.circular(24)),
        ),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            // Handle
            Center(
              child: Container(
                width: 40,
                height: 4,
                decoration: BoxDecoration(
                  color: Colors.white.withOpacity(0.3),
                  borderRadius: BorderRadius.circular(2),
                ),
              ),
            ),
            const SizedBox(height: 20),
            const Text(
              'Reactions',
              style: TextStyle(
                color: Colors.white,
                fontSize: 18,
                fontWeight: FontWeight.w600,
              ),
            ),
            const SizedBox(height: 16),
            ...reactionGroups.entries.map((entry) {
              return Padding(
                padding: const EdgeInsets.only(bottom: 12),
                child: Row(
                  children: [
                    Container(
                      padding: const EdgeInsets.all(8),
                      decoration: BoxDecoration(
                        color: Colors.white.withOpacity(0.08),
                        borderRadius: BorderRadius.circular(12),
                      ),
                      child:
                          Text(entry.key, style: const TextStyle(fontSize: 24)),
                    ),
                    const SizedBox(width: 12),
                    Text(
                      '${entry.value.length} ${entry.value.length == 1 ? 'reaction' : 'reactions'}',
                      style: TextStyle(
                        color: Colors.white.withOpacity(0.7),
                        fontSize: 15,
                      ),
                    ),
                  ],
                ),
              );
            }),
            const SizedBox(height: 8),
            const SafeArea(child: SizedBox()),
          ],
        ),
      ),
    );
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
    return ClipRect(
      child: BackdropFilter(
        filter: ImageFilter.blur(sigmaX: 10, sigmaY: 10),
        child: Container(
          color: Colors.black.withOpacity(0.2),
          child: SafeArea(
            bottom: false,
            child: Consumer<PresenceService>(
              builder: (context, presenceService, child) {
                final isOnline = widget.oderId != null
                    ? presenceService.isUserOnline(widget.oderId!)
                    : widget.isOnline;
                final lastSeenText = widget.oderId != null
                    ? presenceService.getLastSeenText(widget.oderId!)
                    : (widget.isOnline ? 'Online' : 'Offline');

                return Container(
                  padding:
                      const EdgeInsets.symmetric(horizontal: 8, vertical: 12),
                  child: Row(
                    children: [
                      Container(
                        decoration: BoxDecoration(
                          color: Colors.white.withOpacity(0.08),
                          borderRadius: BorderRadius.circular(12),
                        ),
                        child: IconButton(
                          onPressed: () => Navigator.pop(context),
                          icon: const Icon(
                            Icons.arrow_back_rounded,
                            color: Colors.white,
                            size: 22,
                          ),
                        ),
                      ),
                      const SizedBox(width: 12),
                      Expanded(
                        child: GestureDetector(
                          onTap: () => _showUserProfile(),
                          child: Row(
                            children: [
                              Stack(
                                children: [
                                  Container(
                                    padding: const EdgeInsets.all(2),
                                    decoration: BoxDecoration(
                                      shape: BoxShape.circle,
                                      border: Border.all(
                                        color: isOnline
                                            ? AppColors.success
                                            : Colors.white.withOpacity(0.2),
                                        width: 2,
                                      ),
                                    ),
                                    child: UserAvatar(
                                      size: 42,
                                      name: widget.userName,
                                      imageUrl: widget.userAvatar.isNotEmpty
                                          ? widget.userAvatar
                                          : null,
                                    ),
                                  ),
                                  if (isOnline)
                                    Positioned(
                                      bottom: 0,
                                      right: 0,
                                      child: Container(
                                        width: 14,
                                        height: 14,
                                        decoration: BoxDecoration(
                                          color: AppColors.success,
                                          shape: BoxShape.circle,
                                          border: Border.all(
                                            color: AppColors.darkBackground,
                                            width: 2,
                                          ),
                                        ),
                                      ),
                                    ),
                                ],
                              ),
                              const SizedBox(width: 12),
                              Expanded(
                                child: Column(
                                  crossAxisAlignment: CrossAxisAlignment.start,
                                  children: [
                                    Text(
                                      widget.userName,
                                      style: const TextStyle(
                                        color: Colors.white,
                                        fontSize: 16,
                                        fontWeight: FontWeight.w600,
                                      ),
                                      overflow: TextOverflow.ellipsis,
                                    ),
                                    const SizedBox(height: 4),
                                    Row(
                                      children: [
                                        if (widget.userLanguage != null) ...[
                                          Container(
                                            padding: const EdgeInsets.symmetric(
                                                horizontal: 6, vertical: 2),
                                            decoration: BoxDecoration(
                                              color: AppColors.primary
                                                  .withOpacity(0.2),
                                              borderRadius:
                                                  BorderRadius.circular(4),
                                            ),
                                            child: Text(
                                              "${LanguageUtils.getFlag(widget.userLanguage!)} Native",
                                              style: TextStyle(
                                                color: Colors.white
                                                    .withOpacity(0.8),
                                                fontSize: 10,
                                                fontWeight: FontWeight.w500,
                                              ),
                                            ),
                                          ),
                                          const SizedBox(width: 8),
                                        ],
                                        Text(
                                          lastSeenText.isEmpty
                                              ? (isOnline
                                                  ? 'Online'
                                                  : 'Offline')
                                              : lastSeenText,
                                          style: TextStyle(
                                            color: isOnline
                                                ? AppColors.success
                                                : Colors.white.withOpacity(0.5),
                                            fontSize: 11,
                                          ),
                                        ),
                                      ],
                                    ),
                                  ],
                                ),
                              ),
                            ],
                          ),
                        ),
                      ),
                      Container(
                        decoration: BoxDecoration(
                          color: Colors.white.withOpacity(0.08),
                          borderRadius: BorderRadius.circular(12),
                        ),
                        child: IconButton(
                          onPressed: () {},
                          icon: const Icon(Icons.videocam_rounded,
                              color: Colors.white70, size: 22),
                        ),
                      ),
                      const SizedBox(width: 8),
                      Container(
                        decoration: BoxDecoration(
                          color: Colors.white.withOpacity(0.08),
                          borderRadius: BorderRadius.circular(12),
                        ),
                        child: PopupMenuButton<String>(
                          icon: const Icon(Icons.more_vert_rounded,
                              color: Colors.white70, size: 22),
                          color: AppColors.darkCard,
                          shape: RoundedRectangleBorder(
                              borderRadius: BorderRadius.circular(12)),
                          itemBuilder: (context) => [
                            _buildMenuItem(
                                Icons.search_rounded, 'Search in chat'),
                            _buildMenuItem(
                                Icons.notifications_off_rounded, 'Mute'),
                            _buildMenuItem(
                                Icons.wallpaper_rounded, 'Wallpaper'),
                            _buildMenuItem(Icons.report_rounded, 'Report',
                                isDestructive: true),
                          ],
                        ),
                      ),
                    ],
                  ),
                );
              },
            ),
          ),
        ),
      ),
    );
  }

  PopupMenuItem<String> _buildMenuItem(IconData icon, String text,
      {bool isDestructive = false}) {
    return PopupMenuItem(
      value: text.toLowerCase(),
      child: Row(
        children: [
          Icon(
            icon,
            size: 20,
            color: isDestructive ? AppColors.error : Colors.white70,
          ),
          const SizedBox(width: 12),
          Text(
            text,
            style: TextStyle(
              color: isDestructive ? AppColors.error : Colors.white,
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildTypingIndicator(String typingUserName) {
    return Align(
      alignment: Alignment.centerLeft,
      child: Container(
        margin: const EdgeInsets.only(left: 36, right: 60, bottom: 8),
        padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
        decoration: BoxDecoration(
          color: Colors.white.withOpacity(0.08),
          borderRadius: BorderRadius.circular(20),
        ),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(
              '$typingUserName is typing',
              style: TextStyle(
                color: Colors.white.withOpacity(0.5),
                fontSize: 13,
              ),
            ),
            const SizedBox(width: 8),
            _buildDot(0),
            const SizedBox(width: 3),
            _buildDot(1),
            const SizedBox(width: 3),
            _buildDot(2),
          ],
        ),
      ),
    ).animate().fadeIn();
  }

  Widget _buildDot(int index) {
    return Container(
      width: 6,
      height: 6,
      decoration: BoxDecoration(
        color: AppColors.primary.withOpacity(0.6),
        shape: BoxShape.circle,
      ),
    )
        .animate(
          onPlay: (controller) => controller.repeat(),
        )
        .scaleXY(
            begin: 0.5, end: 1.0, duration: 600.ms, delay: (index * 150).ms)
        .then()
        .scaleXY(begin: 1.0, end: 0.5, duration: 600.ms);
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
    final senderName = isMyMessage ? 'You' : widget.userName;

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

  Widget _buildLoadingMessages() {
    return ListView.builder(
      padding: const EdgeInsets.all(20),
      itemCount: 6,
      itemBuilder: (context, index) {
        final isMe = index % 2 == 0;
        return Align(
          alignment: isMe ? Alignment.centerRight : Alignment.centerLeft,
          child: Container(
            margin: const EdgeInsets.only(bottom: 12),
            padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
            width: isMe ? 200 : 160,
            height: 50,
            decoration: BoxDecoration(
              color: Colors.white.withOpacity(0.05),
              borderRadius: BorderRadius.circular(20),
            ),
          ),
        ).animate(onPlay: (c) => c.repeat()).shimmer(
              duration: 1500.ms,
              color: Colors.white.withOpacity(0.05),
            );
      },
    );
  }

  Widget _buildErrorState() {
    return Center(
      child: Column(
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          Container(
            padding: const EdgeInsets.all(20),
            decoration: BoxDecoration(
              color: AppColors.error.withOpacity(0.1),
              shape: BoxShape.circle,
            ),
            child: Icon(
              Icons.error_outline_rounded,
              size: 48,
              color: AppColors.error.withOpacity(0.7),
            ),
          ),
          const SizedBox(height: 16),
          const Text(
            'Failed to load messages',
            style: TextStyle(
              color: Colors.white,
              fontSize: 16,
              fontWeight: FontWeight.w600,
            ),
          ),
          const SizedBox(height: 8),
          Text(
            'Please check your connection',
            style: TextStyle(
              color: Colors.white.withOpacity(0.5),
              fontSize: 14,
            ),
          ),
          const SizedBox(height: 20),
          GestureDetector(
            onTap: () {
              if (widget.chatId != null) {
                context.read<ChatBloc>().add(ChatStarted(widget.chatId!));
              } else if (widget.userId != null) {
                context.read<ChatBloc>().add(OpenDirectChat(widget.userId!));
              }
            },
            child: Container(
              padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 10),
              decoration: BoxDecoration(
                color: Colors.white.withOpacity(0.1),
                borderRadius: BorderRadius.circular(12),
              ),
              child: const Text(
                'Retry',
                style: TextStyle(
                  color: Colors.white70,
                  fontWeight: FontWeight.w600,
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildEmptyState() {
    return Center(
      child: Column(
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          Container(
            padding: const EdgeInsets.all(24),
            decoration: BoxDecoration(
              gradient: LinearGradient(
                colors: [
                  AppColors.primary.withOpacity(0.2),
                  AppColors.secondary.withOpacity(0.2),
                ],
              ),
              shape: BoxShape.circle,
            ),
            child: const Icon(
              Icons.waving_hand_rounded,
              size: 48,
              color: Colors.white,
            ),
          ),
          const SizedBox(height: 24),
          Text(
            'Say hi to ${widget.userName}!',
            style: const TextStyle(
              color: Colors.white,
              fontSize: 18,
              fontWeight: FontWeight.w600,
            ),
          ),
          const SizedBox(height: 8),
          Text(
            'Start practicing your language skills together',
            style: TextStyle(
              color: Colors.white.withOpacity(0.5),
              fontSize: 14,
            ),
          ),
        ],
      ),
    ).animate().fadeIn(duration: 500.ms).scale(begin: const Offset(0.9, 0.9));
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
    showModalBottomSheet(
      context: context,
      backgroundColor: Colors.transparent,
      builder: (context) => Container(
        padding: const EdgeInsets.all(24),
        decoration: const BoxDecoration(
          color: AppColors.darkCard,
          borderRadius: BorderRadius.vertical(top: Radius.circular(24)),
        ),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Container(
              width: 40,
              height: 4,
              decoration: BoxDecoration(
                color: Colors.white.withOpacity(0.2),
                borderRadius: BorderRadius.circular(2),
              ),
            ),
            const SizedBox(height: 24),
            Row(
              mainAxisAlignment: MainAxisAlignment.spaceEvenly,
              children: [
                _buildAttachmentOption(
                  Icons.image_rounded,
                  'Photo',
                  const Color(0xFF6366F1),
                ),
                _buildAttachmentOption(
                  Icons.camera_alt_rounded,
                  'Camera',
                  const Color(0xFFEC4899),
                ),
                _buildAttachmentOption(
                  Icons.insert_drive_file_rounded,
                  'Document',
                  const Color(0xFF10B981),
                ),
                _buildAttachmentOption(
                  Icons.location_on_rounded,
                  'Location',
                  const Color(0xFFF59E0B),
                ),
              ],
            ),
            const SizedBox(height: 16),
          ],
        ),
      ),
    );
  }

  Widget _buildAttachmentOption(IconData icon, String label, Color color) {
    return GestureDetector(
      onTap: () {
        Navigator.pop(context);
        // TODO: Handle attachment type
      },
      child: Column(
        children: [
          Container(
            padding: const EdgeInsets.all(16),
            decoration: BoxDecoration(
              color: color.withOpacity(0.15),
              shape: BoxShape.circle,
            ),
            child: Icon(icon, color: color, size: 28),
          ),
          const SizedBox(height: 8),
          Text(
            label,
            style: TextStyle(
              color: Colors.white.withOpacity(0.7),
              fontSize: 12,
            ),
          ),
        ],
      ),
    );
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
    setState(() {
      _editingMessage = message;
      _messageController.text = message.content;
      _showSendButton = true;
    });
  }

  void _cancelEditing() {
    setState(() {
      _editingMessage = null;
    });
  }

  void _showDeleteConfirmation(Message message) {
    showModalBottomSheet(
      context: context,
      backgroundColor: Colors.transparent,
      isScrollControlled: true,
      builder: (context) => Container(
        margin: const EdgeInsets.all(16),
        child: ClipRRect(
          borderRadius: BorderRadius.circular(20),
          child: BackdropFilter(
            filter: ImageFilter.blur(sigmaX: 25, sigmaY: 25),
            child: Container(
              padding: const EdgeInsets.fromLTRB(20, 12, 20, 20),
              decoration: BoxDecoration(
                gradient: LinearGradient(
                  begin: Alignment.topLeft,
                  end: Alignment.bottomRight,
                  colors: [
                    AppColors.darkCard.withOpacity(0.95),
                    AppColors.darkBackground.withOpacity(0.98),
                  ],
                ),
                borderRadius: BorderRadius.circular(20),
                border: Border.all(color: Colors.white.withOpacity(0.1)),
                boxShadow: [
                  BoxShadow(
                    color: AppColors.error.withOpacity(0.1),
                    blurRadius: 20,
                    spreadRadius: -5,
                  ),
                ],
              ),
              child: SafeArea(
                top: false,
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    // Handle
                    Container(
                      width: 36,
                      height: 4,
                      decoration: BoxDecoration(
                        color: Colors.white.withOpacity(0.2),
                        borderRadius: BorderRadius.circular(2),
                      ),
                    ),
                    const SizedBox(height: 16),

                    // Title row with icon
                    Row(
                      mainAxisAlignment: MainAxisAlignment.center,
                      children: [
                        Container(
                          padding: const EdgeInsets.all(6),
                          decoration: BoxDecoration(
                            color: AppColors.error.withOpacity(0.15),
                            borderRadius: BorderRadius.circular(8),
                          ),
                          child: const Icon(
                            Icons.delete_rounded,
                            color: AppColors.error,
                            size: 18,
                          ),
                        ),
                        const SizedBox(width: 10),
                        const Text(
                          'Delete Message',
                          style: TextStyle(
                            color: Colors.white,
                            fontSize: 17,
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                      ],
                    ),
                    const SizedBox(height: 6),
                    Text(
                      'How do you want to delete this message?',
                      style: TextStyle(
                        color: Colors.white.withOpacity(0.5),
                        fontSize: 14,
                      ),
                    ),
                    const SizedBox(height: 24),

                    // Delete for everyone
                    SizedBox(
                      width: double.infinity,
                      child: ElevatedButton(
                        onPressed: () {
                          FocusScope.of(context).unfocus();
                          Navigator.pop(context);
                          _deleteMessage(message, forEveryone: true);
                        },
                        style: ElevatedButton.styleFrom(
                          backgroundColor: AppColors.error,
                          foregroundColor: Colors.white,
                          padding: const EdgeInsets.symmetric(vertical: 14),
                          shape: RoundedRectangleBorder(
                            borderRadius: BorderRadius.circular(12),
                          ),
                        ),
                        child: const Text('Delete for everyone'),
                      ),
                    ),
                    const SizedBox(height: 10),

                    // Delete for me only
                    SizedBox(
                      width: double.infinity,
                      child: OutlinedButton(
                        onPressed: () {
                          FocusScope.of(context).unfocus();
                          Navigator.pop(context);
                          _deleteMessage(message, forEveryone: false);
                        },
                        style: OutlinedButton.styleFrom(
                          foregroundColor: Colors.white70,
                          side:
                              BorderSide(color: Colors.white.withOpacity(0.15)),
                          padding: const EdgeInsets.symmetric(vertical: 14),
                          shape: RoundedRectangleBorder(
                            borderRadius: BorderRadius.circular(12),
                          ),
                        ),
                        child: const Text('Delete for me'),
                      ),
                    ),
                    const SizedBox(height: 10),

                    // Cancel
                    SizedBox(
                      width: double.infinity,
                      child: TextButton(
                        onPressed: () {
                          FocusScope.of(context).unfocus();
                          Navigator.pop(context);
                        },
                        child: Text(
                          'Cancel',
                          style:
                              TextStyle(color: Colors.white.withOpacity(0.4)),
                        ),
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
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
}
