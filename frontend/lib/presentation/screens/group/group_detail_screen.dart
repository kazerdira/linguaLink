import 'dart:ui';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_animate/flutter_animate.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import '../../../core/theme/app_theme.dart';
import '../../../core/utils/language_utils.dart';
import '../../../domain/entities/group.dart';
import '../../bloc/group/bloc.dart';
import '../chat/chat_screen.dart';
import 'edit_group_screen.dart';
import 'group_polls_screen.dart';
import 'group_events_screen.dart';

/// Group Detail Screen - Shows group info, members, and provides access to chat
class GroupDetailScreen extends StatefulWidget {
  final String groupId;

  const GroupDetailScreen({super.key, required this.groupId});

  @override
  State<GroupDetailScreen> createState() => _GroupDetailScreenState();
}

class _GroupDetailScreenState extends State<GroupDetailScreen>
    with SingleTickerProviderStateMixin {
  late TabController _tabController;
  Group? _cachedGroup;

  @override
  void initState() {
    super.initState();
    _tabController = TabController(length: 2, vsync: this);
    // Load group details
    context.read<GroupBloc>().add(LoadGroupDetails(widget.groupId));
  }

  @override
  void dispose() {
    _tabController.dispose();
    super.dispose();
  }

  void _openGroupChat(Group group) {
    if (group.chatId != null) {
      // Check if current user is admin (creator, admin, or moderator)
      final isAdmin = group.userRole != null &&
          (group.userRole == GroupRole.creator ||
              group.userRole == GroupRole.admin ||
              group.userRole == GroupRole.moderator);

      Navigator.of(context).push(
        MaterialPageRoute(
          builder: (context) => ChatScreen(
            chatId: group.chatId,
            userName: group.name,
            userAvatar: group.imageUrl ?? '',
            isGroupChat: true,
            groupId: group.id,
            isGroupAdmin: isAdmin,
          ),
        ),
      );
    } else {
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: const Text('Group chat not available'),
          backgroundColor: AppColors.error,
        ),
      );
    }
  }

  void _leaveGroup(String groupId) {
    showDialog(
      context: context,
      builder: (context) => AlertDialog(
        backgroundColor: AppColors.darkCard,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(20),
        ),
        title: const Text(
          'Leave Group?',
          style: TextStyle(color: Colors.white),
        ),
        content: Text(
          'Are you sure you want to leave this group?',
          style: TextStyle(color: Colors.white.withOpacity(0.7)),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context),
            child: Text(
              'Cancel',
              style: TextStyle(color: Colors.white.withOpacity(0.5)),
            ),
          ),
          TextButton(
            onPressed: () {
              Navigator.pop(context);
              context.read<GroupBloc>().add(LeaveGroup(groupId));
              Navigator.pop(context); // Pop detail screen
            },
            child: Text(
              'Leave',
              style: TextStyle(color: AppColors.error),
            ),
          ),
        ],
      ),
    );
  }

  void _editGroup(Group group) async {
    final result = await Navigator.push<bool>(
      context,
      MaterialPageRoute(
        builder: (context) => EditGroupScreen(group: group),
      ),
    );

    // Refresh group details if changes were made
    if (result == true) {
      context.read<GroupBloc>().add(LoadGroupDetails(widget.groupId));
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: AppColors.darkBackground,
      body: BlocConsumer<GroupBloc, GroupState>(
        listener: (context, state) {
          if (state is GroupLeft) {
            ScaffoldMessenger.of(context).showSnackBar(
              SnackBar(
                content: const Text('Left group successfully'),
                backgroundColor: AppColors.success,
              ),
            );
          }
          if (state is GroupError) {
            ScaffoldMessenger.of(context).showSnackBar(
              SnackBar(
                content: Text(state.message),
                backgroundColor: AppColors.error,
              ),
            );
          }
        },
        builder: (context, state) {
          // Cache the group when loaded
          if (state is GroupDetailsLoaded) {
            _cachedGroup = state.group;
          }

          // Show loading only on initial load (no cached group yet)
          if (state is GroupLoading && _cachedGroup == null) {
            return _buildLoadingState();
          }

          // Use cached group if available
          if (_cachedGroup != null) {
            return _buildContent(_cachedGroup!);
          }

          if (state is GroupDetailsLoaded) {
            return _buildContent(state.group);
          }

          if (state is GroupError && _cachedGroup == null) {
            return _buildErrorState(state.message);
          }

          return _buildLoadingState();
        },
      ),
    );
  }

  Widget _buildLoadingState() {
    return const Center(
      child: CircularProgressIndicator(color: AppColors.primary),
    );
  }

  Widget _buildErrorState(String message) {
    return SafeArea(
      child: Column(
        children: [
          _buildAppBar(null),
          Expanded(
            child: Center(
              child: Padding(
                padding: const EdgeInsets.all(32),
                child: Column(
                  mainAxisAlignment: MainAxisAlignment.center,
                  children: [
                    Icon(
                      Icons.error_outline_rounded,
                      size: 64,
                      color: AppColors.error,
                    ),
                    const SizedBox(height: 16),
                    Text(
                      'Failed to load group',
                      style: const TextStyle(
                        color: Colors.white,
                        fontSize: 18,
                        fontWeight: FontWeight.bold,
                      ),
                    ),
                    const SizedBox(height: 8),
                    Text(
                      message,
                      textAlign: TextAlign.center,
                      style: TextStyle(color: Colors.white.withOpacity(0.5)),
                    ),
                    const SizedBox(height: 24),
                    ElevatedButton(
                      onPressed: () {
                        context
                            .read<GroupBloc>()
                            .add(LoadGroupDetails(widget.groupId));
                      },
                      style: ElevatedButton.styleFrom(
                        backgroundColor: AppColors.primary,
                      ),
                      child: const Text('Retry'),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildContent(Group group) {
    return CustomScrollView(
      slivers: [
        // App Bar
        SliverToBoxAdapter(
          child: SafeArea(
            bottom: false,
            child: _buildAppBar(group),
          ),
        ),

        // Group Header Card
        SliverToBoxAdapter(
          child: _buildGroupHeader(group),
        ),

        // Tab Bar
        SliverToBoxAdapter(
          child: _buildTabBar(),
        ),

        // Tab Content
        SliverFillRemaining(
          child: TabBarView(
            controller: _tabController,
            children: [
              _buildInfoTab(group),
              _buildMembersTab(group),
            ],
          ),
        ),
      ],
    );
  }

  Widget _buildAppBar(Group? group) {
    return Container(
      padding: const EdgeInsets.fromLTRB(8, 8, 8, 0),
      child: Row(
        children: [
          // Back button
          IconButton(
            onPressed: () => Navigator.pop(context),
            icon: Container(
              padding: const EdgeInsets.all(8),
              decoration: BoxDecoration(
                color: Colors.white.withOpacity(0.05),
                borderRadius: BorderRadius.circular(12),
              ),
              child: const Icon(
                Icons.arrow_back_rounded,
                color: Colors.white,
                size: 20,
              ),
            ),
          ),
          const Spacer(),
          if (group != null) ...[
            // Debug: Log chatId
            Builder(builder: (context) {
              debugPrint(
                  '💬 GroupDetailScreen: group.id=${group.id}, chatId=${group.chatId}');
              return const SizedBox.shrink();
            }),
            // Chat button - always show, handle missing chatId in _openGroupChat
            IconButton(
              onPressed: () => _openGroupChat(group),
              icon: Container(
                padding: const EdgeInsets.all(10),
                decoration: BoxDecoration(
                  gradient:
                      group.chatId != null ? AppColors.primaryGradient : null,
                  color: group.chatId == null
                      ? Colors.white.withOpacity(0.1)
                      : null,
                  borderRadius: BorderRadius.circular(12),
                  boxShadow: group.chatId != null
                      ? [
                          BoxShadow(
                            color: AppColors.primary.withOpacity(0.3),
                            blurRadius: 8,
                            offset: const Offset(0, 2),
                          ),
                        ]
                      : null,
                ),
                child: Icon(
                  Icons.chat_bubble_rounded,
                  color: group.chatId != null
                      ? Colors.white
                      : Colors.white.withOpacity(0.5),
                  size: 20,
                ),
              ),
            ),
            // Settings/Menu
            PopupMenuButton<String>(
              icon: Container(
                padding: const EdgeInsets.all(8),
                decoration: BoxDecoration(
                  color: Colors.white.withOpacity(0.05),
                  borderRadius: BorderRadius.circular(12),
                ),
                child: const Icon(
                  Icons.more_vert_rounded,
                  color: Colors.white,
                  size: 20,
                ),
              ),
              color: AppColors.darkCard,
              shape: RoundedRectangleBorder(
                borderRadius: BorderRadius.circular(12),
              ),
              onSelected: (value) {
                if (value == 'leave') {
                  _leaveGroup(group.id);
                } else if (value == 'edit') {
                  _editGroup(group);
                }
              },
              itemBuilder: (context) => [
                // Show edit option for admins and creators
                if (group.userRole == GroupRole.admin ||
                    group.userRole == GroupRole.creator)
                  const PopupMenuItem(
                    value: 'edit',
                    child: Row(
                      children: [
                        Icon(Icons.edit_rounded, color: Colors.white70),
                        SizedBox(width: 12),
                        Text(
                          'Edit Group',
                          style: TextStyle(color: Colors.white),
                        ),
                      ],
                    ),
                  ),
                PopupMenuItem(
                  value: 'leave',
                  child: Row(
                    children: [
                      Icon(Icons.exit_to_app_rounded, color: AppColors.error),
                      const SizedBox(width: 12),
                      Text(
                        'Leave Group',
                        style: TextStyle(color: AppColors.error),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ],
        ],
      ),
    );
  }

  Widget _buildGroupHeader(Group group) {
    return Container(
      margin: const EdgeInsets.fromLTRB(16, 8, 16, 16),
      padding: const EdgeInsets.all(20),
      decoration: BoxDecoration(
        gradient: LinearGradient(
          begin: Alignment.topLeft,
          end: Alignment.bottomRight,
          colors: [
            AppColors.darkCard,
            AppColors.darkSurface,
          ],
        ),
        borderRadius: BorderRadius.circular(24),
        border: Border.all(color: Colors.white.withOpacity(0.05)),
        boxShadow: [
          BoxShadow(
            color: Colors.black.withOpacity(0.2),
            blurRadius: 20,
            offset: const Offset(0, 8),
          ),
        ],
      ),
      child: Column(
        children: [
          // Group Avatar
          Container(
            width: 80,
            height: 80,
            decoration: BoxDecoration(
              gradient: AppColors.oceanGradient,
              borderRadius: BorderRadius.circular(20),
              boxShadow: [
                BoxShadow(
                  color: AppColors.accent.withOpacity(0.4),
                  blurRadius: 16,
                  offset: const Offset(0, 6),
                ),
              ],
            ),
            child: Stack(
              children: [
                const Center(
                  child:
                      Icon(Icons.groups_rounded, color: Colors.white, size: 40),
                ),
                if (group.languageCode.isNotEmpty)
                  Positioned(
                    right: -4,
                    bottom: -4,
                    child: Container(
                      padding: const EdgeInsets.all(6),
                      decoration: BoxDecoration(
                        color: AppColors.darkCard,
                        borderRadius: BorderRadius.circular(8),
                        border: Border.all(color: AppColors.darkCard, width: 2),
                      ),
                      child: Text(
                        LanguageUtils.getFlag(group.languageCode),
                        style: const TextStyle(fontSize: 16),
                      ),
                    ),
                  ),
              ],
            ),
          ).animate().scale(delay: 100.ms),
          const SizedBox(height: 16),

          // Group Name
          Text(
            group.name,
            style: const TextStyle(
              color: Colors.white,
              fontSize: 22,
              fontWeight: FontWeight.bold,
            ),
            textAlign: TextAlign.center,
          ).animate().fadeIn(delay: 150.ms),
          const SizedBox(height: 8),

          // Description
          if (group.description != null)
            Text(
              group.description!,
              style: TextStyle(
                color: Colors.white.withOpacity(0.6),
                fontSize: 14,
              ),
              textAlign: TextAlign.center,
              maxLines: 2,
              overflow: TextOverflow.ellipsis,
            ).animate().fadeIn(delay: 200.ms),
          const SizedBox(height: 16),

          // Stats Row
          Wrap(
            alignment: WrapAlignment.center,
            spacing: 24,
            runSpacing: 12,
            children: [
              _buildStatItem(
                Icons.people_rounded,
                '${group.memberCount}',
                'Members',
              ),
              _buildStatItem(
                Icons.language_rounded,
                LanguageUtils.getName(group.languageCode),
                'Language',
              ),
              _buildStatItem(
                Icons.category_rounded,
                group.category,
                'Category',
              ),
            ],
          ).animate().fadeIn(delay: 250.ms),

          // Open Chat Button
          if (group.chatId != null) ...[
            const SizedBox(height: 20),
            GestureDetector(
              onTap: () => _openGroupChat(group),
              child: Container(
                padding:
                    const EdgeInsets.symmetric(horizontal: 32, vertical: 14),
                decoration: BoxDecoration(
                  gradient: AppColors.primaryGradient,
                  borderRadius: BorderRadius.circular(16),
                  boxShadow: [
                    BoxShadow(
                      color: AppColors.primary.withOpacity(0.4),
                      blurRadius: 16,
                      offset: const Offset(0, 6),
                    ),
                  ],
                ),
                child: const Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Icon(Icons.chat_bubble_rounded, color: Colors.white),
                    SizedBox(width: 12),
                    Text(
                      'Open Group Chat',
                      style: TextStyle(
                        color: Colors.white,
                        fontWeight: FontWeight.w600,
                        fontSize: 16,
                      ),
                    ),
                  ],
                ),
              ),
            )
                .animate()
                .fadeIn(delay: 300.ms)
                .scale(begin: const Offset(0.9, 0.9)),
          ],
        ],
      ),
    );
  }

  Widget _buildStatItem(IconData icon, String value, String label) {
    return Column(
      children: [
        Icon(icon, color: AppColors.accent, size: 20),
        const SizedBox(height: 4),
        Text(
          value,
          style: const TextStyle(
            color: Colors.white,
            fontWeight: FontWeight.bold,
            fontSize: 14,
          ),
        ),
        Text(
          label,
          style: TextStyle(
            color: Colors.white.withOpacity(0.5),
            fontSize: 11,
          ),
        ),
      ],
    );
  }

  Widget _buildTabBar() {
    return Container(
      margin: const EdgeInsets.symmetric(horizontal: 16),
      padding: const EdgeInsets.all(4),
      decoration: BoxDecoration(
        color: AppColors.darkCard,
        borderRadius: BorderRadius.circular(14),
      ),
      child: TabBar(
        controller: _tabController,
        indicator: BoxDecoration(
          gradient: AppColors.primaryGradient,
          borderRadius: BorderRadius.circular(10),
        ),
        indicatorSize: TabBarIndicatorSize.tab,
        dividerColor: Colors.transparent,
        labelColor: Colors.white,
        unselectedLabelColor: Colors.white.withOpacity(0.5),
        labelStyle: const TextStyle(
          fontWeight: FontWeight.w600,
          fontSize: 14,
        ),
        tabs: const [
          Tab(text: 'Info'),
          Tab(text: 'Members'),
        ],
      ),
    );
  }

  Widget _buildInfoTab(Group group) {
    final canSeeInviteCode = group.userRole?.canManageMembers ?? false;

    return SingleChildScrollView(
      padding: const EdgeInsets.all(16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          _buildInfoSection('About', [
            _buildInfoRow(Icons.public_rounded, 'Visibility',
                group.isPublic ? 'Public' : 'Private'),
            if (group.proficiencyRange != 'All levels')
              _buildInfoRow(Icons.signal_cellular_alt_rounded, 'Level',
                  group.proficiencyRange),
            if (group.joinApproval != null)
              _buildInfoRow(Icons.how_to_reg_rounded, 'Join Approval',
                  group.joinApproval == 'auto' ? 'Automatic' : 'Required'),
            if (group.maxMembers != null)
              _buildInfoRow(
                  Icons.groups_rounded, 'Max Members', '${group.maxMembers}'),
          ]),
          const SizedBox(height: 20),
          _buildInfoSection('Your Status', [
            if (group.userRole != null)
              _buildInfoRow(
                  Icons.badge_rounded,
                  'Your Role',
                  group.userRole!.name[0].toUpperCase() +
                      group.userRole!.name.substring(1)),
            _buildInfoRow(Icons.calendar_today_rounded, 'Created',
                _formatDate(group.createdAt)),
          ]),

          // Group Activities Section
          const SizedBox(height: 20),
          _buildGroupActivitiesSection(group),

          // Invite Code Section (for admins/mods)
          if (canSeeInviteCode && group.inviteCode != null) ...[
            const SizedBox(height: 20),
            _buildInviteCodeSection(group),
          ],
        ],
      ),
    );
  }

  Widget _buildInviteCodeSection(Group group) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        const Text(
          'Invite Members',
          style: TextStyle(
            color: Colors.white,
            fontSize: 16,
            fontWeight: FontWeight.bold,
          ),
        ),
        const SizedBox(height: 12),
        Container(
          padding: const EdgeInsets.all(16),
          decoration: BoxDecoration(
            gradient: LinearGradient(
              colors: [
                AppColors.primary.withOpacity(0.1),
                AppColors.accent.withOpacity(0.05),
              ],
            ),
            borderRadius: BorderRadius.circular(16),
            border: Border.all(color: AppColors.primary.withOpacity(0.2)),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Row(
                children: [
                  Icon(
                    Icons.vpn_key_rounded,
                    color: AppColors.primary,
                    size: 20,
                  ),
                  const SizedBox(width: 10),
                  Text(
                    'Invite Code',
                    style: TextStyle(
                      color: Colors.white.withOpacity(0.7),
                      fontSize: 13,
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 12),
              Row(
                children: [
                  Expanded(
                    child: Container(
                      padding: const EdgeInsets.symmetric(
                        horizontal: 16,
                        vertical: 12,
                      ),
                      decoration: BoxDecoration(
                        color: AppColors.darkBackground,
                        borderRadius: BorderRadius.circular(10),
                      ),
                      child: Text(
                        group.inviteCode!,
                        style: const TextStyle(
                          color: Colors.white,
                          fontFamily: 'monospace',
                          fontSize: 16,
                          fontWeight: FontWeight.bold,
                          letterSpacing: 2,
                        ),
                      ),
                    ),
                  ),
                  const SizedBox(width: 10),
                  _buildCopyButton(group.inviteCode!),
                ],
              ),
              const SizedBox(height: 12),
              Text(
                'Share this code with people you want to invite',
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

  Widget _buildCopyButton(String code) {
    return GestureDetector(
      onTap: () {
        Clipboard.setData(ClipboardData(text: code));
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: const Text('Invite code copied!'),
            backgroundColor: AppColors.success,
            behavior: SnackBarBehavior.floating,
          ),
        );
      },
      child: Container(
        padding: const EdgeInsets.all(12),
        decoration: BoxDecoration(
          color: AppColors.primary.withOpacity(0.2),
          borderRadius: BorderRadius.circular(10),
        ),
        child: Icon(
          Icons.copy_rounded,
          color: AppColors.primary,
          size: 20,
        ),
      ),
    );
  }

  Widget _buildGroupActivitiesSection(Group group) {
    final canCreate = group.userRole != null;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        const Text(
          'Group Activities',
          style: TextStyle(
            color: Colors.white,
            fontSize: 16,
            fontWeight: FontWeight.bold,
          ),
        ),
        const SizedBox(height: 12),
        Row(
          children: [
            Expanded(
              child: _buildActivityButton(
                icon: Icons.poll_rounded,
                label: 'Polls',
                color: AppColors.primary,
                onTap: () => Navigator.push(
                  context,
                  MaterialPageRoute(
                    builder: (context) => GroupPollsScreen(
                      groupId: group.id,
                      groupName: group.name,
                      canCreatePoll: canCreate,
                    ),
                  ),
                ),
              ),
            ),
            const SizedBox(width: 12),
            Expanded(
              child: _buildActivityButton(
                icon: Icons.event_rounded,
                label: 'Events',
                color: AppColors.accent,
                onTap: () => Navigator.push(
                  context,
                  MaterialPageRoute(
                    builder: (context) => GroupEventsScreen(
                      groupId: group.id,
                      groupName: group.name,
                      canCreateEvent: canCreate,
                    ),
                  ),
                ),
              ),
            ),
          ],
        ),
      ],
    );
  }

  Widget _buildActivityButton({
    required IconData icon,
    required String label,
    required Color color,
    required VoidCallback onTap,
  }) {
    return GestureDetector(
      onTap: onTap,
      child: Container(
        padding: const EdgeInsets.symmetric(vertical: 16),
        decoration: BoxDecoration(
          color: color.withOpacity(0.1),
          borderRadius: BorderRadius.circular(16),
          border: Border.all(color: color.withOpacity(0.3)),
        ),
        child: Column(
          children: [
            Icon(icon, color: color, size: 32),
            const SizedBox(height: 8),
            Text(
              label,
              style: TextStyle(
                color: color,
                fontWeight: FontWeight.w600,
                fontSize: 14,
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildInfoSection(String title, List<Widget> children) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          title,
          style: const TextStyle(
            color: Colors.white,
            fontSize: 16,
            fontWeight: FontWeight.bold,
          ),
        ),
        const SizedBox(height: 12),
        Container(
          decoration: BoxDecoration(
            color: AppColors.darkCard,
            borderRadius: BorderRadius.circular(16),
            border: Border.all(color: Colors.white.withOpacity(0.05)),
          ),
          child: Column(children: children),
        ),
      ],
    );
  }

  Widget _buildInfoRow(IconData icon, String label, String value) {
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 14),
      child: Row(
        children: [
          Icon(icon, color: AppColors.accent, size: 20),
          const SizedBox(width: 12),
          Text(
            label,
            style: TextStyle(
              color: Colors.white.withOpacity(0.6),
              fontSize: 14,
            ),
          ),
          const Spacer(),
          Text(
            value,
            style: const TextStyle(
              color: Colors.white,
              fontWeight: FontWeight.w500,
              fontSize: 14,
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildMembersTab(Group group) {
    return BlocBuilder<GroupBloc, GroupState>(
      builder: (context, state) {
        final bloc = context.read<GroupBloc>();
        final cachedMembers = bloc.getCachedMembers(group.id);

        // If we have members loaded for this group, show them
        if (state is GroupMembersLoaded && state.groupId == group.id) {
          return _buildMembersList(state.members);
        }

        // Show cached members if available (even during other states)
        if (cachedMembers != null && cachedMembers.isNotEmpty) {
          return _buildMembersList(cachedMembers);
        }

        // If currently loading members for this group, show loading
        if (state is GroupMembersLoading && state.groupId == group.id) {
          return _buildMembersLoading();
        }

        // Need to load members - trigger only once via postFrameCallback
        WidgetsBinding.instance.addPostFrameCallback((_) {
          // Check again to avoid duplicate calls
          final currentCached = bloc.getCachedMembers(group.id);
          if (currentCached == null || currentCached.isEmpty) {
            bloc.add(LoadGroupMembers(groupId: group.id));
          }
        });
        return _buildMembersLoading();
      },
    );
  }

  Widget _buildMembersLoading() {
    return ListView.builder(
      padding: const EdgeInsets.all(16),
      itemCount: 5,
      itemBuilder: (context, index) {
        return Container(
          height: 60,
          margin: const EdgeInsets.only(bottom: 12),
          decoration: BoxDecoration(
            color: AppColors.darkCard.withOpacity(0.5),
            borderRadius: BorderRadius.circular(12),
          ),
        )
            .animate(onPlay: (c) => c.repeat())
            .shimmer(duration: 1500.ms, color: Colors.white.withOpacity(0.1));
      },
    );
  }

  Widget _buildMembersList(List<GroupMember> members) {
    if (members.isEmpty) {
      return Center(
        child: Text(
          'No members found',
          style: TextStyle(color: Colors.white.withOpacity(0.5)),
        ),
      );
    }

    return ListView.builder(
      padding: const EdgeInsets.all(16),
      itemCount: members.length,
      itemBuilder: (context, index) {
        final member = members[index];
        return _buildMemberItem(member, _cachedGroup)
            .animate(delay: (30 * index).ms)
            .fadeIn()
            .slideX(begin: 0.05);
      },
    );
  }

  Widget _buildMemberItem(GroupMember member, Group? group) {
    final currentUserRole = group?.userRole;
    final canManage = currentUserRole == GroupRole.creator ||
        currentUserRole == GroupRole.admin ||
        currentUserRole == GroupRole.moderator;
    final isCurrentUser = member.user.id == _getCurrentUserId();
    final canManageThisMember = canManage &&
        !isCurrentUser &&
        member.role != GroupRole.creator &&
        (currentUserRole == GroupRole.creator ||
            (currentUserRole == GroupRole.admin &&
                member.role != GroupRole.admin));

    return GestureDetector(
      onLongPress: canManageThisMember && group != null
          ? () => _showMemberActionsSheet(member, group)
          : null,
      child: Container(
        margin: const EdgeInsets.only(bottom: 10),
        padding: const EdgeInsets.all(12),
        decoration: BoxDecoration(
          color: AppColors.darkCard,
          borderRadius: BorderRadius.circular(14),
          border: Border.all(color: Colors.white.withOpacity(0.05)),
        ),
        child: Row(
          children: [
            // Avatar
            CircleAvatar(
              radius: 22,
              backgroundColor: AppColors.primary.withOpacity(0.2),
              backgroundImage: member.user.profilePictureUrl.isNotEmpty
                  ? NetworkImage(member.user.profilePictureUrl)
                  : null,
              child: member.user.profilePictureUrl.isEmpty
                  ? Text(
                      member.user.username.isNotEmpty
                          ? member.user.username[0].toUpperCase()
                          : '?',
                      style: TextStyle(
                        color: AppColors.primary,
                        fontWeight: FontWeight.bold,
                      ),
                    )
                  : null,
            ),
            const SizedBox(width: 12),

            // User info
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    children: [
                      Flexible(
                        child: Text(
                          member.user.username,
                          style: const TextStyle(
                            color: Colors.white,
                            fontWeight: FontWeight.w600,
                          ),
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                      if (isCurrentUser) ...[
                        const SizedBox(width: 6),
                        Text(
                          '(You)',
                          style: TextStyle(
                            color: AppColors.accent,
                            fontSize: 12,
                            fontWeight: FontWeight.w500,
                          ),
                        ),
                      ],
                    ],
                  ),
                  Text(
                    'Joined ${_formatDate(member.joinedAt)}',
                    style: TextStyle(
                      color: Colors.white.withOpacity(0.5),
                      fontSize: 12,
                    ),
                  ),
                ],
              ),
            ),

            // Role badge
            _buildMemberRoleBadge(member.role),

            // Actions menu for admins
            if (canManageThisMember && group != null) ...[
              const SizedBox(width: 8),
              GestureDetector(
                onTap: () => _showMemberActionsSheet(member, group),
                child: Container(
                  padding: const EdgeInsets.all(6),
                  decoration: BoxDecoration(
                    color: Colors.white.withOpacity(0.05),
                    borderRadius: BorderRadius.circular(8),
                  ),
                  child: Icon(
                    Icons.more_vert_rounded,
                    color: Colors.white.withOpacity(0.5),
                    size: 18,
                  ),
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }

  String? _getCurrentUserId() {
    // Get from auth bloc or stored user
    // For now, we'll get it from the cached group's members
    return null; // Will be implemented with proper auth
  }

  void _showMemberActionsSheet(GroupMember member, Group group) {
    showModalBottomSheet(
      context: context,
      backgroundColor: Colors.transparent,
      builder: (context) => Container(
        decoration: BoxDecoration(
          color: AppColors.darkCard,
          borderRadius: const BorderRadius.vertical(top: Radius.circular(24)),
        ),
        padding: const EdgeInsets.all(20),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            // Handle bar
            Container(
              width: 40,
              height: 4,
              decoration: BoxDecoration(
                color: Colors.white.withOpacity(0.2),
                borderRadius: BorderRadius.circular(2),
              ),
            ),
            const SizedBox(height: 20),

            // Member info header
            Row(
              children: [
                CircleAvatar(
                  radius: 24,
                  backgroundColor: AppColors.primary.withOpacity(0.2),
                  backgroundImage: member.user.profilePictureUrl.isNotEmpty
                      ? NetworkImage(member.user.profilePictureUrl)
                      : null,
                  child: member.user.profilePictureUrl.isEmpty
                      ? Text(
                          member.user.username.isNotEmpty
                              ? member.user.username[0].toUpperCase()
                              : '?',
                          style: TextStyle(
                            color: AppColors.primary,
                            fontWeight: FontWeight.bold,
                          ),
                        )
                      : null,
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        member.user.username,
                        style: const TextStyle(
                          color: Colors.white,
                          fontSize: 16,
                          fontWeight: FontWeight.bold,
                        ),
                      ),
                      _buildMemberRoleBadge(member.role),
                    ],
                  ),
                ),
              ],
            ),
            const SizedBox(height: 24),

            // Change Role option
            _buildActionItem(
              icon: Icons.admin_panel_settings_rounded,
              label: 'Change Role',
              color: AppColors.accent,
              onTap: () {
                Navigator.pop(context);
                _showChangeRoleDialog(member, group);
              },
            ),
            const SizedBox(height: 12),

            // Kick member option
            _buildActionItem(
              icon: Icons.person_remove_rounded,
              label: 'Remove from Group',
              color: AppColors.error,
              onTap: () {
                Navigator.pop(context);
                _showKickConfirmDialog(member, group);
              },
            ),
            const SizedBox(height: 20),
          ],
        ),
      ),
    );
  }

  Widget _buildActionItem({
    required IconData icon,
    required String label,
    required Color color,
    required VoidCallback onTap,
  }) {
    return GestureDetector(
      onTap: onTap,
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 14),
        decoration: BoxDecoration(
          color: color.withOpacity(0.1),
          borderRadius: BorderRadius.circular(12),
          border: Border.all(color: color.withOpacity(0.2)),
        ),
        child: Row(
          children: [
            Icon(icon, color: color, size: 22),
            const SizedBox(width: 12),
            Text(
              label,
              style: TextStyle(
                color: color,
                fontWeight: FontWeight.w600,
                fontSize: 15,
              ),
            ),
            const Spacer(),
            Icon(Icons.chevron_right_rounded, color: color.withOpacity(0.5)),
          ],
        ),
      ),
    );
  }

  void _showChangeRoleDialog(GroupMember member, Group group) {
    final currentUserRole = group.userRole;

    showDialog(
      context: context,
      builder: (context) => AlertDialog(
        backgroundColor: AppColors.darkCard,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(20),
        ),
        title: const Text(
          'Change Role',
          style: TextStyle(color: Colors.white),
        ),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(
              'Select a new role for ${member.user.username}',
              style: TextStyle(color: Colors.white.withOpacity(0.7)),
            ),
            const SizedBox(height: 20),

            // Role options
            if (currentUserRole == GroupRole.creator)
              _buildRoleOption(
                role: GroupRole.admin,
                currentRole: member.role,
                member: member,
                group: group,
              ),
            _buildRoleOption(
              role: GroupRole.moderator,
              currentRole: member.role,
              member: member,
              group: group,
            ),
            _buildRoleOption(
              role: GroupRole.member,
              currentRole: member.role,
              member: member,
              group: group,
            ),
          ],
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context),
            child: Text(
              'Cancel',
              style: TextStyle(color: Colors.white.withOpacity(0.5)),
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildRoleOption({
    required GroupRole role,
    required GroupRole currentRole,
    required GroupMember member,
    required Group group,
  }) {
    final isSelected = role == currentRole;
    Color roleColor;

    switch (role) {
      case GroupRole.admin:
        roleColor = AppColors.primary;
        break;
      case GroupRole.moderator:
        roleColor = AppColors.accent;
        break;
      case GroupRole.member:
        roleColor = Colors.white.withOpacity(0.5);
        break;
      default:
        roleColor = Colors.white.withOpacity(0.5);
    }

    return GestureDetector(
      onTap: isSelected
          ? null
          : () {
              Navigator.pop(context);
              _changeRole(member, group, role);
            },
      child: Container(
        margin: const EdgeInsets.only(bottom: 8),
        padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
        decoration: BoxDecoration(
          color: isSelected ? roleColor.withOpacity(0.2) : Colors.transparent,
          borderRadius: BorderRadius.circular(12),
          border: Border.all(
            color: isSelected ? roleColor : Colors.white.withOpacity(0.1),
          ),
        ),
        child: Row(
          children: [
            Icon(
              isSelected ? Icons.check_circle_rounded : Icons.circle_outlined,
              color: roleColor,
              size: 20,
            ),
            const SizedBox(width: 12),
            Text(
              role.name[0].toUpperCase() + role.name.substring(1),
              style: TextStyle(
                color: isSelected ? roleColor : Colors.white,
                fontWeight: isSelected ? FontWeight.bold : FontWeight.normal,
              ),
            ),
            if (isSelected) ...[
              const Spacer(),
              Text(
                'Current',
                style: TextStyle(
                  color: roleColor.withOpacity(0.7),
                  fontSize: 12,
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }

  void _changeRole(GroupMember member, Group group, GroupRole newRole) {
    context.read<GroupBloc>().add(UpdateMemberRole(
          groupId: group.id,
          userId: member.user.id,
          role: newRole.name,
        ));

    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(
        content:
            Text('Changed ${member.user.username}\'s role to ${newRole.name}'),
        backgroundColor: AppColors.success,
      ),
    );

    // Refresh members list
    Future.delayed(const Duration(milliseconds: 500), () {
      context.read<GroupBloc>().add(LoadGroupMembers(groupId: group.id));
    });
  }

  void _showKickConfirmDialog(GroupMember member, Group group) {
    showDialog(
      context: context,
      builder: (context) => AlertDialog(
        backgroundColor: AppColors.darkCard,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(20),
        ),
        title: const Text(
          'Remove Member?',
          style: TextStyle(color: Colors.white),
        ),
        content: Text(
          'Are you sure you want to remove ${member.user.username} from the group?',
          style: TextStyle(color: Colors.white.withOpacity(0.7)),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context),
            child: Text(
              'Cancel',
              style: TextStyle(color: Colors.white.withOpacity(0.5)),
            ),
          ),
          TextButton(
            onPressed: () {
              Navigator.pop(context);
              _kickMember(member, group);
            },
            child: Text(
              'Remove',
              style: TextStyle(color: AppColors.error),
            ),
          ),
        ],
      ),
    );
  }

  void _kickMember(GroupMember member, Group group) {
    context.read<GroupBloc>().add(RemoveGroupMember(
          groupId: group.id,
          userId: member.user.id,
        ));

    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(
        content:
            Text('${member.user.username} has been removed from the group'),
        backgroundColor: AppColors.success,
      ),
    );

    // Refresh members list
    Future.delayed(const Duration(milliseconds: 500), () {
      context.read<GroupBloc>().add(LoadGroupMembers(groupId: group.id));
    });
  }

  Widget _buildMemberRoleBadge(GroupRole role) {
    Color badgeColor;

    switch (role) {
      case GroupRole.creator:
        badgeColor = AppColors.warning;
        break;
      case GroupRole.admin:
        badgeColor = AppColors.primary;
        break;
      case GroupRole.moderator:
        badgeColor = AppColors.accent;
        break;
      case GroupRole.member:
        badgeColor = Colors.white.withOpacity(0.3);
        break;
    }

    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 4),
      decoration: BoxDecoration(
        color: badgeColor.withOpacity(0.15),
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: badgeColor.withOpacity(0.3)),
      ),
      child: Text(
        role.name[0].toUpperCase() + role.name.substring(1),
        style: TextStyle(
          color: badgeColor,
          fontSize: 11,
          fontWeight: FontWeight.w600,
        ),
      ),
    );
  }

  String _formatDate(DateTime date) {
    final now = DateTime.now();
    final diff = now.difference(date);

    if (diff.inDays == 0) return 'Today';
    if (diff.inDays == 1) return 'Yesterday';
    if (diff.inDays < 7) return '${diff.inDays} days ago';
    if (diff.inDays < 30) return '${(diff.inDays / 7).floor()} weeks ago';
    if (diff.inDays < 365) return '${(diff.inDays / 30).floor()} months ago';
    return '${(diff.inDays / 365).floor()} years ago';
  }
}
