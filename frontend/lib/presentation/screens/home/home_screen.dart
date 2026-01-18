import 'dart:ui';
import 'package:flutter/material.dart' hide ConnectionState;
import 'package:flutter_bloc/flutter_bloc.dart';
import '../../../core/theme/app_theme.dart';
import '../../../data/repositories/chat_repository.dart';
import '../../../data/repositories/connection_repository.dart';
import '../../../data/services/websocket_service.dart';
import '../../../domain/repositories/i_chat_repository.dart';
import '../../../domain/repositories/i_connection_repository.dart';
import '../../../main.dart' show NavigationService;
import '../../bloc/auth/bloc.dart';
import '../../bloc/chat/bloc.dart';
import 'tabs/chats_tab.dart';
import 'tabs/discover_tab.dart';
import 'tabs/groups_tab.dart';
import 'tabs/connections_tab.dart';
import 'tabs/profile_tab.dart';

/// HomeScreen - Main navigation hub for the app
///
/// This is the refactored version with tabs extracted to separate files:
/// - [ChatsTab] - Messaging UI with real-time updates
/// - [DiscoverTab] - Find language partners and groups
/// - [ConnectionsTab] - Friends and pending requests
/// - [ProfileTab] - User profile and settings
class HomeScreen extends StatefulWidget {
  const HomeScreen({super.key});

  @override
  State<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends State<HomeScreen> {
  int _currentIndex = 0;
  late WebSocketService _webSocketService;
  final GlobalKey<ConnectionsTabState> _connectionsTabKey = GlobalKey();

  @override
  void initState() {
    super.initState();
    _webSocketService =
        RepositoryProvider.of<WebSocketService>(context, listen: false);
    _initializeScreen();

    // Set up navigation service callback for notification taps
    NavigationService().onNavigateToConnectionRequests =
        _navigateToPendingRequests;
  }

  /// Navigate to the Pending tab in Connections
  void _navigateToPendingRequests() {
    setState(() {
      _currentIndex = 3; // Connections/Friends tab index (was 2, now 3)
    });
    // Wait for the widget to build, then switch to Pending tab
    WidgetsBinding.instance.addPostFrameCallback((_) {
      _connectionsTabKey.currentState?.switchToPendingTab();
    });
  }

  Future<void> _initializeScreen() async {
    // Set current user ID for repositories that need it (caching)
    final currentUserId = context.read<AuthBloc>().state.user?.id;
    if (currentUserId != null) {
      // Set for ChatRepository (reactions caching)
      final chatRepo = context.read<IChatRepository>();
      if (chatRepo is ChatRepository) {
        chatRepo.setCurrentUserId(currentUserId);
      }
      // Set for ConnectionRepository (connections caching)
      final connRepo = context.read<IConnectionRepository>();
      if (connRepo is ConnectionRepository) {
        connRepo.setCurrentUserId(currentUserId);
      }
      // Set for WebSocketService (notification filtering)
      _webSocketService.setCurrentUserId(currentUserId);
    }

    // Connect WebSocket
    try {
      await _webSocketService.connect();
      debugPrint('✅ WebSocket connected from home screen');
    } catch (e) {
      debugPrint('❌ Failed to connect WebSocket: $e');
    }

    // Load initial data
    context.read<ChatBloc>().add(const LoadChats());
  }

  @override
  void dispose() {
    _webSocketService.disconnect();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      resizeToAvoidBottomInset: true,
      body: Stack(
        children: [
          // Ambient nebula background
          _buildNebulaBackground(),
          // Main content
          IndexedStack(
            index: _currentIndex,
            children: [
              const ChatsTab(),
              const DiscoverTab(),
              const GroupsTab(),
              ConnectionsTab(key: _connectionsTabKey),
              const ProfileTab(),
            ],
          ),
        ],
      ),
      bottomNavigationBar: _buildGlassBottomNav(),
    );
  }

  /// Creates the ambient nebula background with animated gradients
  Widget _buildNebulaBackground() {
    return Positioned.fill(
      child: Container(
        decoration: BoxDecoration(
          gradient: RadialGradient(
            center: Alignment(-0.8 + (_currentIndex * 0.4), -0.6),
            radius: 1.8,
            colors: [
              _getTabAccentColor().withOpacity(0.15),
              AppColors.darkBackground.withOpacity(0.95),
              AppColors.darkBackground,
            ],
          ),
        ),
        child: BackdropFilter(
          filter: ImageFilter.blur(sigmaX: 60, sigmaY: 60),
          child: Container(color: Colors.transparent),
        ),
      ),
    );
  }

  /// Returns accent color based on current tab
  Color _getTabAccentColor() {
    switch (_currentIndex) {
      case 0:
        return AppColors.primary;
      case 1:
        return AppColors.accent;
      case 2:
        return const Color(0xFF10B981); // Green for Groups
      case 3:
        return const Color(0xFFEC4899); // Pink for Friends
      case 4:
        return const Color(0xFF8B5CF6); // Purple for Profile
      default:
        return AppColors.primary;
    }
  }

  Widget _buildGlassBottomNav() {
    return BlocBuilder<ChatBloc, ChatState>(
      builder: (context, chatState) {
        // Calculate total unread count from all chats
        int totalUnread = 0;
        if (chatState is ChatsLoaded) {
          for (final chat in chatState.chats) {
            totalUnread += chat.unreadCount;
          }
        } else if (chatState.chats.isNotEmpty) {
          for (final chat in chatState.chats) {
            totalUnread += chat.unreadCount;
          }
        }

        return ClipRRect(
          child: BackdropFilter(
            filter: ImageFilter.blur(sigmaX: 20, sigmaY: 20),
            child: Container(
              decoration: BoxDecoration(
                color: AppColors.darkSurface.withOpacity(0.8),
                border: Border(
                  top: BorderSide(
                    color: Colors.white.withOpacity(0.08),
                    width: 1,
                  ),
                ),
                boxShadow: [
                  BoxShadow(
                    color: Colors.black.withOpacity(0.4),
                    blurRadius: 30,
                    offset: const Offset(0, -10),
                  ),
                ],
              ),
              child: SafeArea(
                child: Padding(
                  padding:
                      const EdgeInsets.symmetric(horizontal: 4, vertical: 4),
                  child: Row(
                    mainAxisAlignment: MainAxisAlignment.spaceAround,
                    children: [
                      _buildGlassNavItem(0, Icons.chat_bubble_rounded, 'Chats',
                          badge: totalUnread > 0 ? totalUnread : null),
                      _buildGlassNavItem(1, Icons.explore_rounded, 'Discover'),
                      _buildGlassNavItem(2, Icons.groups_rounded, 'Groups'),
                      _buildGlassNavItem(3, Icons.people_rounded, 'Friends'),
                      _buildGlassNavItem(4, Icons.person_rounded, 'Profile'),
                    ],
                  ),
                ),
              ),
            ),
          ),
        );
      },
    );
  }

  Widget _buildGlassNavItem(int index, IconData icon, String label,
      {int? badge}) {
    final isSelected = _currentIndex == index;
    final accentColor = _getTabAccentColor();

    return GestureDetector(
      onTap: () {
        final previousIndex = _currentIndex;
        setState(() => _currentIndex = index);
        // Refresh chats when switching to Messages tab
        if (index == 0 && previousIndex != 0) {
          context.read<ChatBloc>().add(const RefreshChats());
        }
      },
      child: AnimatedContainer(
        duration: const Duration(milliseconds: 250),
        curve: Curves.easeOutCubic,
        padding: EdgeInsets.symmetric(
          horizontal: isSelected ? 14 : 10,
          vertical: 6,
        ),
        decoration: BoxDecoration(
          gradient: isSelected
              ? LinearGradient(
                  colors: [
                    accentColor.withOpacity(0.3),
                    accentColor.withOpacity(0.15),
                  ],
                  begin: Alignment.topLeft,
                  end: Alignment.bottomRight,
                )
              : null,
          borderRadius: BorderRadius.circular(20),
          border: isSelected
              ? Border.all(
                  color: accentColor.withOpacity(0.4),
                  width: 1,
                )
              : null,
          boxShadow: isSelected
              ? [
                  BoxShadow(
                    color: accentColor.withOpacity(0.2),
                    blurRadius: 12,
                    spreadRadius: 0,
                  ),
                ]
              : null,
        ),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Stack(
              clipBehavior: Clip.none,
              children: [
                AnimatedContainer(
                  duration: const Duration(milliseconds: 200),
                  padding: const EdgeInsets.all(1),
                  child: Icon(
                    icon,
                    color: isSelected ? accentColor : AppColors.neutral400,
                    size: isSelected ? 22 : 20,
                  ),
                ),
                if (badge != null && badge > 0)
                  Positioned(
                    right: -8,
                    top: -6,
                    child: Container(
                      padding: const EdgeInsets.symmetric(
                        horizontal: 6,
                        vertical: 2,
                      ),
                      decoration: BoxDecoration(
                        gradient: const LinearGradient(
                          colors: [Color(0xFFFF6B6B), Color(0xFFFF8E8E)],
                        ),
                        borderRadius: BorderRadius.circular(10),
                        boxShadow: [
                          BoxShadow(
                            color: AppColors.secondary.withOpacity(0.4),
                            blurRadius: 8,
                            spreadRadius: 0,
                          ),
                        ],
                      ),
                      child: Text(
                        badge > 99 ? '99+' : badge.toString(),
                        style: const TextStyle(
                          color: Colors.white,
                          fontSize: 10,
                          fontWeight: FontWeight.bold,
                        ),
                      ),
                    ),
                  ),
              ],
            ),
            AnimatedSize(
              duration: const Duration(milliseconds: 200),
              child: isSelected
                  ? Padding(
                      padding: const EdgeInsets.only(left: 10),
                      child: Text(
                        label,
                        style: TextStyle(
                          color: accentColor,
                          fontWeight: FontWeight.w700,
                          fontSize: 14,
                          letterSpacing: 0.3,
                        ),
                      ),
                    )
                  : const SizedBox.shrink(),
            ),
          ],
        ),
      ),
    );
  }
}
