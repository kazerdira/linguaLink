import 'dart:ui';
import 'package:flutter/material.dart' hide ConnectionState;
import 'package:flutter_animate/flutter_animate.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import '../../../../core/theme/app_theme.dart';
import '../../../../core/widgets/app_widgets.dart';
import '../../../../core/utils/language_utils.dart';
import '../../../../data/repositories/connection_repository.dart';
import '../../../../domain/entities/connection.dart';
import '../../../../domain/entities/connection_request.dart';
import '../../../../domain/repositories/i_connection_repository.dart';
import '../../../bloc/auth/bloc.dart';
import '../../../bloc/connection/bloc.dart';
import '../../chat/chat_screen.dart';
import '../widgets/connection_request_item.dart';

/// Connections Tab - Nebula Glass friends and requests UI
class ConnectionsTab extends StatefulWidget {
  const ConnectionsTab({super.key});

  @override
  State<ConnectionsTab> createState() => ConnectionsTabState();
}

class ConnectionsTabState extends State<ConnectionsTab>
    with SingleTickerProviderStateMixin {
  late TabController _tabController;
  final TextEditingController _searchController = TextEditingController();
  String _searchQuery = '';

  // Cache last known data to avoid flickering during state transitions
  List<ConnectionRequest> _cachedRequests = [];
  List<Connection> _cachedConnections = [];

  @override
  void initState() {
    super.initState();
    _tabController = TabController(length: 2, vsync: this);

    // Ensure currentUserId is set BEFORE loading connections (fixes caching)
    final currentUserId = context.read<AuthBloc>().state.user?.id;
    if (currentUserId != null) {
      final connRepo = context.read<IConnectionRepository>();
      if (connRepo is ConnectionRepository) {
        connRepo.setCurrentUserId(currentUserId);
      }
    }

    // Load connections when tab opens
    context
        .read<ConnectionBloc>()
        .add(const LoadConnections(status: 'accepted'));
  }

  /// Switch to the Pending tab (index 1)
  void switchToPendingTab() {
    _tabController.animateTo(1);
    // Also load the pending requests
    context.read<ConnectionBloc>().add(const LoadConnectionRequests());
  }

  @override
  void dispose() {
    _tabController.dispose();
    _searchController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return BlocListener<ConnectionBloc, ConnectionState>(
      listener: (context, state) {
        // Handle real-time connection changes from WebSocket
        if (state is ConnectionAcceptedByOther) {
          ScaffoldMessenger.of(context).showSnackBar(
            SnackBar(
              content: const Text('Someone accepted your friend request!'),
              backgroundColor: AppColors.success,
              behavior: SnackBarBehavior.floating,
              shape: RoundedRectangleBorder(
                  borderRadius: BorderRadius.circular(12)),
            ),
          );
        } else if (state is ConnectionRemovedByOther) {
          ScaffoldMessenger.of(context).showSnackBar(
            SnackBar(
              content: const Text('A connection was removed'),
              backgroundColor: AppColors.warning,
              behavior: SnackBarBehavior.floating,
              shape: RoundedRectangleBorder(
                  borderRadius: BorderRadius.circular(12)),
            ),
          );
        } else if (state is BlockedByOther) {
          ScaffoldMessenger.of(context).showSnackBar(
            SnackBar(
              content: const Text('You have been blocked by a user'),
              backgroundColor: AppColors.error,
              behavior: SnackBarBehavior.floating,
              shape: RoundedRectangleBorder(
                  borderRadius: BorderRadius.circular(12)),
            ),
          );
        } else if (state is UnblockedByOther) {
          ScaffoldMessenger.of(context).showSnackBar(
            SnackBar(
              content: const Text('You have been unblocked by a user'),
              backgroundColor: AppColors.success,
              behavior: SnackBarBehavior.floating,
              shape: RoundedRectangleBorder(
                  borderRadius: BorderRadius.circular(12)),
            ),
          );
        } else if (state is ConnectionRequestAccepted) {
          ScaffoldMessenger.of(context).showSnackBar(
            SnackBar(
              content: const Text('Friend request accepted!'),
              backgroundColor: AppColors.success,
              behavior: SnackBarBehavior.floating,
              shape: RoundedRectangleBorder(
                  borderRadius: BorderRadius.circular(12)),
            ),
          );
          // Reload connections to show new friend (silent refresh)
          context
              .read<ConnectionBloc>()
              .add(const LoadConnections(status: 'accepted', silent: true));
        } else if (state is ConnectionRequestRejected) {
          ScaffoldMessenger.of(context).showSnackBar(
            SnackBar(
              content: const Text('Friend request declined'),
              backgroundColor: AppColors.warning,
              behavior: SnackBarBehavior.floating,
              shape: RoundedRectangleBorder(
                  borderRadius: BorderRadius.circular(12)),
            ),
          );
        } else if (state is UserBlocked ||
            state is UserUnblocked ||
            state is ConnectionRemoved) {
          // Reload connections after local actions (silent refresh)
          context
              .read<ConnectionBloc>()
              .add(const LoadConnections(status: 'accepted', silent: true));
        } else if (state is ConnectionError) {
          // Show error message to user
          String errorMessage = state.message;
          // Make error messages user-friendly
          if (errorMessage.contains('Cannot interact')) {
            errorMessage = 'Cannot interact with this user (blocked)';
          } else if (errorMessage.contains('not found')) {
            errorMessage =
                'Request not found - it may have been handled already';
          }
          ScaffoldMessenger.of(context).showSnackBar(
            SnackBar(
              content: Text(errorMessage),
              backgroundColor: AppColors.error,
              behavior: SnackBarBehavior.floating,
              shape: RoundedRectangleBorder(
                  borderRadius: BorderRadius.circular(12)),
            ),
          );
          // Reload pending requests to get fresh state
          context.read<ConnectionBloc>().add(const LoadConnectionRequests());
        }
      },
      child: SafeArea(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            // Nebula Glass Header
            _buildNebulaHeader(context),

            // Glass Search Bar
            _buildGlassSearchBar(),

            const SizedBox(height: 16),

            // Glass Tab bar for Friends/Pending
            _buildGlassTabBar(),

            const SizedBox(height: 16),

            // Content
            Expanded(
              child: TabBarView(
                controller: _tabController,
                children: [
                  _buildConnectionsList(isPending: false),
                  _buildConnectionsList(isPending: true),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildNebulaHeader(BuildContext context) {
    return ClipRRect(
      child: BackdropFilter(
        filter: ImageFilter.blur(sigmaX: 10, sigmaY: 10),
        child: Container(
          padding: const EdgeInsets.fromLTRB(8, 12, 8, 10),
          decoration: BoxDecoration(
            gradient: LinearGradient(
              begin: Alignment.topLeft,
              end: Alignment.bottomRight,
              colors: [
                const Color(0xFFEC4899).withOpacity(0.05),
                Colors.transparent,
              ],
            ),
          ),
          child: Row(
            children: [
              Expanded(
                child: Row(
                  children: [
                    Container(
                      padding: const EdgeInsets.all(10),
                      decoration: BoxDecoration(
                        gradient: const LinearGradient(
                          colors: [Color(0xFFEC4899), Color(0xFF8B5CF6)],
                        ),
                        borderRadius: BorderRadius.circular(14),
                        boxShadow: [
                          BoxShadow(
                            color: const Color(0xFFEC4899).withOpacity(0.3),
                            blurRadius: 12,
                            offset: const Offset(0, 4),
                          ),
                        ],
                      ),
                      child: const Icon(
                        Icons.people_alt_rounded,
                        color: Colors.white,
                        size: 24,
                      ),
                    ),
                    const SizedBox(width: 14),
                    Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        ShaderMask(
                          shaderCallback: (bounds) => const LinearGradient(
                            colors: [Colors.white, Color(0xFFEC4899)],
                          ).createShader(bounds),
                          child: Text(
                            'Connections',
                            style: Theme.of(context)
                                .textTheme
                                .headlineSmall
                                ?.copyWith(
                                  color: Colors.white,
                                  fontWeight: FontWeight.bold,
                                ),
                          ),
                        ),
                        const SizedBox(height: 2),
                        BlocBuilder<ConnectionBloc, ConnectionState>(
                          builder: (context, state) {
                            final count =
                                state is ConnectionsLoaded ? state.total : 0;
                            return Row(
                              children: [
                                Container(
                                  width: 8,
                                  height: 8,
                                  decoration: BoxDecoration(
                                    gradient: const LinearGradient(
                                      colors: [
                                        Color(0xFFEC4899),
                                        Color(0xFF8B5CF6)
                                      ],
                                    ),
                                    shape: BoxShape.circle,
                                    boxShadow: [
                                      BoxShadow(
                                        color: const Color(0xFFEC4899)
                                            .withOpacity(0.5),
                                        blurRadius: 6,
                                        spreadRadius: 1,
                                      ),
                                    ],
                                  ),
                                ),
                                const SizedBox(width: 8),
                                Text(
                                  '$count language partners',
                                  style: TextStyle(
                                    color: Colors.white.withOpacity(0.6),
                                    fontSize: 13,
                                    letterSpacing: 0.2,
                                  ),
                                ),
                              ],
                            );
                          },
                        ),
                      ],
                    ),
                  ],
                ),
              ),
              // Glass Refresh button
              _buildGlassRefreshButton(),
            ],
          ),
        ),
      ),
    ).animate().fadeIn(duration: 500.ms);
  }

  Widget _buildGlassRefreshButton() {
    return ClipRRect(
      borderRadius: BorderRadius.circular(12),
      child: BackdropFilter(
        filter: ImageFilter.blur(sigmaX: 5, sigmaY: 5),
        child: Container(
          decoration: BoxDecoration(
            gradient: LinearGradient(
              colors: [
                Colors.white.withOpacity(0.1),
                Colors.white.withOpacity(0.05),
              ],
            ),
            borderRadius: BorderRadius.circular(12),
            border: Border.all(color: Colors.white.withOpacity(0.08)),
          ),
          child: IconButton(
            onPressed: () {
              final status = _tabController.index == 0 ? 'accepted' : 'pending';
              context
                  .read<ConnectionBloc>()
                  .add(LoadConnections(status: status));
            },
            icon: const Icon(Icons.refresh_rounded, color: Colors.white70),
            tooltip: 'Refresh',
          ),
        ),
      ),
    );
  }

  Widget _buildGlassSearchBar() {
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 8),
      child: ClipRRect(
        borderRadius: BorderRadius.circular(14),
        child: BackdropFilter(
          filter: ImageFilter.blur(sigmaX: 10, sigmaY: 10),
          child: Container(
            height: 46,
            padding: const EdgeInsets.only(left: 12),
            decoration: BoxDecoration(
              gradient: LinearGradient(
                begin: Alignment.topLeft,
                end: Alignment.bottomRight,
                colors: [
                  Colors.white.withOpacity(0.1),
                  Colors.white.withOpacity(0.05),
                ],
              ),
              border: Border.all(color: Colors.white.withOpacity(0.06)),
            ),
            child: Row(
              children: [
                Icon(
                  Icons.search_rounded,
                  color: const Color(0xFFEC4899).withOpacity(0.7),
                  size: 20,
                ),
                const SizedBox(width: 10),
                Expanded(
                  child: TextField(
                    controller: _searchController,
                    onChanged: (value) =>
                        setState(() => _searchQuery = value.toLowerCase()),
                    style: const TextStyle(color: Colors.white, fontSize: 14),
                    decoration: InputDecoration(
                      hintText: 'Search connections...',
                      hintStyle: TextStyle(
                        color: Colors.white.withOpacity(0.35),
                        fontSize: 14,
                      ),
                      border: InputBorder.none,
                      contentPadding: const EdgeInsets.symmetric(vertical: 12),
                    ),
                  ),
                ),
                if (_searchQuery.isNotEmpty)
                  Padding(
                    padding: const EdgeInsets.only(right: 8),
                    child: GestureDetector(
                      onTap: () {
                        _searchController.clear();
                        setState(() => _searchQuery = '');
                      },
                      child: Container(
                        padding: const EdgeInsets.all(4),
                        decoration: BoxDecoration(
                          color: Colors.white.withOpacity(0.1),
                          shape: BoxShape.circle,
                        ),
                        child: Icon(
                          Icons.close_rounded,
                          color: Colors.white.withOpacity(0.6),
                          size: 14,
                        ),
                      ),
                    ),
                  ),
              ],
            ),
          ),
        ),
      ),
    ).animate().fadeIn(delay: 100.ms, duration: 500.ms);
  }

  Widget _buildGlassTabBar() {
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 8),
      child: ClipRRect(
        borderRadius: BorderRadius.circular(12),
        child: BackdropFilter(
          filter: ImageFilter.blur(sigmaX: 5, sigmaY: 5),
          child: Container(
            padding: const EdgeInsets.all(3),
            decoration: BoxDecoration(
              gradient: LinearGradient(
                begin: Alignment.topLeft,
                end: Alignment.bottomRight,
                colors: [
                  Colors.white.withOpacity(0.08),
                  Colors.white.withOpacity(0.04),
                ],
              ),
              border: Border.all(color: Colors.white.withOpacity(0.04)),
            ),
            child: TabBar(
              controller: _tabController,
              onTap: (index) {
                if (index == 0) {
                  context.read<ConnectionBloc>().add(
                        const LoadConnections(status: 'accepted'),
                      );
                } else {
                  context.read<ConnectionBloc>().add(
                        const LoadConnectionRequests(),
                      );
                }
              },
              indicator: BoxDecoration(
                gradient: const LinearGradient(
                  colors: [Color(0xFFEC4899), Color(0xFF8B5CF6)],
                ),
                borderRadius: BorderRadius.circular(9),
                boxShadow: [
                  BoxShadow(
                    color: const Color(0xFFEC4899).withOpacity(0.3),
                    blurRadius: 8,
                    offset: const Offset(0, 2),
                  ),
                ],
              ),
              indicatorSize: TabBarIndicatorSize.tab,
              dividerColor: Colors.transparent,
              labelColor: Colors.white,
              unselectedLabelColor: Colors.white.withOpacity(0.5),
              labelStyle:
                  const TextStyle(fontWeight: FontWeight.w600, fontSize: 13),
              tabs: [
                Tab(
                  height: 36,
                  child: Row(
                    mainAxisAlignment: MainAxisAlignment.center,
                    children: [
                      const Icon(Icons.favorite_rounded, size: 16),
                      const SizedBox(width: 6),
                      const Text('Friends'),
                      BlocBuilder<ConnectionBloc, ConnectionState>(
                        builder: (context, state) {
                          if (_tabController.index == 0 &&
                              state is ConnectionsLoaded &&
                              state.total > 0) {
                            return Container(
                              margin: const EdgeInsets.only(left: 8),
                              padding: const EdgeInsets.symmetric(
                                  horizontal: 8, vertical: 2),
                              decoration: BoxDecoration(
                                color: Colors.white.withOpacity(0.2),
                                borderRadius: BorderRadius.circular(10),
                              ),
                              child: Text(
                                '${state.total}',
                                style: const TextStyle(
                                    fontSize: 11, fontWeight: FontWeight.bold),
                              ),
                            );
                          }
                          return const SizedBox.shrink();
                        },
                      ),
                    ],
                  ),
                ),
                Tab(
                  height: 36,
                  child: Row(
                    mainAxisAlignment: MainAxisAlignment.center,
                    children: [
                      const Icon(Icons.hourglass_top_rounded, size: 16),
                      const SizedBox(width: 6),
                      const Text('Pending'),
                      BlocBuilder<ConnectionBloc, ConnectionState>(
                        builder: (context, state) {
                          if (_tabController.index == 1 &&
                              state is ConnectionRequestsLoaded &&
                              state.requests.isNotEmpty) {
                            return Container(
                              margin: const EdgeInsets.only(left: 8),
                              padding: const EdgeInsets.symmetric(
                                  horizontal: 8, vertical: 2),
                              decoration: BoxDecoration(
                                color: AppColors.warning.withOpacity(0.3),
                                borderRadius: BorderRadius.circular(10),
                              ),
                              child: Text(
                                '${state.requests.length}',
                                style: const TextStyle(
                                    fontSize: 11, fontWeight: FontWeight.bold),
                              ),
                            );
                          }
                          return const SizedBox.shrink();
                        },
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    ).animate().fadeIn(delay: 200.ms, duration: 500.ms);
  }

  Widget _buildConnectionsList({required bool isPending}) {
    return RefreshIndicator(
      onRefresh: () async {
        if (isPending) {
          context.read<ConnectionBloc>().add(const LoadConnectionRequests());
        } else {
          context
              .read<ConnectionBloc>()
              .add(const LoadConnections(status: 'accepted'));
        }
        await Future.delayed(const Duration(milliseconds: 500));
      },
      color: AppColors.primary,
      backgroundColor: AppColors.darkCard,
      child: BlocBuilder<ConnectionBloc, ConnectionState>(
        buildWhen: (previous, current) {
          // Always rebuild to update cache, but we'll use cached data to avoid flicker
          return true;
        },
        builder: (context, state) {
          // Update caches when we get fresh data
          if (state is ConnectionRequestsLoaded) {
            _cachedRequests = state.requests;
          }
          if (state is ConnectionsLoaded) {
            _cachedConnections = state.connections;
          }

          // Handle pending tab
          if (isPending) {
            // Show loading only on initial load (when cache is empty)
            if (state is ConnectionLoading && _cachedRequests.isEmpty) {
              return _buildLoadingShimmer();
            }
            if (state is ConnectionError && _cachedRequests.isEmpty) {
              return _buildErrorState(state.message, isPending);
            }

            // Use cached requests (updated optimistically)
            final requests = _cachedRequests;
            if (requests.isEmpty) {
              return _buildEmptyState(isPending);
            }
            return ListView.builder(
              padding: const EdgeInsets.symmetric(horizontal: 8),
              itemCount: requests.length,
              itemBuilder: (context, index) {
                return ConnectionRequestItem(
                  request: requests[index],
                  onAccept: () {
                    context.read<ConnectionBloc>().add(
                          AcceptConnectionRequest(requests[index].id),
                        );
                  },
                  onReject: () {
                    context.read<ConnectionBloc>().add(
                          RejectConnectionRequest(requests[index].id),
                        );
                  },
                ).animate(delay: (50 * index).ms).fadeIn().slideX(begin: 0.05);
              },
            );
          }

          // Handle friends tab
          // Show loading only on initial load (when cache is empty)
          if (state is ConnectionLoading && _cachedConnections.isEmpty) {
            return _buildLoadingShimmer();
          }

          if (state is ConnectionError && _cachedConnections.isEmpty) {
            return _buildErrorState(state.message, isPending);
          }

          // Use cached connections
          final connections = _cachedConnections;

          // Filter connections by search query
          final filteredConnections = connections.where((conn) {
            if (_searchQuery.isEmpty) return true;
            final otherUser = conn.otherUser;
            if (otherUser == null) return false;
            final name = otherUser.displayName.toLowerCase();
            final username = otherUser.username.toLowerCase();
            return name.contains(_searchQuery) ||
                username.contains(_searchQuery);
          }).toList();

          if (filteredConnections.isEmpty) {
            return _buildEmptyState(isPending);
          }

          return ListView.builder(
            padding: const EdgeInsets.symmetric(horizontal: 8),
            itemCount: filteredConnections.length,
            itemBuilder: (context, index) {
              return _ConnectionItem(
                connection: filteredConnections[index],
                isPending: isPending,
              ).animate(delay: (50 * index).ms).fadeIn().slideX(begin: 0.05);
            },
          );
        },
      ),
    );
  }

  Widget _buildLoadingShimmer() {
    return ListView.builder(
      padding: const EdgeInsets.symmetric(horizontal: 8),
      itemCount: 5,
      itemBuilder: (context, index) {
        return Container(
          margin: const EdgeInsets.only(bottom: 12),
          padding: const EdgeInsets.all(16),
          decoration: BoxDecoration(
            color: Colors.white.withOpacity(0.05),
            borderRadius: BorderRadius.circular(16),
          ),
          child: Row(
            children: [
              Container(
                width: 56,
                height: 56,
                decoration: BoxDecoration(
                  color: Colors.white.withOpacity(0.1),
                  borderRadius: BorderRadius.circular(16),
                ),
              ),
              const SizedBox(width: 14),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Container(
                      height: 16,
                      width: 120,
                      decoration: BoxDecoration(
                        color: Colors.white.withOpacity(0.1),
                        borderRadius: BorderRadius.circular(4),
                      ),
                    ),
                    const SizedBox(height: 8),
                    Container(
                      height: 12,
                      width: 80,
                      decoration: BoxDecoration(
                        color: Colors.white.withOpacity(0.08),
                        borderRadius: BorderRadius.circular(4),
                      ),
                    ),
                  ],
                ),
              ),
              Container(
                width: 40,
                height: 40,
                decoration: BoxDecoration(
                  color: Colors.white.withOpacity(0.1),
                  borderRadius: BorderRadius.circular(12),
                ),
              ),
            ],
          ),
        ).animate(onPlay: (c) => c.repeat()).shimmer(
              duration: 1500.ms,
              color: Colors.white.withOpacity(0.05),
            );
      },
    );
  }

  Widget _buildEmptyState(bool isPending) {
    return Center(
      child: Column(
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          Container(
            padding: const EdgeInsets.all(24),
            decoration: BoxDecoration(
              color: Colors.white.withOpacity(0.05),
              shape: BoxShape.circle,
            ),
            child: Icon(
              isPending
                  ? Icons.hourglass_empty_rounded
                  : Icons.people_outline_rounded,
              size: 56,
              color: Colors.white.withOpacity(0.3),
            ),
          ),
          const SizedBox(height: 24),
          Text(
            isPending ? 'No pending requests' : 'No friends yet',
            style: const TextStyle(
              color: Colors.white,
              fontSize: 18,
              fontWeight: FontWeight.w600,
            ),
          ),
          const SizedBox(height: 8),
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 48),
            child: Text(
              isPending
                  ? 'When someone sends you a connection request, it will appear here'
                  : 'Start discovering and connecting with language partners!',
              textAlign: TextAlign.center,
              style: TextStyle(
                color: Colors.white.withOpacity(0.5),
                fontSize: 14,
              ),
            ),
          ),
          if (!isPending) ...[
            const SizedBox(height: 24),
            Container(
              decoration: BoxDecoration(
                gradient: AppColors.primaryGradient,
                borderRadius: BorderRadius.circular(12),
                boxShadow: [
                  BoxShadow(
                    color: AppColors.primary.withOpacity(0.3),
                    blurRadius: 12,
                    offset: const Offset(0, 4),
                  ),
                ],
              ),
              child: Material(
                color: Colors.transparent,
                child: InkWell(
                  onTap: () {
                    // Navigate to Discover tab
                    ScaffoldMessenger.of(context).showSnackBar(
                      const SnackBar(
                        content: Text(
                            'Go to Discover tab to find language partners!'),
                        duration: Duration(seconds: 2),
                      ),
                    );
                  },
                  borderRadius: BorderRadius.circular(12),
                  child: const Padding(
                    padding: EdgeInsets.symmetric(horizontal: 24, vertical: 12),
                    child: Row(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        Icon(Icons.explore_rounded,
                            color: Colors.white, size: 20),
                        SizedBox(width: 8),
                        Text(
                          'Discover Partners',
                          style: TextStyle(
                            color: Colors.white,
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                      ],
                    ),
                  ),
                ),
              ),
            ),
          ],
        ],
      ),
    );
  }

  Widget _buildErrorState(String message, bool isPending) {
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
              Icons.wifi_off_rounded,
              size: 48,
              color: AppColors.error.withOpacity(0.7),
            ),
          ),
          const SizedBox(height: 20),
          const Text(
            'Connection Error',
            style: TextStyle(
              color: Colors.white,
              fontSize: 18,
              fontWeight: FontWeight.w600,
            ),
          ),
          const SizedBox(height: 8),
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 48),
            child: Text(
              message,
              textAlign: TextAlign.center,
              style: TextStyle(
                color: Colors.white.withOpacity(0.5),
                fontSize: 14,
              ),
            ),
          ),
          const SizedBox(height: 20),
          Container(
            decoration: BoxDecoration(
              color: Colors.white.withOpacity(0.1),
              borderRadius: BorderRadius.circular(12),
            ),
            child: Material(
              color: Colors.transparent,
              child: InkWell(
                onTap: () {
                  context.read<ConnectionBloc>().add(
                        LoadConnections(
                            status: isPending ? 'pending' : 'accepted'),
                      );
                },
                borderRadius: BorderRadius.circular(12),
                child: const Padding(
                  padding: EdgeInsets.symmetric(horizontal: 24, vertical: 12),
                  child: Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Icon(Icons.refresh_rounded,
                          color: Colors.white70, size: 20),
                      SizedBox(width: 8),
                      Text(
                        'Retry',
                        style: TextStyle(
                          color: Colors.white70,
                          fontWeight: FontWeight.w600,
                        ),
                      ),
                    ],
                  ),
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

/// Individual connection item widget
class _ConnectionItem extends StatelessWidget {
  final dynamic connection;
  final bool isPending;

  const _ConnectionItem({required this.connection, required this.isPending});

  @override
  Widget build(BuildContext context) {
    final otherUser = connection.otherUser;
    final displayName =
        otherUser?.displayName ?? otherUser?.username ?? 'Unknown';
    final username = otherUser?.username ?? '';
    final isOnline = otherUser?.isOnline ?? false;
    final nativeLanguage = otherUser?.nativeLanguage as String?;
    final learningLanguages = (otherUser?.learningLanguages as List<dynamic>?)
            ?.map((e) => e.toString())
            .toList() ??
        [];
    final fluencyLevels =
        (otherUser?.fluencyLevels as Map<String, dynamic>?) ?? {};

    return Container(
      margin: const EdgeInsets.only(bottom: 4),
      decoration: BoxDecoration(
        gradient: LinearGradient(
          begin: Alignment.topLeft,
          end: Alignment.bottomRight,
          colors: [
            Colors.white.withOpacity(0.06),
            Colors.white.withOpacity(0.03),
          ],
        ),
        borderRadius: BorderRadius.circular(12),
        border: Border.all(
          color: isPending
              ? AppColors.warning.withOpacity(0.3)
              : Colors.white.withOpacity(0.06),
          width: 1,
        ),
      ),
      child: Material(
        color: Colors.transparent,
        child: InkWell(
          onTap: () => _showConnectionDetails(
              context, otherUser, displayName, connection.id),
          borderRadius: BorderRadius.circular(12),
          child: Padding(
            padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 6),
            child: Row(
              children: [
                // Compact Avatar with online indicator
                Stack(
                  children: [
                    Container(
                      decoration: BoxDecoration(
                        borderRadius: BorderRadius.circular(12),
                        border: Border.all(
                          color: isOnline
                              ? AppColors.success.withOpacity(0.5)
                              : Colors.white.withOpacity(0.1),
                          width: 2,
                        ),
                      ),
                      child: ClipRRect(
                        borderRadius: BorderRadius.circular(10),
                        child: UserAvatar(
                          name: displayName,
                          imageUrl: otherUser?.profilePictureUrl,
                          size: 40,
                        ),
                      ),
                    ),
                    // Online indicator
                    if (isOnline)
                      Positioned(
                        bottom: 0,
                        right: 0,
                        child: Container(
                          width: 10,
                          height: 10,
                          decoration: BoxDecoration(
                            color: AppColors.success,
                            shape: BoxShape.circle,
                            border: Border.all(
                              color: AppColors.darkBackground,
                              width: 1.5,
                            ),
                          ),
                        ),
                      ),
                  ],
                ),
                const SizedBox(width: 8),

                // User info - compact
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Row(
                        children: [
                          Flexible(
                            child: Text(
                              displayName,
                              style: const TextStyle(
                                color: Colors.white,
                                fontWeight: FontWeight.w600,
                                fontSize: 14,
                              ),
                              overflow: TextOverflow.ellipsis,
                            ),
                          ),
                          if (isOnline) ...[
                            const SizedBox(width: 4),
                            Container(
                              width: 6,
                              height: 6,
                              decoration: const BoxDecoration(
                                color: AppColors.success,
                                shape: BoxShape.circle,
                              ),
                            ),
                          ],
                        ],
                      ),
                      const SizedBox(height: 2),
                      // Languages under username
                      Row(
                        children: [
                          Text(
                            '@$username',
                            style: TextStyle(
                              color: Colors.white.withOpacity(0.4),
                              fontSize: 11,
                            ),
                          ),
                          if (nativeLanguage != null ||
                              learningLanguages.isNotEmpty) ...[
                            const SizedBox(width: 8),
                            _buildInlineLangInfo(
                              nativeLanguage,
                              learningLanguages,
                              fluencyLevels,
                            ),
                          ],
                        ],
                      ),

                      // Connection message for pending requests (compact)
                      if (connection.message != null &&
                          isPending &&
                          connection.message.isNotEmpty) ...[
                        const SizedBox(height: 4),
                        Text(
                          '"${connection.message}"',
                          style: TextStyle(
                            color: Colors.white.withOpacity(0.5),
                            fontSize: 11,
                            fontStyle: FontStyle.italic,
                          ),
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                        ),
                      ],
                    ],
                  ),
                ),

                const SizedBox(width: 8),

                // Action buttons - compact
                if (isPending)
                  _buildPendingActions(context)
                else
                  _buildFriendActions(context, otherUser),
              ],
            ),
          ),
        ),
      ),
    );
  }

  // Inline language info: 🇬🇧ENG · 🇯🇵JPN★★☆
  Widget _buildInlineLangInfo(
    String? nativeLanguage,
    List<String> learningLanguages,
    Map<String, dynamic> fluencyLevels,
  ) {
    return Flexible(
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          if (nativeLanguage != null) ...[
            Text(
              LanguageUtils.getFlag(nativeLanguage),
              style: const TextStyle(fontSize: 10),
            ),
            Text(
              LanguageUtils.getShortCode(nativeLanguage),
              style: const TextStyle(
                color: AppColors.primary,
                fontSize: 9,
                fontWeight: FontWeight.w600,
              ),
            ),
          ],
          if (nativeLanguage != null && learningLanguages.isNotEmpty)
            Text(
              ' · ',
              style: TextStyle(
                color: Colors.white.withOpacity(0.3),
                fontSize: 10,
              ),
            ),
          if (learningLanguages.isNotEmpty) ...[
            Text(
              LanguageUtils.getFlag(learningLanguages.first),
              style: const TextStyle(fontSize: 10),
            ),
            Text(
              LanguageUtils.getShortCode(learningLanguages.first),
              style: TextStyle(
                color: Colors.white.withOpacity(0.5),
                fontSize: 9,
                fontWeight: FontWeight.w600,
              ),
            ),
            Text(
              LanguageUtils.getStars(
                  fluencyLevels[learningLanguages.first]?.toString()),
              style: TextStyle(
                color: AppColors.warning.withOpacity(0.7),
                fontSize: 8,
              ),
            ),
          ],
          if (learningLanguages.length > 1)
            Text(
              ' +${learningLanguages.length - 1}',
              style: TextStyle(
                color: Colors.white.withOpacity(0.3),
                fontSize: 9,
              ),
            ),
        ],
      ),
    );
  }

  Widget _buildPendingActions(BuildContext context) {
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        // Accept button
        Container(
          decoration: BoxDecoration(
            color: AppColors.success,
            borderRadius: BorderRadius.circular(8),
          ),
          child: Material(
            color: Colors.transparent,
            child: InkWell(
              onTap: () {
                context.read<ConnectionBloc>().add(
                      AcceptConnectionRequest(connection.id),
                    );
                ScaffoldMessenger.of(context).showSnackBar(
                  SnackBar(
                    content: const Row(
                      children: [
                        Icon(Icons.check_circle_rounded, color: Colors.white),
                        SizedBox(width: 12),
                        Text('Connection accepted!'),
                      ],
                    ),
                    backgroundColor: AppColors.success,
                    behavior: SnackBarBehavior.floating,
                    shape: RoundedRectangleBorder(
                      borderRadius: BorderRadius.circular(12),
                    ),
                  ),
                );
              },
              borderRadius: BorderRadius.circular(8),
              child: const Padding(
                padding: EdgeInsets.all(8),
                child: Icon(Icons.check_rounded, color: Colors.white, size: 18),
              ),
            ),
          ),
        ),
        const SizedBox(width: 6),
        // Reject button
        Container(
          decoration: BoxDecoration(
            color: Colors.white.withOpacity(0.08),
            borderRadius: BorderRadius.circular(8),
            border: Border.all(
              color: AppColors.error.withOpacity(0.3),
            ),
          ),
          child: Material(
            color: Colors.transparent,
            child: InkWell(
              onTap: () {
                context.read<ConnectionBloc>().add(
                      RejectConnectionRequest(connection.id),
                    );
                ScaffoldMessenger.of(context).showSnackBar(
                  SnackBar(
                    content: const Row(
                      children: [
                        Icon(Icons.close_rounded, color: Colors.white),
                        SizedBox(width: 12),
                        Text('Request declined'),
                      ],
                    ),
                    backgroundColor: AppColors.neutral600,
                    behavior: SnackBarBehavior.floating,
                    shape: RoundedRectangleBorder(
                      borderRadius: BorderRadius.circular(12),
                    ),
                  ),
                );
              },
              borderRadius: BorderRadius.circular(8),
              child: Padding(
                padding: const EdgeInsets.all(8),
                child: Icon(
                  Icons.close_rounded,
                  color: AppColors.error.withOpacity(0.8),
                  size: 18,
                ),
              ),
            ),
          ),
        ),
      ],
    );
  }

  Widget _buildFriendActions(BuildContext context, dynamic otherUser) {
    return Container(
      decoration: BoxDecoration(
        gradient: AppColors.primaryGradient,
        borderRadius: BorderRadius.circular(8),
      ),
      child: Material(
        color: Colors.transparent,
        child: InkWell(
          onTap: () {
            // Navigate to chat with this friend - use userId to get/create direct chat
            Navigator.of(context).push(
              MaterialPageRoute(
                builder: (context) => ChatScreen(
                  userId: otherUser?.id, // Use userId to get/create direct chat
                  oderId: otherUser?.id,
                  userName:
                      otherUser?.displayName ?? otherUser?.username ?? 'Friend',
                  userAvatar: otherUser?.profilePictureUrl ?? '',
                  isOnline: otherUser?.isOnline ?? false,
                  userLanguage: otherUser?.nativeLanguage,
                ),
              ),
            );
          },
          borderRadius: BorderRadius.circular(8),
          child: const Padding(
            padding: EdgeInsets.all(8),
            child: Icon(Icons.chat_rounded, color: Colors.white, size: 18),
          ),
        ),
      ),
    );
  }

  void _showConnectionDetails(BuildContext context, dynamic user,
      String displayName, String connectionId) {
    if (user == null) return;

    final nativeLanguage = user.nativeLanguage as String?;
    final learningLanguages = (user.learningLanguages as List<dynamic>?)
            ?.map((e) => e.toString())
            .toList() ??
        [];
    final fluencyLevels = (user.fluencyLevels as Map<String, dynamic>?) ?? {};
    final interests =
        (user.interests as List<dynamic>?)?.map((e) => e.toString()).toList() ??
            [];
    final bio = user.bio as String? ?? '';
    final isOnline = user.isOnline ?? false;
    final createdAt = user.createdAt as DateTime?;

    // Try to get location info
    String? country;
    String? timezone;
    try {
      final location = user.location;
      if (location != null) {
        if (location is Map) {
          country = location['country'] as String?;
          timezone = location['timezone'] as String?;
        } else {
          country = location.country as String?;
          timezone = location.timezone as String?;
        }
      }
    } catch (e) {
      // Location not available
    }

    // Format joined date
    String joinedText = 'Unknown';
    if (createdAt != null) {
      final now = DateTime.now();
      final diff = now.difference(createdAt);
      if (diff.inDays < 1) {
        joinedText = 'Today';
      } else if (diff.inDays < 7) {
        joinedText = '${diff.inDays} day${diff.inDays > 1 ? 's' : ''} ago';
      } else if (diff.inDays < 30) {
        final weeks = (diff.inDays / 7).floor();
        joinedText = '$weeks week${weeks > 1 ? 's' : ''} ago';
      } else if (diff.inDays < 365) {
        final months = (diff.inDays / 30).floor();
        joinedText = '$months month${months > 1 ? 's' : ''} ago';
      } else {
        final years = (diff.inDays / 365).floor();
        joinedText = '$years year${years > 1 ? 's' : ''} ago';
      }
    }

    showModalBottomSheet(
      context: context,
      backgroundColor: Colors.transparent,
      isScrollControlled: true,
      builder: (context) => _ConnectionDetailsSheet(
        user: user,
        displayName: displayName,
        connectionId: connectionId,
        nativeLanguage: nativeLanguage,
        learningLanguages: learningLanguages,
        fluencyLevels: fluencyLevels,
        interests: interests,
        bio: bio,
        isOnline: isOnline,
        country: country,
        timezone: timezone,
        joinedText: joinedText,
        isPending: isPending,
      ),
    );
  }
}

/// Connection details bottom sheet
class _ConnectionDetailsSheet extends StatelessWidget {
  final dynamic user;
  final String displayName;
  final String connectionId;
  final String? nativeLanguage;
  final List<String> learningLanguages;
  final Map<String, dynamic> fluencyLevels;
  final List<String> interests;
  final String bio;
  final bool isOnline;
  final String? country;
  final String? timezone;
  final String joinedText;
  final bool isPending;

  const _ConnectionDetailsSheet({
    required this.user,
    required this.displayName,
    required this.connectionId,
    required this.nativeLanguage,
    required this.learningLanguages,
    required this.fluencyLevels,
    required this.interests,
    required this.bio,
    required this.isOnline,
    required this.country,
    required this.timezone,
    required this.joinedText,
    required this.isPending,
  });

  @override
  Widget build(BuildContext context) {
    return ClipRRect(
      borderRadius: const BorderRadius.vertical(top: Radius.circular(20)),
      child: BackdropFilter(
        filter: ImageFilter.blur(sigmaX: 25, sigmaY: 25),
        child: Container(
          constraints: BoxConstraints(
            maxHeight: MediaQuery.of(context).size.height * 0.85,
          ),
          decoration: BoxDecoration(
            gradient: LinearGradient(
              begin: Alignment.topLeft,
              end: Alignment.bottomRight,
              colors: [
                AppColors.darkCard.withOpacity(0.92),
                AppColors.darkBackground.withOpacity(0.95),
                const Color(0xFF1a1a2e).withOpacity(0.98),
              ],
            ),
            borderRadius: const BorderRadius.vertical(top: Radius.circular(20)),
            border: Border.all(
              color: Colors.white.withOpacity(0.15),
              width: 1.5,
            ),
            boxShadow: [
              BoxShadow(
                color: AppColors.primary.withOpacity(0.1),
                blurRadius: 20,
                offset: const Offset(0, -5),
              ),
            ],
          ),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              // Handle bar
              Container(
                margin: const EdgeInsets.only(top: 12),
                width: 40,
                height: 5,
                decoration: BoxDecoration(
                  gradient: LinearGradient(
                    colors: [
                      Colors.white.withOpacity(0.3),
                      Colors.white.withOpacity(0.5),
                      Colors.white.withOpacity(0.3),
                    ],
                  ),
                  borderRadius: BorderRadius.circular(3),
                ),
              ),

              Expanded(
                child: SingleChildScrollView(
                  padding: const EdgeInsets.fromLTRB(20, 16, 20, 20),
                  child: Column(
                    children: [
                      // Avatar with glow effect
                      Container(
                        decoration: BoxDecoration(
                          shape: BoxShape.circle,
                          boxShadow: [
                            BoxShadow(
                              color: AppColors.primary.withOpacity(0.3),
                              blurRadius: 20,
                              spreadRadius: 2,
                            ),
                          ],
                        ),
                        child: Stack(
                          children: [
                            Container(
                              padding: const EdgeInsets.all(3),
                              decoration: BoxDecoration(
                                shape: BoxShape.circle,
                                gradient: AppColors.primaryGradient,
                              ),
                              child: Container(
                                decoration: BoxDecoration(
                                  shape: BoxShape.circle,
                                  border: Border.all(
                                    color: AppColors.darkCard,
                                    width: 3,
                                  ),
                                ),
                                child: UserAvatar(
                                  name: displayName,
                                  imageUrl: user.profilePictureUrl,
                                  size: 70,
                                ),
                              ),
                            ),
                            // Online status badge
                            Positioned(
                              bottom: 4,
                              right: 4,
                              child: Container(
                                width: 18,
                                height: 18,
                                decoration: BoxDecoration(
                                  color: isOnline
                                      ? AppColors.success
                                      : Colors.grey,
                                  shape: BoxShape.circle,
                                  border: Border.all(
                                    color: AppColors.darkCard,
                                    width: 3,
                                  ),
                                  boxShadow: isOnline
                                      ? [
                                          BoxShadow(
                                            color: AppColors.success
                                                .withOpacity(0.5),
                                            blurRadius: 8,
                                          ),
                                        ]
                                      : null,
                                ),
                              ),
                            ),
                          ],
                        ),
                      ),
                      const SizedBox(height: 14),
                      Text(
                        displayName,
                        style: const TextStyle(
                          color: Colors.white,
                          fontSize: 20,
                          fontWeight: FontWeight.bold,
                          letterSpacing: 0.5,
                        ),
                      ),
                      const SizedBox(height: 6),
                      Row(
                        mainAxisAlignment: MainAxisAlignment.center,
                        children: [
                          Text(
                            '@${user.username}',
                            style: TextStyle(
                              color: Colors.white.withOpacity(0.5),
                              fontSize: 13,
                            ),
                          ),
                          const SizedBox(width: 10),
                          Container(
                            padding: const EdgeInsets.symmetric(
                                horizontal: 10, vertical: 4),
                            decoration: BoxDecoration(
                              color: isOnline
                                  ? AppColors.success.withOpacity(0.2)
                                  : Colors.grey.withOpacity(0.2),
                              borderRadius: BorderRadius.circular(12),
                              border: Border.all(
                                color: isOnline
                                    ? AppColors.success.withOpacity(0.3)
                                    : Colors.grey.withOpacity(0.3),
                              ),
                            ),
                            child: Row(
                              mainAxisSize: MainAxisSize.min,
                              children: [
                                Container(
                                  width: 6,
                                  height: 6,
                                  decoration: BoxDecoration(
                                    color: isOnline
                                        ? AppColors.success
                                        : Colors.grey,
                                    shape: BoxShape.circle,
                                  ),
                                ),
                                const SizedBox(width: 6),
                                Text(
                                  isOnline ? 'Online' : 'Offline',
                                  style: TextStyle(
                                    color: isOnline
                                        ? AppColors.success
                                        : Colors.grey,
                                    fontSize: 11,
                                    fontWeight: FontWeight.w600,
                                  ),
                                ),
                              ],
                            ),
                          ),
                        ],
                      ),

                      // Bio section
                      const SizedBox(height: 16),
                      Container(
                        width: double.infinity,
                        padding: const EdgeInsets.all(14),
                        decoration: BoxDecoration(
                          gradient: LinearGradient(
                            begin: Alignment.topLeft,
                            end: Alignment.bottomRight,
                            colors: [
                              Colors.white.withOpacity(0.08),
                              Colors.white.withOpacity(0.03),
                            ],
                          ),
                          borderRadius: BorderRadius.circular(14),
                          border: Border.all(
                            color: Colors.white.withOpacity(0.1),
                          ),
                        ),
                        child: Column(
                          children: [
                            Icon(
                              Icons.format_quote_rounded,
                              size: 20,
                              color: AppColors.primary.withOpacity(0.5),
                            ),
                            const SizedBox(height: 6),
                            Text(
                              bio.isNotEmpty ? bio : 'No bio yet',
                              style: TextStyle(
                                color: bio.isNotEmpty
                                    ? Colors.white.withOpacity(0.8)
                                    : Colors.white.withOpacity(0.4),
                                fontSize: 13,
                                fontStyle: bio.isEmpty
                                    ? FontStyle.italic
                                    : FontStyle.normal,
                                height: 1.4,
                              ),
                              textAlign: TextAlign.center,
                            ),
                          ],
                        ),
                      ),

                      const SizedBox(height: 16),

                      // Info row: Joined, Location, Timezone
                      Row(
                        children: [
                          _buildInfoCard(
                            icon: Icons.calendar_today_rounded,
                            label: 'Joined',
                            value: joinedText,
                            color: AppColors.primary,
                          ),
                          const SizedBox(width: 10),
                          _buildInfoCard(
                            icon: Icons.location_on_rounded,
                            label: 'Location',
                            value: (country != null && country!.isNotEmpty)
                                ? country!
                                : 'Not set',
                            color: AppColors.secondary,
                            isEmpty: country == null || country!.isEmpty,
                          ),
                          const SizedBox(width: 10),
                          _buildInfoCard(
                            icon: Icons.schedule_rounded,
                            label: 'Timezone',
                            value: (timezone != null && timezone!.isNotEmpty)
                                ? timezone!
                                : 'Not set',
                            color: AppColors.warning,
                            isEmpty: timezone == null || timezone!.isEmpty,
                          ),
                        ],
                      ),

                      const SizedBox(height: 14),

                      // Languages section
                      _buildLanguagesSection(),

                      const SizedBox(height: 12),

                      // Interests section
                      _buildInterestsSection(),

                      const SizedBox(height: 20),

                      // Action buttons
                      if (!isPending) ...[
                        _buildActionButtons(context),
                      ],
                    ],
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _buildInfoCard({
    required IconData icon,
    required String label,
    required String value,
    required Color color,
    bool isEmpty = false,
  }) {
    return Expanded(
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 12),
        decoration: BoxDecoration(
          gradient: LinearGradient(
            begin: Alignment.topLeft,
            end: Alignment.bottomRight,
            colors: [
              color.withOpacity(0.1),
              color.withOpacity(0.05),
            ],
          ),
          borderRadius: BorderRadius.circular(12),
          border: Border.all(
            color: color.withOpacity(0.2),
          ),
        ),
        child: Column(
          children: [
            Container(
              padding: const EdgeInsets.all(6),
              decoration: BoxDecoration(
                color: color.withOpacity(0.15),
                borderRadius: BorderRadius.circular(8),
              ),
              child: Icon(icon, size: 16, color: color),
            ),
            const SizedBox(height: 8),
            Text(
              label,
              style: TextStyle(
                color: Colors.white.withOpacity(0.5),
                fontSize: 10,
                fontWeight: FontWeight.w500,
              ),
            ),
            const SizedBox(height: 3),
            Text(
              value,
              style: TextStyle(
                color: isEmpty
                    ? Colors.white.withOpacity(0.4)
                    : Colors.white.withOpacity(0.9),
                fontSize: 11,
                fontWeight: FontWeight.w600,
                fontStyle: isEmpty ? FontStyle.italic : FontStyle.normal,
              ),
              textAlign: TextAlign.center,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildLanguagesSection() {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        gradient: LinearGradient(
          begin: Alignment.topLeft,
          end: Alignment.bottomRight,
          colors: [
            Colors.white.withOpacity(0.08),
            Colors.white.withOpacity(0.03),
          ],
        ),
        borderRadius: BorderRadius.circular(14),
        border: Border.all(
          color: Colors.white.withOpacity(0.1),
        ),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Container(
                padding: const EdgeInsets.all(6),
                decoration: BoxDecoration(
                  color: AppColors.primary.withOpacity(0.15),
                  borderRadius: BorderRadius.circular(8),
                ),
                child: const Icon(Icons.translate_rounded,
                    size: 14, color: AppColors.primary),
              ),
              const SizedBox(width: 10),
              Text(
                'Languages',
                style: TextStyle(
                  color: Colors.white.withOpacity(0.8),
                  fontSize: 13,
                  fontWeight: FontWeight.w600,
                ),
              ),
            ],
          ),
          const SizedBox(height: 12),
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: [
              if (nativeLanguage != null)
                _buildLangChip(nativeLanguage!, isNative: true),
              ...learningLanguages.map((lang) => _buildLangChip(
                    lang,
                    isNative: false,
                    level: fluencyLevels[lang]?.toString(),
                  )),
            ],
          ),
        ],
      ),
    );
  }

  Widget _buildLangChip(String langCode,
      {required bool isNative, String? level}) {
    final flag = LanguageUtils.getFlag(langCode);
    final shortCode = LanguageUtils.getShortCode(langCode);

    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
      decoration: BoxDecoration(
        gradient: isNative
            ? LinearGradient(
                colors: [
                  AppColors.primary.withOpacity(0.2),
                  AppColors.primary.withOpacity(0.1),
                ],
              )
            : null,
        color: isNative ? null : Colors.white.withOpacity(0.08),
        borderRadius: BorderRadius.circular(10),
        border: Border.all(
          color: isNative
              ? AppColors.primary.withOpacity(0.3)
              : Colors.white.withOpacity(0.1),
        ),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Text(flag, style: const TextStyle(fontSize: 14)),
          const SizedBox(width: 6),
          Text(
            shortCode,
            style: TextStyle(
              color:
                  isNative ? AppColors.primary : Colors.white.withOpacity(0.9),
              fontSize: 12,
              fontWeight: FontWeight.w600,
            ),
          ),
          if (isNative) ...[
            const SizedBox(width: 6),
            const Icon(Icons.star_rounded, size: 14, color: AppColors.primary),
          ],
          if (!isNative && level != null) ...[
            const SizedBox(width: 6),
            Text(
              LanguageUtils.getStars(level),
              style: const TextStyle(color: AppColors.warning, fontSize: 11),
            ),
          ],
        ],
      ),
    );
  }

  Widget _buildInterestsSection() {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        gradient: LinearGradient(
          begin: Alignment.topLeft,
          end: Alignment.bottomRight,
          colors: [
            Colors.white.withOpacity(0.08),
            Colors.white.withOpacity(0.03),
          ],
        ),
        borderRadius: BorderRadius.circular(14),
        border: Border.all(
          color: Colors.white.withOpacity(0.1),
        ),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Container(
                padding: const EdgeInsets.all(6),
                decoration: BoxDecoration(
                  color: AppColors.secondary.withOpacity(0.15),
                  borderRadius: BorderRadius.circular(8),
                ),
                child: const Icon(Icons.interests_rounded,
                    size: 14, color: AppColors.secondary),
              ),
              const SizedBox(width: 10),
              Text(
                'Interests',
                style: TextStyle(
                  color: Colors.white.withOpacity(0.8),
                  fontSize: 13,
                  fontWeight: FontWeight.w600,
                ),
              ),
            ],
          ),
          const SizedBox(height: 12),
          if (interests.isEmpty)
            Text(
              'No interests added yet',
              style: TextStyle(
                color: Colors.white.withOpacity(0.4),
                fontSize: 12,
                fontStyle: FontStyle.italic,
              ),
            )
          else
            Wrap(
              spacing: 8,
              runSpacing: 8,
              children: interests.map((interest) {
                return Container(
                  padding:
                      const EdgeInsets.symmetric(horizontal: 12, vertical: 6),
                  decoration: BoxDecoration(
                    gradient: LinearGradient(
                      begin: Alignment.topLeft,
                      end: Alignment.bottomRight,
                      colors: [
                        AppColors.secondary.withOpacity(0.2),
                        AppColors.primary.withOpacity(0.1),
                      ],
                    ),
                    borderRadius: BorderRadius.circular(20),
                    border: Border.all(
                      color: AppColors.secondary.withOpacity(0.2),
                    ),
                  ),
                  child: Text(
                    interest,
                    style: TextStyle(
                      color: Colors.white.withOpacity(0.9),
                      fontSize: 12,
                      fontWeight: FontWeight.w500,
                    ),
                  ),
                );
              }).toList(),
            ),
        ],
      ),
    );
  }

  Widget _buildActionButtons(BuildContext context) {
    return Column(
      children: [
        // Start Conversation button
        Container(
          width: double.infinity,
          decoration: BoxDecoration(
            gradient: AppColors.primaryGradient,
            borderRadius: BorderRadius.circular(14),
            boxShadow: [
              BoxShadow(
                color: AppColors.primary.withOpacity(0.4),
                blurRadius: 12,
                offset: const Offset(0, 4),
              ),
            ],
          ),
          child: Material(
            color: Colors.transparent,
            child: InkWell(
              onTap: () {
                Navigator.pop(context);
                Navigator.of(context).push(
                  MaterialPageRoute(
                    builder: (context) => ChatScreen(
                      userId: user.id,
                      oderId: user.id,
                      userName: displayName,
                      userAvatar: user.profilePictureUrl ?? '',
                      isOnline: isOnline,
                      userLanguage: user.nativeLanguage,
                    ),
                  ),
                );
              },
              borderRadius: BorderRadius.circular(14),
              child: const Padding(
                padding: EdgeInsets.symmetric(vertical: 14),
                child: Row(
                  mainAxisAlignment: MainAxisAlignment.center,
                  children: [
                    Icon(Icons.chat_rounded, color: Colors.white, size: 20),
                    SizedBox(width: 10),
                    Text(
                      'Start Conversation',
                      style: TextStyle(
                        color: Colors.white,
                        fontSize: 15,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ),

        const SizedBox(height: 12),

        // Disconnect and Block buttons row
        Row(
          children: [
            // Disconnect button
            Expanded(
              child: Container(
                decoration: BoxDecoration(
                  gradient: LinearGradient(
                    colors: [
                      AppColors.warning.withOpacity(0.15),
                      AppColors.warning.withOpacity(0.08),
                    ],
                  ),
                  borderRadius: BorderRadius.circular(12),
                  border: Border.all(
                    color: AppColors.warning.withOpacity(0.4),
                  ),
                ),
                child: Material(
                  color: Colors.transparent,
                  child: InkWell(
                    onTap: () {
                      Navigator.pop(context);
                      _showDisconnectConfirmation(context);
                    },
                    borderRadius: BorderRadius.circular(12),
                    child: const Padding(
                      padding: EdgeInsets.symmetric(vertical: 12),
                      child: Row(
                        mainAxisAlignment: MainAxisAlignment.center,
                        children: [
                          Icon(Icons.person_remove_rounded,
                              color: AppColors.warning, size: 18),
                          SizedBox(width: 8),
                          Text(
                            'Unfriend',
                            style: TextStyle(
                              color: AppColors.warning,
                              fontSize: 14,
                              fontWeight: FontWeight.w600,
                            ),
                          ),
                        ],
                      ),
                    ),
                  ),
                ),
              ),
            ),
            const SizedBox(width: 10),
            // Block button
            Expanded(
              child: Container(
                decoration: BoxDecoration(
                  gradient: LinearGradient(
                    colors: [
                      AppColors.error.withOpacity(0.15),
                      AppColors.error.withOpacity(0.08),
                    ],
                  ),
                  borderRadius: BorderRadius.circular(12),
                  border: Border.all(
                    color: AppColors.error.withOpacity(0.4),
                  ),
                ),
                child: Material(
                  color: Colors.transparent,
                  child: InkWell(
                    onTap: () {
                      Navigator.pop(context);
                      _showBlockConfirmation(context);
                    },
                    borderRadius: BorderRadius.circular(12),
                    child: const Padding(
                      padding: EdgeInsets.symmetric(vertical: 12),
                      child: Row(
                        mainAxisAlignment: MainAxisAlignment.center,
                        children: [
                          Icon(Icons.block_rounded,
                              color: AppColors.error, size: 18),
                          SizedBox(width: 8),
                          Text(
                            'Block',
                            style: TextStyle(
                              color: AppColors.error,
                              fontSize: 14,
                              fontWeight: FontWeight.w600,
                            ),
                          ),
                        ],
                      ),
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

  void _showDisconnectConfirmation(BuildContext context) {
    // Capture references before showing dialog to avoid deactivated widget errors
    final connectionBloc = context.read<ConnectionBloc>();
    final scaffoldMessenger = ScaffoldMessenger.of(context);

    showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        backgroundColor: AppColors.darkCard,
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(16)),
        title: const Row(
          children: [
            Icon(Icons.person_remove_rounded, color: AppColors.warning),
            SizedBox(width: 12),
            Text('Unfriend', style: TextStyle(color: Colors.white)),
          ],
        ),
        content: Text(
          'Are you sure you want to remove $displayName from your friends? You will need to send a new connection request to chat again.',
          style: TextStyle(color: Colors.white.withOpacity(0.7)),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: Text('Cancel',
                style: TextStyle(color: Colors.white.withOpacity(0.5))),
          ),
          TextButton(
            onPressed: () {
              Navigator.pop(ctx);
              connectionBloc.add(RemoveConnection(connectionId));
              scaffoldMessenger.showSnackBar(
                SnackBar(
                  content: Text('Removed $displayName from friends'),
                  backgroundColor: AppColors.warning,
                  behavior: SnackBarBehavior.floating,
                  shape: RoundedRectangleBorder(
                      borderRadius: BorderRadius.circular(12)),
                ),
              );
            },
            child: const Text('Unfriend',
                style: TextStyle(color: AppColors.warning)),
          ),
        ],
      ),
    );
  }

  void _showBlockConfirmation(BuildContext context) {
    // Capture references before showing dialog
    final connectionBloc = context.read<ConnectionBloc>();
    final scaffoldMessenger = ScaffoldMessenger.of(context);

    showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        backgroundColor: AppColors.darkCard,
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(16)),
        title: const Row(
          children: [
            Icon(Icons.block_rounded, color: AppColors.error),
            SizedBox(width: 12),
            Text('Block User', style: TextStyle(color: Colors.white)),
          ],
        ),
        content: Text(
          'Are you sure you want to block $displayName? They will not be able to contact you or see your profile.',
          style: TextStyle(color: Colors.white.withOpacity(0.7)),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: Text('Cancel',
                style: TextStyle(color: Colors.white.withOpacity(0.5))),
          ),
          TextButton(
            onPressed: () {
              Navigator.pop(ctx);
              connectionBloc.add(
                BlockUser(userId: user.id, reason: 'other'),
              );
              scaffoldMessenger.showSnackBar(
                SnackBar(
                  content: Text('Blocked $displayName'),
                  backgroundColor: AppColors.error,
                  behavior: SnackBarBehavior.floating,
                  shape: RoundedRectangleBorder(
                      borderRadius: BorderRadius.circular(12)),
                ),
              );
            },
            child:
                const Text('Block', style: TextStyle(color: AppColors.error)),
          ),
        ],
      ),
    );
  }
}
