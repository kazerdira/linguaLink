import 'dart:ui';
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import '../../../../core/theme/app_theme.dart';
import '../../../../core/utils/language_utils.dart';
import '../../../../core/widgets/app_widgets.dart';
import '../../../../data/services/presence_service.dart';

/// Chat screen header with user info, status, and actions
class ChatHeader extends StatelessWidget {
  final String userName;
  final String userAvatar;
  final String? userLanguage;
  final String? otherUserId;
  final bool isOnline;
  final VoidCallback onBackPressed;
  final VoidCallback onUserProfileTap;
  final VoidCallback onVideoCallTap;
  final bool isGroupChat;
  final int? memberCount;

  const ChatHeader({
    super.key,
    required this.userName,
    required this.userAvatar,
    required this.userLanguage,
    required this.otherUserId,
    required this.isOnline,
    required this.onBackPressed,
    required this.onUserProfileTap,
    required this.onVideoCallTap,
    this.isGroupChat = false,
    this.memberCount,
  });

  @override
  Widget build(BuildContext context) {
    // For group chats, use different layout
    if (isGroupChat) {
      return _buildGroupHeader(context);
    }
    return _buildDirectChatHeader(context);
  }

  Widget _buildGroupHeader(BuildContext context) {
    return ClipRect(
      child: BackdropFilter(
        filter: ImageFilter.blur(sigmaX: 10, sigmaY: 10),
        child: Container(
          color: Colors.black.withOpacity(0.2),
          child: SafeArea(
            bottom: false,
            child: Container(
              padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 12),
              child: Row(
                children: [
                  // Back button
                  Container(
                    decoration: BoxDecoration(
                      color: Colors.white.withOpacity(0.08),
                      borderRadius: BorderRadius.circular(12),
                    ),
                    child: IconButton(
                      onPressed: onBackPressed,
                      icon: const Icon(
                        Icons.arrow_back_rounded,
                        color: Colors.white,
                        size: 22,
                      ),
                    ),
                  ),
                  const SizedBox(width: 12),

                  // Group info
                  Expanded(
                    child: GestureDetector(
                      onTap: onUserProfileTap,
                      child: Row(
                        children: [
                          // Group avatar with icon
                          Container(
                            padding: const EdgeInsets.all(2),
                            decoration: BoxDecoration(
                              shape: BoxShape.circle,
                              gradient: AppColors.primaryGradient,
                            ),
                            child: Container(
                              width: 42,
                              height: 42,
                              decoration: BoxDecoration(
                                shape: BoxShape.circle,
                                color: AppColors.darkCard,
                              ),
                              child: userAvatar.isNotEmpty
                                  ? ClipOval(
                                      child: Image.network(
                                        userAvatar,
                                        fit: BoxFit.cover,
                                        errorBuilder: (_, __, ___) =>
                                            const Icon(Icons.group_rounded,
                                                color: Colors.white70,
                                                size: 24),
                                      ),
                                    )
                                  : const Icon(Icons.group_rounded,
                                      color: Colors.white70, size: 24),
                            ),
                          ),
                          const SizedBox(width: 12),
                          Expanded(
                            child: Column(
                              crossAxisAlignment: CrossAxisAlignment.start,
                              children: [
                                Text(
                                  userName,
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
                                    Icon(
                                      Icons.people_rounded,
                                      size: 14,
                                      color: Colors.white.withOpacity(0.6),
                                    ),
                                    const SizedBox(width: 4),
                                    Text(
                                      memberCount != null
                                          ? '$memberCount members'
                                          : 'Group chat',
                                      style: TextStyle(
                                        color: Colors.white.withOpacity(0.6),
                                        fontSize: 12,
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

                  // More options for group
                  Container(
                    decoration: BoxDecoration(
                      color: Colors.white.withOpacity(0.08),
                      borderRadius: BorderRadius.circular(12),
                    ),
                    child: PopupMenuButton<String>(
                      icon: const Icon(
                        Icons.more_vert_rounded,
                        color: Colors.white70,
                        size: 22,
                      ),
                      color: AppColors.darkCard,
                      shape: RoundedRectangleBorder(
                        borderRadius: BorderRadius.circular(12),
                      ),
                      itemBuilder: (context) => [
                        _buildMenuItem(Icons.search_rounded, 'Search in chat'),
                        _buildMenuItem(
                            Icons.info_outline_rounded, 'Group info'),
                        _buildMenuItem(Icons.notifications_off_rounded, 'Mute'),
                        _buildMenuItem(Icons.exit_to_app_rounded, 'Leave group',
                            isDestructive: true),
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

  Widget _buildDirectChatHeader(BuildContext context) {
    return ClipRect(
      child: BackdropFilter(
        filter: ImageFilter.blur(sigmaX: 10, sigmaY: 10),
        child: Container(
          color: Colors.black.withOpacity(0.2),
          child: SafeArea(
            bottom: false,
            child: Consumer<PresenceService>(
              builder: (context, presenceService, child) {
                final currentlyOnline = otherUserId != null
                    ? presenceService.isUserOnline(otherUserId!)
                    : isOnline;
                final lastSeenText = otherUserId != null
                    ? presenceService.getLastSeenText(otherUserId!)
                    : (isOnline ? 'Online' : 'Offline');

                return Container(
                  padding:
                      const EdgeInsets.symmetric(horizontal: 8, vertical: 12),
                  child: Row(
                    children: [
                      // Back button
                      Container(
                        decoration: BoxDecoration(
                          color: Colors.white.withOpacity(0.08),
                          borderRadius: BorderRadius.circular(12),
                        ),
                        child: IconButton(
                          onPressed: onBackPressed,
                          icon: const Icon(
                            Icons.arrow_back_rounded,
                            color: Colors.white,
                            size: 22,
                          ),
                        ),
                      ),
                      const SizedBox(width: 12),

                      // User info
                      Expanded(
                        child: GestureDetector(
                          onTap: onUserProfileTap,
                          child: Row(
                            children: [
                              Stack(
                                children: [
                                  Container(
                                    padding: const EdgeInsets.all(2),
                                    decoration: BoxDecoration(
                                      shape: BoxShape.circle,
                                      border: Border.all(
                                        color: currentlyOnline
                                            ? AppColors.success
                                            : Colors.white.withOpacity(0.2),
                                        width: 2,
                                      ),
                                    ),
                                    child: UserAvatar(
                                      size: 42,
                                      name: userName,
                                      imageUrl: userAvatar.isNotEmpty
                                          ? userAvatar
                                          : null,
                                    ),
                                  ),
                                  if (currentlyOnline)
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
                                      userName,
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
                                        if (userLanguage != null) ...[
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
                                              "${LanguageUtils.getFlag(userLanguage!)} Native",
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
                                              ? (currentlyOnline
                                                  ? 'Online'
                                                  : 'Offline')
                                              : lastSeenText,
                                          style: TextStyle(
                                            color: currentlyOnline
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

                      // Video call button
                      Container(
                        decoration: BoxDecoration(
                          color: Colors.white.withOpacity(0.08),
                          borderRadius: BorderRadius.circular(12),
                        ),
                        child: IconButton(
                          onPressed: onVideoCallTap,
                          icon: const Icon(
                            Icons.videocam_rounded,
                            color: Colors.white70,
                            size: 22,
                          ),
                        ),
                      ),
                      const SizedBox(width: 8),

                      // More options
                      Container(
                        decoration: BoxDecoration(
                          color: Colors.white.withOpacity(0.08),
                          borderRadius: BorderRadius.circular(12),
                        ),
                        child: PopupMenuButton<String>(
                          icon: const Icon(
                            Icons.more_vert_rounded,
                            color: Colors.white70,
                            size: 22,
                          ),
                          color: AppColors.darkCard,
                          shape: RoundedRectangleBorder(
                            borderRadius: BorderRadius.circular(12),
                          ),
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
}
