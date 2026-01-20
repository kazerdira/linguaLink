import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_animate/flutter_animate.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:provider/provider.dart';
import '../../../../core/theme/app_theme.dart';
import '../../../../core/widgets/app_widgets.dart';
import '../../../../data/services/presence_service.dart';
import '../../../../domain/entities/chat.dart';
import '../../../bloc/chat/bloc.dart';
import '../../chat/chat_screen.dart';
import 'chat_list_poll_card.dart';

/// Chat list item with Premium Nebula Glass sliding actions
class ChatListItem extends StatefulWidget {
  final Chat chat;

  const ChatListItem({super.key, required this.chat});

  @override
  State<ChatListItem> createState() => _ChatListItemState();
}

class _ChatListItemState extends State<ChatListItem>
    with SingleTickerProviderStateMixin {
  late AnimationController _controller;
  double _dragExtent = 0.0;
  static const double _actionThreshold = 60.0;
  static const double _maxDragExtent = 140.0;

  @override
  void initState() {
    super.initState();
    _controller = AnimationController(
      vsync: this,
      duration: const Duration(milliseconds: 300),
    );
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  void _handleDragUpdate(DragUpdateDetails details) {
    setState(() {
      _dragExtent += details.primaryDelta!;
      // Clamp the drag value
      if (_dragExtent > _maxDragExtent) _dragExtent = _maxDragExtent;
      if (_dragExtent < -_maxDragExtent) _dragExtent = -_maxDragExtent;
    });
  }

  void _handleDragEnd(DragEndDetails details) {
    if (_dragExtent > _actionThreshold) {
      // Snap to show left action (Pin)
      _animateTo(_maxDragExtent / 1.5);
    } else if (_dragExtent < -_actionThreshold) {
      // Snap to show right actions (Mute/Delete)
      _animateTo(-_maxDragExtent);
    } else {
      // Snap closed
      _animateTo(0.0);
    }
  }

  void _animateTo(double target) {
    final startValue = _dragExtent;
    final animation = Tween<double>(begin: startValue, end: target).animate(
      CurvedAnimation(parent: _controller, curve: Curves.easeOutBack),
    );

    animation.addListener(() {
      setState(() {
        _dragExtent = animation.value;
      });
    });

    _controller.forward(from: 0.0);
  }

  void _closeMenu() {
    _animateTo(0.0);
  }

  void _onPinPressed(BuildContext context) {
    HapticFeedback.mediumImpact();
    if (widget.chat.isPinned) {
      context.read<ChatBloc>().add(ChatUnpinned(widget.chat.id));
    } else {
      context.read<ChatBloc>().add(ChatPinned(widget.chat.id));
    }
    _closeMenu();
  }

  void _onMutePressed(BuildContext context) {
    HapticFeedback.lightImpact();
    if (widget.chat.isMuted) {
      context.read<ChatBloc>().add(ChatUnmuted(widget.chat.id));
    } else {
      context.read<ChatBloc>().add(ChatMuted(chatId: widget.chat.id));
    }
    _closeMenu();
  }

  void _onDeletePressed(BuildContext context) {
    HapticFeedback.heavyImpact();
    showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        backgroundColor: AppColors.darkCard,
        title:
            const Text('Delete Chat?', style: TextStyle(color: Colors.white)),
        content: const Text(
          'This action cannot be undone.',
          style: TextStyle(color: Colors.white70),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: const Text('Cancel'),
          ),
          TextButton(
            onPressed: () {
              context.read<ChatBloc>().add(ChatDeleted(widget.chat.id));
              Navigator.pop(ctx);
            },
            child:
                const Text('Delete', style: TextStyle(color: AppColors.error)),
          ),
        ],
      ),
    );
    _closeMenu();
  }

  @override
  Widget build(BuildContext context) {
    final hasUnread = widget.chat.unreadCount > 0;

    return SizedBox(
      height: 76,
      child: Stack(
        children: [
          // ========================
          // BACKGROUND ACTIONS LAYER
          // ========================
          Positioned.fill(
            child: Container(
              margin: const EdgeInsets.only(bottom: 4),
              decoration: BoxDecoration(
                borderRadius: BorderRadius.circular(16),
                color: Colors.black.withOpacity(0.2),
              ),
              child: Stack(
                children: [
                  // LEFT SIDE (PIN)
                  if (_dragExtent > 0)
                    Positioned(
                      left: 16,
                      top: 0,
                      bottom: 0,
                      child: Center(
                        child: _buildGlassActionButton(
                          icon: widget.chat.isPinned
                              ? Icons.push_pin_outlined
                              : Icons.push_pin,
                          color: AppColors.warning,
                          label: widget.chat.isPinned ? 'Unpin' : 'Pin',
                          onTap: () => _onPinPressed(context),
                        ),
                      ),
                    ),

                  // RIGHT SIDE (MUTE / DELETE)
                  if (_dragExtent < 0)
                    Positioned(
                      right: 16,
                      top: 0,
                      bottom: 0,
                      child: Row(
                        children: [
                          _buildGlassActionButton(
                            icon: widget.chat.isMuted
                                ? Icons.notifications_active_outlined
                                : Icons.notifications_off_outlined,
                            color: AppColors.secondary,
                            label: widget.chat.isMuted ? 'Unmute' : 'Mute',
                            onTap: () => _onMutePressed(context),
                          ),
                          const SizedBox(width: 12),
                          _buildGlassActionButton(
                            icon: Icons.delete_outline_rounded,
                            color: AppColors.error,
                            label: 'Delete',
                            isDestructive: true,
                            onTap: () => _onDeletePressed(context),
                          ),
                        ],
                      ),
                    ),
                ],
              ),
            ),
          ),

          // ========================
          // FOREGROUND CHAT ITEM
          // ========================
          GestureDetector(
            onHorizontalDragUpdate: _handleDragUpdate,
            onHorizontalDragEnd: _handleDragEnd,
            onTap: () {
              if (_dragExtent.abs() > 5.0) {
                _closeMenu();
              } else {
                _navigateToChat(context);
              }
            },
            child: Transform.translate(
              offset: Offset(_dragExtent, 0),
              child: _buildChatContent(context, hasUnread),
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildGlassActionButton({
    required IconData icon,
    required Color color,
    required String label,
    required VoidCallback onTap,
    bool isDestructive = false,
  }) {
    return GestureDetector(
      onTap: onTap,
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          Container(
            width: 40,
            height: 40,
            decoration: BoxDecoration(
              shape: BoxShape.circle,
              gradient: LinearGradient(
                begin: Alignment.topLeft,
                end: Alignment.bottomRight,
                colors: isDestructive
                    ? [
                        color.withOpacity(0.8),
                        color.withOpacity(0.4),
                      ]
                    : [
                        color.withOpacity(0.3),
                        color.withOpacity(0.1),
                      ],
              ),
              border: Border.all(
                color: color.withOpacity(0.5),
                width: 1,
              ),
              boxShadow: [
                BoxShadow(
                  color: color.withOpacity(0.2),
                  blurRadius: 8,
                  spreadRadius: 1,
                ),
              ],
            ),
            child: Icon(
              icon,
              color: isDestructive ? Colors.white : color.withOpacity(0.9),
              size: 20,
            ),
          ),
          const SizedBox(height: 4),
          Text(
            label,
            style: TextStyle(
              fontSize: 10,
              fontWeight: FontWeight.w600,
              color: isDestructive ? color : color.withOpacity(0.8),
            ),
          ),
        ],
      ),
    ).animate().scale(duration: 200.ms, curve: Curves.easeOutBack);
  }

  Widget _buildChatContent(BuildContext context, bool hasUnread) {
    final displayName = widget.chat.name ?? widget.chat.displayName;
    final rawLastMessage = widget.chat.lastMessage ?? 'No messages yet';
    final isEdited = widget.chat.lastMessageIsEdited;
    final lastMessageText = isEdited ? '✏️ $rawLastMessage' : rawLastMessage;

    // Presence Logic
    final presenceService = context.watch<PresenceService>();
    final otherUserId = widget.chat.otherUserId;
    final isOnline = otherUserId != null
        ? presenceService.isUserOnline(otherUserId)
        : widget.chat.otherUserOnline;

    return Container(
      margin: const EdgeInsets.only(bottom: 4),
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 12),
      decoration: BoxDecoration(
        gradient: hasUnread
            ? LinearGradient(
                colors: [
                  AppColors.primary.withOpacity(0.15),
                  AppColors.primary.withOpacity(0.05),
                ],
                begin: Alignment.centerLeft,
                end: Alignment.centerRight,
              )
            : LinearGradient(
                colors: [
                  AppColors.darkCard.withOpacity(0.7),
                  AppColors.darkCard.withOpacity(0.4),
                ],
                begin: Alignment.centerLeft,
                end: Alignment.centerRight,
              ),
        borderRadius: BorderRadius.circular(16),
        border: hasUnread
            ? Border.all(color: AppColors.primary.withOpacity(0.3))
            : Border.all(color: Colors.white.withOpacity(0.05)),
        boxShadow: hasUnread
            ? [
                BoxShadow(
                  color: AppColors.primary.withOpacity(0.1),
                  blurRadius: 12,
                  offset: const Offset(0, 4),
                )
              ]
            : null,
      ),
      child: Row(
        children: [
          // Avatar
          Stack(
            children: [
              UserAvatar(
                size: 48,
                name: displayName,
                imageUrl: widget.chat.avatarUrl,
              ),
              if (isOnline)
                Positioned(
                  right: 0,
                  bottom: 0,
                  child: Container(
                    width: 12,
                    height: 12,
                    decoration: BoxDecoration(
                      color: AppColors.success,
                      shape: BoxShape.circle,
                      border: Border.all(
                        color: AppColors.darkCard,
                        width: 2,
                      ),
                      boxShadow: [
                        BoxShadow(
                          color: AppColors.success.withOpacity(0.5),
                          blurRadius: 4,
                        ),
                      ],
                    ),
                  ),
                ),
            ],
          ),
          const SizedBox(width: 12),

          // Main Content
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                Row(
                  children: [
                    Expanded(
                      child: Text(
                        displayName,
                        style: TextStyle(
                          color: Colors.white,
                          fontSize: 15,
                          fontWeight:
                              hasUnread ? FontWeight.bold : FontWeight.w600,
                          letterSpacing: 0.3,
                        ),
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                      ),
                    ),
                    if (widget.chat.isPinned)
                      Transform.rotate(
                        angle: 0.5,
                        child: Icon(
                          Icons.push_pin,
                          size: 14,
                          color: AppColors.warning.withOpacity(0.8),
                        ),
                      ),
                    if (widget.chat.isMuted) ...[
                      const SizedBox(width: 4),
                      Icon(
                        Icons.volume_off,
                        size: 14,
                        color: Colors.white.withOpacity(0.4),
                      ),
                    ],
                    const SizedBox(width: 8),
                    if (widget.chat.lastMessageAt != null)
                      Text(
                        _formatTime(widget.chat.lastMessageAt!),
                        style: TextStyle(
                          color: hasUnread
                              ? AppColors.primary
                              : AppColors.neutral500,
                          fontSize: 11,
                          fontWeight:
                              hasUnread ? FontWeight.w700 : FontWeight.w500,
                        ),
                      ),
                  ],
                ),
                const SizedBox(height: 4),
                // Show poll/event indicator if last message is a poll or event
                if (widget.chat.lastMessageType == 'poll' &&
                    widget.chat.lastMessagePollId != null)
                  Row(
                    children: [
                      Container(
                        padding: const EdgeInsets.symmetric(
                            horizontal: 6, vertical: 2),
                        decoration: BoxDecoration(
                          color: AppColors.primary.withOpacity(0.2),
                          borderRadius: BorderRadius.circular(4),
                        ),
                        child: Row(
                          mainAxisSize: MainAxisSize.min,
                          children: [
                            Icon(Icons.poll,
                                size: 12, color: AppColors.primary),
                            const SizedBox(width: 4),
                            Text(
                              'Poll',
                              style: TextStyle(
                                color: AppColors.primary,
                                fontSize: 10,
                                fontWeight: FontWeight.bold,
                              ),
                            ),
                          ],
                        ),
                      ),
                      const SizedBox(width: 6),
                      Expanded(
                        child: Text(
                          widget.chat.lastMessage ?? 'Vote now',
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                          style: TextStyle(
                            color: hasUnread
                                ? Colors.white.withOpacity(0.9)
                                : Colors.white.withOpacity(0.5),
                            fontSize: 13,
                            fontWeight:
                                hasUnread ? FontWeight.w500 : FontWeight.normal,
                            height: 1.2,
                          ),
                        ),
                      ),
                      if (hasUnread) ...[
                        const SizedBox(width: 8),
                        _buildUnreadBadge(),
                      ],
                    ],
                  )
                else if (widget.chat.lastMessageType == 'event' &&
                    widget.chat.lastMessageEventId != null)
                  Row(
                    children: [
                      Container(
                        padding: const EdgeInsets.symmetric(
                            horizontal: 6, vertical: 2),
                        decoration: BoxDecoration(
                          color: AppColors.accent.withOpacity(0.2),
                          borderRadius: BorderRadius.circular(4),
                        ),
                        child: Row(
                          mainAxisSize: MainAxisSize.min,
                          children: [
                            Icon(Icons.event,
                                size: 12, color: AppColors.accent),
                            const SizedBox(width: 4),
                            Text(
                              'Event',
                              style: TextStyle(
                                color: AppColors.accent,
                                fontSize: 10,
                                fontWeight: FontWeight.bold,
                              ),
                            ),
                          ],
                        ),
                      ),
                      const SizedBox(width: 6),
                      Expanded(
                        child: Text(
                          widget.chat.lastMessage ?? 'RSVP now',
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                          style: TextStyle(
                            color: hasUnread
                                ? Colors.white.withOpacity(0.9)
                                : Colors.white.withOpacity(0.5),
                            fontSize: 13,
                            fontWeight:
                                hasUnread ? FontWeight.w500 : FontWeight.normal,
                            height: 1.2,
                          ),
                        ),
                      ),
                      if (hasUnread) ...[
                        const SizedBox(width: 8),
                        _buildUnreadBadge(),
                      ],
                    ],
                  )
                else
                  Row(
                    children: [
                      Expanded(
                        child: Text(
                          lastMessageText,
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                          style: TextStyle(
                            color: hasUnread
                                ? Colors.white.withOpacity(0.9)
                                : Colors.white.withOpacity(0.5),
                            fontSize: 13,
                            fontWeight:
                                hasUnread ? FontWeight.w500 : FontWeight.normal,
                            height: 1.2,
                          ),
                        ),
                      ),
                      if (hasUnread) ...[
                        const SizedBox(width: 8),
                        Container(
                          padding: const EdgeInsets.symmetric(
                              horizontal: 8, vertical: 2),
                          decoration: BoxDecoration(
                            gradient: AppColors.primaryGradient,
                            borderRadius: BorderRadius.circular(10),
                            boxShadow: [
                              BoxShadow(
                                color: AppColors.primary.withOpacity(0.4),
                                blurRadius: 6,
                                offset: const Offset(0, 2),
                              ),
                            ],
                          ),
                          child: Text(
                            widget.chat.unreadCount > 99
                                ? '99+'
                                : widget.chat.unreadCount.toString(),
                            style: const TextStyle(
                              color: Colors.white,
                              fontSize: 10,
                              fontWeight: FontWeight.bold,
                            ),
                          ),
                        ),
                      ],
                    ],
                  ),
              ],
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildUnreadBadge() {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
      decoration: BoxDecoration(
        gradient: AppColors.primaryGradient,
        borderRadius: BorderRadius.circular(10),
        boxShadow: [
          BoxShadow(
            color: AppColors.primary.withOpacity(0.4),
            blurRadius: 6,
            offset: const Offset(0, 2),
          ),
        ],
      ),
      child: Text(
        widget.chat.unreadCount > 99
            ? '99+'
            : widget.chat.unreadCount.toString(),
        style: const TextStyle(
          color: Colors.white,
          fontSize: 10,
          fontWeight: FontWeight.bold,
        ),
      ),
    );
  }

  void _navigateToChat(BuildContext context) {
    final isGroupChat = widget.chat.type == ChatType.group;
    Navigator.push(
      context,
      MaterialPageRoute(
        builder: (_) => ChatScreen(
          chatId: widget.chat.id,
          oderId: widget.chat.otherUserId,
          userName: widget.chat.name ?? widget.chat.displayName,
          userAvatar: widget.chat.avatarUrl ?? '',
          isOnline: widget.chat.otherUserOnline,
          userLanguage: null,
          isGroupChat: isGroupChat,
          groupId: widget.chat.groupId,
        ),
      ),
    );
  }

  String _formatTime(DateTime dateTime) {
    final now = DateTime.now();
    final difference = now.difference(dateTime);

    if (difference.inMinutes < 1) {
      return 'now';
    } else if (difference.inMinutes < 60) {
      return '${difference.inMinutes}m';
    } else if (difference.inHours < 24) {
      return '${difference.inHours}h';
    } else if (difference.inDays < 7) {
      final days = difference.inDays;
      return days == 1 ? 'Yesterday' : '${days}d';
    } else {
      return '${dateTime.day}/${dateTime.month}';
    }
  }
}
