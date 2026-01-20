import 'dart:ui';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import '../../../../core/theme/app_theme.dart';
import '../../../../domain/entities/message.dart';

/// Shows the message options bottom sheet (reply, copy, edit, delete, pin, reactions)
void showMessageOptionsSheet({
  required BuildContext context,
  required Message message,
  required bool isMe,
  required String currentUserId,
  required VoidCallback onReply,
  required VoidCallback onCopy,
  required VoidCallback onEdit,
  required VoidCallback onDelete,
  required void Function(String emoji) onReaction,
  VoidCallback? onPin,
  bool isGroupChat = false,
  bool isGroupAdmin = false,
}) {
  showModalBottomSheet(
    context: context,
    backgroundColor: Colors.transparent,
    isScrollControlled: true,
    builder: (ctx) => _MessageOptionsSheet(
      message: message,
      isMe: isMe,
      currentUserId: currentUserId,
      isGroupChat: isGroupChat,
      isGroupAdmin: isGroupAdmin,
      onReply: () {
        FocusScope.of(ctx).unfocus();
        Navigator.pop(ctx);
        onReply();
      },
      onCopy: () {
        FocusScope.of(ctx).unfocus();
        Navigator.pop(ctx);
        Clipboard.setData(ClipboardData(text: message.content));
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(
            content: Text('Message copied'),
            backgroundColor: AppColors.darkCard,
            duration: Duration(seconds: 1),
          ),
        );
        onCopy();
      },
      onEdit: () {
        FocusScope.of(ctx).unfocus();
        Navigator.pop(ctx);
        onEdit();
      },
      onDelete: () {
        FocusScope.of(ctx).unfocus();
        Navigator.pop(ctx);
        onDelete();
      },
      onPin: onPin != null
          ? () {
              FocusScope.of(ctx).unfocus();
              Navigator.pop(ctx);
              onPin();
            }
          : null,
      onReaction: (emoji) {
        FocusScope.of(ctx).unfocus();
        Navigator.pop(ctx);
        onReaction(emoji);
      },
    ),
  );
}

class _MessageOptionsSheet extends StatelessWidget {
  final Message message;
  final bool isMe;
  final String currentUserId;
  final bool isGroupChat;
  final bool isGroupAdmin;
  final VoidCallback onReply;
  final VoidCallback onCopy;
  final VoidCallback onEdit;
  final VoidCallback onDelete;
  final VoidCallback? onPin;
  final void Function(String emoji) onReaction;

  const _MessageOptionsSheet({
    required this.message,
    required this.isMe,
    required this.currentUserId,
    this.isGroupChat = false,
    this.isGroupAdmin = false,
    required this.onReply,
    required this.onCopy,
    required this.onEdit,
    required this.onDelete,
    this.onPin,
    required this.onReaction,
  });

  @override
  Widget build(BuildContext context) {
    return Container(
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
                      _ActionIcon(
                        icon: Icons.reply_rounded,
                        label: 'Reply',
                        onTap: onReply,
                      ),
                      _ActionIcon(
                        icon: Icons.copy_rounded,
                        label: 'Copy',
                        onTap: onCopy,
                      ),
                      if (isMe && message.canEdit)
                        _ActionIcon(
                          icon: Icons.edit_rounded,
                          label: 'Edit',
                          onTap: onEdit,
                        ),
                      // Pin/Unpin option for group admins
                      if (isGroupChat && isGroupAdmin && onPin != null)
                        _ActionIcon(
                          icon: message.isPinned
                              ? Icons.push_pin_rounded
                              : Icons.push_pin_outlined,
                          label: message.isPinned ? 'Unpin' : 'Pin',
                          onTap: onPin!,
                        ),
                      if (isMe)
                        _ActionIcon(
                          icon: Icons.delete_rounded,
                          label: 'Delete',
                          isDestructive: true,
                          onTap: onDelete,
                        ),
                    ],
                  ),

                  const SizedBox(height: 12),
                  Divider(color: Colors.white.withOpacity(0.08), height: 1),
                  const SizedBox(height: 12),

                  // Quick reactions row
                  Row(
                    mainAxisAlignment: MainAxisAlignment.spaceEvenly,
                    children: ['❤️', '😂', '😮', '😢', '😡', '👍'].map((emoji) {
                      final hasReacted = message.reactions.any(
                        (r) => r.userId == currentUserId && r.emoji == emoji,
                      );
                      return GestureDetector(
                        onTap: () => onReaction(emoji),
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
    );
  }
}

class _ActionIcon extends StatelessWidget {
  final IconData icon;
  final String label;
  final VoidCallback onTap;
  final bool isDestructive;

  const _ActionIcon({
    required this.icon,
    required this.label,
    required this.onTap,
    this.isDestructive = false,
  });

  @override
  Widget build(BuildContext context) {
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
}

/// Shows reaction details bottom sheet
void showReactionDetailsSheet({
  required BuildContext context,
  required Message message,
}) {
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

/// Shows delete confirmation bottom sheet
void showDeleteConfirmationSheet({
  required BuildContext context,
  required Message message,
  required VoidCallback onDeleteForEveryone,
  required VoidCallback onDeleteForMe,
}) {
  showModalBottomSheet(
    context: context,
    backgroundColor: Colors.transparent,
    isScrollControlled: true,
    builder: (ctx) => Container(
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
                        FocusScope.of(ctx).unfocus();
                        Navigator.pop(ctx);
                        onDeleteForEveryone();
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
                        FocusScope.of(ctx).unfocus();
                        Navigator.pop(ctx);
                        onDeleteForMe();
                      },
                      style: OutlinedButton.styleFrom(
                        foregroundColor: Colors.white70,
                        side: BorderSide(color: Colors.white.withOpacity(0.15)),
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
                        FocusScope.of(ctx).unfocus();
                        Navigator.pop(ctx);
                      },
                      child: Text(
                        'Cancel',
                        style: TextStyle(color: Colors.white.withOpacity(0.4)),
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

/// Shows attachment options bottom sheet
void showAttachmentOptionsSheet({
  required BuildContext context,
}) {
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
              _AttachmentOption(
                icon: Icons.image_rounded,
                label: 'Photo',
                color: const Color(0xFF6366F1),
                onTap: () => Navigator.pop(context),
              ),
              _AttachmentOption(
                icon: Icons.camera_alt_rounded,
                label: 'Camera',
                color: const Color(0xFFEC4899),
                onTap: () => Navigator.pop(context),
              ),
              _AttachmentOption(
                icon: Icons.insert_drive_file_rounded,
                label: 'Document',
                color: const Color(0xFF10B981),
                onTap: () => Navigator.pop(context),
              ),
              _AttachmentOption(
                icon: Icons.location_on_rounded,
                label: 'Location',
                color: const Color(0xFFF59E0B),
                onTap: () => Navigator.pop(context),
              ),
            ],
          ),
          const SizedBox(height: 16),
        ],
      ),
    ),
  );
}

class _AttachmentOption extends StatelessWidget {
  final IconData icon;
  final String label;
  final Color color;
  final VoidCallback onTap;

  const _AttachmentOption({
    required this.icon,
    required this.label,
    required this.color,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    return GestureDetector(
      onTap: onTap,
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
}
