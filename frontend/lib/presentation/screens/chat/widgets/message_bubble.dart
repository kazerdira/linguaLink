import 'package:flutter/material.dart';
import 'package:flutter_animate/flutter_animate.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import '../../../../core/theme/app_theme.dart';
import '../../../../core/widgets/app_widgets.dart';
import '../../../../domain/entities/message.dart';
import '../../../bloc/auth/auth_bloc.dart';

/// Widget for displaying a single message bubble with reactions
class MessageBubble extends StatelessWidget {
  final Message message;
  final bool isMe;
  final String otherUserName;
  final String otherUserAvatar;
  final VoidCallback onLongPress;
  final VoidCallback onDoubleTap;
  final VoidCallback onSwipeReply;
  final VoidCallback onReactionsTap;
  final Widget Function(MessagePreview replyTo, bool isMe) buildReplyReference;

  const MessageBubble({
    super.key,
    required this.message,
    required this.isMe,
    required this.otherUserName,
    required this.otherUserAvatar,
    required this.onLongPress,
    required this.onDoubleTap,
    required this.onSwipeReply,
    required this.onReactionsTap,
    required this.buildReplyReference,
  });

  @override
  Widget build(BuildContext context) {
    final time =
        "${message.createdAt.hour.toString().padLeft(2, '0')}:${message.createdAt.minute.toString().padLeft(2, '0')}";
    final hasReactions = message.reactions.isNotEmpty;
    final hasReplyTo = message.replyTo != null;

    return Dismissible(
      key: Key('message_${message.id}'),
      direction: DismissDirection.startToEnd,
      confirmDismiss: (direction) async {
        onSwipeReply();
        return false;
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
        onLongPress: onLongPress,
        onDoubleTap: onDoubleTap,
        child: Padding(
          padding: const EdgeInsets.only(bottom: 4),
          child: Row(
            mainAxisAlignment:
                isMe ? MainAxisAlignment.end : MainAxisAlignment.start,
            crossAxisAlignment: CrossAxisAlignment.end,
            children: [
              if (!isMe) ...[
                Container(
                  margin: const EdgeInsets.only(right: 8, bottom: 20),
                  child: UserAvatar(
                    size: 28,
                    name: otherUserName,
                    imageUrl:
                        otherUserAvatar.isNotEmpty ? otherUserAvatar : null,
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
                              if (hasReplyTo)
                                buildReplyReference(message.replyTo!, isMe),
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
                        if (hasReactions)
                          Positioned(
                            bottom: -10,
                            right: isMe ? null : 1,
                            left: isMe ? 1 : null,
                            child: GestureDetector(
                              onTap: onReactionsTap,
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
                        // Pin indicator
                        if (message.isPinned) ...[
                          Icon(
                            Icons.push_pin_rounded,
                            size: 12,
                            color: AppColors.primary.withOpacity(0.8),
                          ),
                          const SizedBox(width: 4),
                        ],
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
}

/// Reply reference widget shown inside message bubbles
class ReplyReference extends StatelessWidget {
  final MessagePreview replyTo;
  final bool isMe;
  final String otherUserName;

  const ReplyReference({
    super.key,
    required this.replyTo,
    required this.isMe,
    required this.otherUserName,
  });

  @override
  Widget build(BuildContext context) {
    final currentUserId = context.read<AuthBloc>().state.user?.id ?? '';
    final isReplyToMe = replyTo.senderId == currentUserId;
    final senderName = isReplyToMe ? 'You' : otherUserName;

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
}

/// Reactions badge shown below message bubbles
class ReactionsBadge extends StatelessWidget {
  final List<Reaction> reactions;

  const ReactionsBadge({super.key, required this.reactions});

  @override
  Widget build(BuildContext context) {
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
}

/// Date separator between messages
class DateSeparator extends StatelessWidget {
  final DateTime date;

  const DateSeparator({super.key, required this.date});

  @override
  Widget build(BuildContext context) {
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
}

/// Typing indicator widget
class TypingIndicator extends StatelessWidget {
  final String typingUserName;

  const TypingIndicator({super.key, required this.typingUserName});

  @override
  Widget build(BuildContext context) {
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
            _TypingDot(index: 0),
            const SizedBox(width: 3),
            _TypingDot(index: 1),
            const SizedBox(width: 3),
            _TypingDot(index: 2),
          ],
        ),
      ),
    ).animate().fadeIn();
  }
}

class _TypingDot extends StatelessWidget {
  final int index;

  const _TypingDot({required this.index});

  @override
  Widget build(BuildContext context) {
    return Container(
      width: 6,
      height: 6,
      decoration: BoxDecoration(
        color: AppColors.primary.withOpacity(0.6),
        shape: BoxShape.circle,
      ),
    )
        .animate(onPlay: (controller) => controller.repeat())
        .scaleXY(
            begin: 0.5, end: 1.0, duration: 600.ms, delay: (index * 150).ms)
        .then()
        .scaleXY(begin: 1.0, end: 0.5, duration: 600.ms);
  }
}
