import 'dart:ui';
import 'package:flutter/material.dart';
import 'package:flutter_animate/flutter_animate.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import '../../../../core/theme/app_theme.dart';
import '../../../../core/utils/language_utils.dart';
import '../../../bloc/group/bloc.dart';
import '../../../bloc/user/bloc.dart';
import '../widgets/user_card.dart';
import '../widgets/group_card.dart';
import '../widgets/language_filter_sheet.dart';

/// Discover Tab - Nebula Glass discovery UI
class DiscoverTab extends StatefulWidget {
  const DiscoverTab({super.key});

  @override
  State<DiscoverTab> createState() => _DiscoverTabState();
}

class _DiscoverTabState extends State<DiscoverTab>
    with SingleTickerProviderStateMixin {
  late TabController _tabController;
  final TextEditingController _searchController = TextEditingController();
  String? _selectedLanguageFilter;

  // Track users who have pending connection requests
  final Set<String> _pendingRequests = {};

  @override
  void initState() {
    super.initState();
    _tabController = TabController(length: 2, vsync: this);
    // Don't auto-search on init - show prompts and let user initiate
  }

  @override
  void dispose() {
    _tabController.dispose();
    _searchController.dispose();
    super.dispose();
  }

  void _onConnectionSent(String userId) {
    setState(() {
      _pendingRequests.add(userId);
    });
  }

  void _onConnectionCancelled(String userId) {
    setState(() {
      _pendingRequests.remove(userId);
    });
  }

  void _onSearch(String query) {
    // Don't send empty queries - backend requires non-empty 'q' parameter
    if (query.trim().isEmpty) {
      return;
    }

    if (_tabController.index == 0) {
      context.read<UserBloc>().add(SearchUsers(
            query: query.trim(),
          ));
    } else {
      context.read<GroupBloc>().add(DiscoverGroups(
            language: _selectedLanguageFilter,
          ));
    }
  }

  void _showLanguageFilter() {
    showModalBottomSheet(
      context: context,
      backgroundColor: Colors.transparent,
      isScrollControlled: true,
      builder: (context) => LanguageFilterSheet(
        selectedLanguage: _selectedLanguageFilter,
        onSelected: (lang) {
          setState(() => _selectedLanguageFilter = lang);
          _onSearch(_searchController.text);
          Navigator.pop(context);
        },
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return SafeArea(
      child: GestureDetector(
        onTap: () => FocusScope.of(context).unfocus(),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            // Nebula Glass Header
            _buildNebulaHeader(context),

            // Glass Search Bar
            _buildGlassSearchBar(),

            const SizedBox(height: 12),

            // Glass Tab Bar
            _buildGlassTabBar(),

            const SizedBox(height: 12),

            // Content Area
            Expanded(
              child: TabBarView(
                controller: _tabController,
                children: [
                  _buildPeopleTab(),
                  _buildGroupsList(),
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
                AppColors.accent.withOpacity(0.05),
                Colors.transparent,
              ],
            ),
          ),
          child: Row(
            children: [
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    ShaderMask(
                      shaderCallback: (bounds) => LinearGradient(
                        colors: [
                          Colors.white,
                          AppColors.accent.withOpacity(0.9)
                        ],
                      ).createShader(bounds),
                      child: Text(
                        'Discover',
                        style: Theme.of(context)
                            .textTheme
                            .headlineMedium
                            ?.copyWith(
                              color: Colors.white,
                              fontWeight: FontWeight.bold,
                              letterSpacing: -0.5,
                            ),
                      ),
                    ),
                    const SizedBox(height: 4),
                    Row(
                      children: [
                        Container(
                          width: 8,
                          height: 8,
                          decoration: BoxDecoration(
                            gradient: LinearGradient(
                              colors: [AppColors.accent, AppColors.primary],
                            ),
                            shape: BoxShape.circle,
                            boxShadow: [
                              BoxShadow(
                                color: AppColors.accent.withOpacity(0.5),
                                blurRadius: 6,
                                spreadRadius: 1,
                              ),
                            ],
                          ),
                        ),
                        const SizedBox(width: 8),
                        Flexible(
                          child: Text(
                            'Find your perfect language partner',
                            style: TextStyle(
                              color: Colors.white.withOpacity(0.5),
                              fontSize: 13,
                              letterSpacing: 0.2,
                            ),
                            overflow: TextOverflow.ellipsis,
                          ),
                        ),
                      ],
                    ),
                  ],
                ),
              ),
              // Language filter button with glass effect
              _buildGlassFilterButton(),
            ],
          ),
        ),
      ),
    ).animate().fadeIn(duration: 500.ms).slideY(begin: -0.1);
  }

  Widget _buildGlassFilterButton() {
    return GestureDetector(
      onTap: _showLanguageFilter,
      child: ClipRRect(
        borderRadius: BorderRadius.circular(12),
        child: BackdropFilter(
          filter: ImageFilter.blur(sigmaX: 5, sigmaY: 5),
          child: Container(
            padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
            decoration: BoxDecoration(
              gradient: _selectedLanguageFilter != null
                  ? LinearGradient(
                      colors: [
                        AppColors.accent.withOpacity(0.3),
                        AppColors.primary.withOpacity(0.2),
                      ],
                    )
                  : LinearGradient(
                      colors: [
                        Colors.white.withOpacity(0.1),
                        Colors.white.withOpacity(0.05),
                      ],
                    ),
              borderRadius: BorderRadius.circular(12),
              border: Border.all(
                color: _selectedLanguageFilter != null
                    ? AppColors.accent.withOpacity(0.5)
                    : Colors.white.withOpacity(0.1),
              ),
              boxShadow: _selectedLanguageFilter != null
                  ? [
                      BoxShadow(
                        color: AppColors.accent.withOpacity(0.2),
                        blurRadius: 8,
                        spreadRadius: 0,
                      ),
                    ]
                  : null,
            ),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                if (_selectedLanguageFilter != null) ...[
                  Text(
                    LanguageUtils.getFlag(_selectedLanguageFilter),
                    style: const TextStyle(fontSize: 16),
                  ),
                  const SizedBox(width: 6),
                ],
                Icon(
                  Icons.language_rounded,
                  color: _selectedLanguageFilter != null
                      ? AppColors.accent
                      : Colors.white.withOpacity(0.6),
                  size: 20,
                ),
                const SizedBox(width: 4),
                Icon(
                  Icons.keyboard_arrow_down_rounded,
                  color: Colors.white.withOpacity(0.5),
                  size: 18,
                ),
              ],
            ),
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
              border: Border.all(color: Colors.white.withOpacity(0.08)),
            ),
            child: Row(
              children: [
                Icon(
                  Icons.search_rounded,
                  color: AppColors.accent.withOpacity(0.7),
                  size: 20,
                ),
                const SizedBox(width: 10),
                Expanded(
                  child: TextField(
                    controller: _searchController,
                    style: const TextStyle(color: Colors.white, fontSize: 14),
                    onChanged: _onSearch,
                    decoration: InputDecoration(
                      hintText: 'Search by name, interest...',
                      hintStyle: TextStyle(
                        color: Colors.white.withOpacity(0.35),
                        fontSize: 14,
                      ),
                      border: InputBorder.none,
                      contentPadding: const EdgeInsets.symmetric(vertical: 12),
                    ),
                  ),
                ),
                if (_searchController.text.isNotEmpty)
                  Padding(
                    padding: const EdgeInsets.only(right: 8),
                    child: GestureDetector(
                      onTap: () {
                        _searchController.clear();
                        context.read<UserBloc>().add(const ResetUserSearch());
                        setState(() {});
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
              borderRadius: BorderRadius.circular(12),
              border: Border.all(color: Colors.white.withOpacity(0.05)),
            ),
            child: TabBar(
              controller: _tabController,
              onTap: (index) {
                final query = _searchController.text.trim();
                if (index == 0) {
                  if (query.isNotEmpty) {
                    context.read<UserBloc>().add(SearchUsers(query: query));
                  }
                } else {
                  context.read<GroupBloc>().add(DiscoverGroups(
                        language: _selectedLanguageFilter,
                      ));
                }
              },
              indicator: BoxDecoration(
                gradient: LinearGradient(
                  colors: [
                    AppColors.accent,
                    AppColors.primary,
                  ],
                ),
                borderRadius: BorderRadius.circular(9),
                boxShadow: [
                  BoxShadow(
                    color: AppColors.accent.withOpacity(0.3),
                    blurRadius: 8,
                    offset: const Offset(0, 2),
                  ),
                ],
              ),
              indicatorSize: TabBarIndicatorSize.tab,
              dividerColor: Colors.transparent,
              labelColor: Colors.white,
              unselectedLabelColor: Colors.white.withOpacity(0.5),
              labelStyle: const TextStyle(
                fontWeight: FontWeight.w600,
                fontSize: 13,
              ),
              tabs: const [
                Tab(
                  height: 36,
                  child: Row(
                    mainAxisAlignment: MainAxisAlignment.center,
                    children: [
                      Icon(Icons.person_rounded, size: 16),
                      SizedBox(width: 6),
                      Text('People'),
                    ],
                  ),
                ),
                Tab(
                  height: 36,
                  child: Row(
                    mainAxisAlignment: MainAxisAlignment.center,
                    children: [
                      Icon(Icons.groups_rounded, size: 16),
                      SizedBox(width: 6),
                      Text('Groups'),
                    ],
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    ).animate().fadeIn(delay: 150.ms, duration: 500.ms);
  }

  Widget _buildPeopleTab() {
    return BlocBuilder<UserBloc, UserState>(
      builder: (context, state) {
        // Show search prompt if no search has been done yet
        if (state is UserInitial ||
            state is UserProfileLoaded ||
            state is UserProfileUpdated) {
          return _buildSearchPromptState();
        }

        if (state is UserLoading) {
          return _buildLoadingGrid();
        }

        if (state is UserError) {
          return _buildErrorState(
            'Failed to load users',
            () {
              final query = _searchController.text.trim();
              if (query.isNotEmpty) {
                context.read<UserBloc>().add(SearchUsers(query: query));
              } else {
                context.read<UserBloc>().add(const ResetUserSearch());
              }
            },
          );
        }

        if (state is UsersSearchLoaded) {
          if (state.users.isEmpty) {
            return _buildEmptyState(
              Icons.person_search_rounded,
              'No users found',
              'Try different search terms or filters',
            );
          }

          return RefreshIndicator(
            onRefresh: () async {
              final query = _searchController.text.trim();
              if (query.isNotEmpty) {
                context.read<UserBloc>().add(SearchUsers(query: query));
              }
            },
            color: AppColors.primary,
            backgroundColor: AppColors.darkCard,
            child: GridView.builder(
              padding: const EdgeInsets.fromLTRB(8, 0, 8, 100),
              gridDelegate: const SliverGridDelegateWithFixedCrossAxisCount(
                crossAxisCount: 2,
                mainAxisSpacing: 16,
                crossAxisSpacing: 16,
                childAspectRatio: 0.72,
              ),
              itemCount: state.users.length,
              itemBuilder: (context, index) {
                final userId = state.users[index].id;
                return UserCard(
                  user: state.users[index],
                  isPending: _pendingRequests.contains(userId),
                  onConnectionSent: () => _onConnectionSent(userId),
                  onConnectionCancelled: () => _onConnectionCancelled(userId),
                )
                    .animate(delay: (40 * index).ms)
                    .fadeIn()
                    .scale(begin: const Offset(0.95, 0.95));
              },
            ),
          );
        }

        return _buildLoadingGrid();
      },
    );
  }

  Widget _buildGroupsList() {
    return BlocBuilder<GroupBloc, GroupState>(
      builder: (context, state) {
        // Show search prompt for initial state
        if (state is GroupInitial) {
          return _buildGroupsPromptState();
        }

        if (state is GroupLoading) {
          return _buildLoadingList();
        }

        if (state is GroupError) {
          return _buildErrorState(
            'Failed to load groups',
            () => context.read<GroupBloc>().add(DiscoverGroups(
                  language: _selectedLanguageFilter,
                )),
          );
        }

        if (state is DiscoveredGroupsLoaded) {
          if (state.groups.isEmpty) {
            return _buildEmptyState(
              Icons.group_off_rounded,
              'No groups found',
              'Be the first to create a group!',
            );
          }

          return RefreshIndicator(
            onRefresh: () async {
              context.read<GroupBloc>().add(DiscoverGroups(
                    language: _selectedLanguageFilter,
                  ));
            },
            color: AppColors.primary,
            backgroundColor: AppColors.darkCard,
            child: ListView.builder(
              padding: const EdgeInsets.fromLTRB(8, 0, 8, 100),
              itemCount: state.groups.length,
              itemBuilder: (context, index) {
                return GroupCard(group: state.groups[index])
                    .animate(delay: (40 * index).ms)
                    .fadeIn()
                    .slideX(begin: 0.05);
              },
            ),
          );
        }

        // For other states like GroupCreated, GroupDetailsLoaded, etc.
        return _buildGroupsPromptState();
      },
    );
  }

  Widget _buildGroupsPromptState() {
    return SingleChildScrollView(
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 40, vertical: 60),
        child: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          mainAxisSize: MainAxisSize.min,
          children: [
            Container(
              padding: const EdgeInsets.all(24),
              decoration: BoxDecoration(
                gradient: AppColors.primaryGradient.scale(0.3),
                shape: BoxShape.circle,
              ),
              child: const Icon(
                Icons.groups_rounded,
                size: 56,
                color: Colors.white,
              ),
            ),
            const SizedBox(height: 28),
            const Text(
              'Find Language Groups',
              style: TextStyle(
                color: Colors.white,
                fontSize: 20,
                fontWeight: FontWeight.bold,
              ),
            ),
            const SizedBox(height: 12),
            Text(
              'Search for groups or use filters\nto find your community',
              textAlign: TextAlign.center,
              style: TextStyle(
                color: Colors.white.withOpacity(0.5),
                fontSize: 15,
                height: 1.5,
              ),
            ),
            const SizedBox(height: 24),
            GestureDetector(
              onTap: () {
                context.read<GroupBloc>().add(const DiscoverGroups());
              },
              child: Container(
                padding:
                    const EdgeInsets.symmetric(horizontal: 24, vertical: 12),
                decoration: BoxDecoration(
                  gradient: AppColors.primaryGradient,
                  borderRadius: BorderRadius.circular(12),
                ),
                child: const Text(
                  'Browse All Groups',
                  style: TextStyle(
                    color: Colors.white,
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildLoadingGrid() {
    return GridView.builder(
      padding: const EdgeInsets.fromLTRB(8, 0, 8, 100),
      gridDelegate: const SliverGridDelegateWithFixedCrossAxisCount(
        crossAxisCount: 2,
        mainAxisSpacing: 16,
        crossAxisSpacing: 16,
        childAspectRatio: 0.72,
      ),
      itemCount: 6,
      itemBuilder: (context, index) {
        return Container(
          decoration: BoxDecoration(
            color: AppColors.darkCard.withOpacity(0.5),
            borderRadius: BorderRadius.circular(20),
          ),
        )
            .animate(onPlay: (c) => c.repeat())
            .shimmer(duration: 1500.ms, color: Colors.white.withOpacity(0.1));
      },
    );
  }

  Widget _buildLoadingList() {
    return ListView.builder(
      padding: const EdgeInsets.fromLTRB(8, 0, 8, 100),
      itemCount: 5,
      itemBuilder: (context, index) {
        return Container(
          height: 100,
          margin: const EdgeInsets.only(bottom: 12),
          decoration: BoxDecoration(
            color: AppColors.darkCard.withOpacity(0.5),
            borderRadius: BorderRadius.circular(16),
          ),
        )
            .animate(onPlay: (c) => c.repeat())
            .shimmer(duration: 1500.ms, color: Colors.white.withOpacity(0.1));
      },
    );
  }

  Widget _buildEmptyState(IconData icon, String title, String subtitle) {
    return SingleChildScrollView(
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 40, vertical: 60),
        child: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            Container(
              padding: const EdgeInsets.all(20),
              decoration: BoxDecoration(
                color: AppColors.primary.withOpacity(0.1),
                shape: BoxShape.circle,
              ),
              child: Icon(icon,
                  size: 48, color: AppColors.primary.withOpacity(0.6)),
            ),
            const SizedBox(height: 24),
            Text(
              title,
              style: const TextStyle(
                color: Colors.white,
                fontSize: 18,
                fontWeight: FontWeight.w600,
              ),
            ),
            const SizedBox(height: 8),
            Text(
              subtitle,
              textAlign: TextAlign.center,
              style: TextStyle(
                color: Colors.white.withOpacity(0.5),
                fontSize: 14,
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildSearchPromptState() {
    return SingleChildScrollView(
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 40, vertical: 60),
        child: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            Container(
              padding: const EdgeInsets.all(24),
              decoration: BoxDecoration(
                gradient: AppColors.primaryGradient.scale(0.3),
                shape: BoxShape.circle,
              ),
              child: const Icon(
                Icons.search_rounded,
                size: 56,
                color: Colors.white,
              ),
            ),
            const SizedBox(height: 28),
            const Text(
              'Find Language Partners',
              style: TextStyle(
                color: Colors.white,
                fontSize: 20,
                fontWeight: FontWeight.bold,
              ),
            ),
            const SizedBox(height: 12),
            Text(
              'Use the search bar above to find\npeople learning your language',
              textAlign: TextAlign.center,
              style: TextStyle(
                color: Colors.white.withOpacity(0.5),
                fontSize: 15,
                height: 1.5,
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildErrorState(String message, VoidCallback onRetry) {
    return SingleChildScrollView(
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 60),
        child: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            Container(
              padding: const EdgeInsets.all(16),
              decoration: BoxDecoration(
                color: AppColors.error.withOpacity(0.1),
                shape: BoxShape.circle,
              ),
              child: const Icon(Icons.error_outline,
                  color: AppColors.error, size: 40),
            ),
            const SizedBox(height: 20),
            Text(
              message,
              style: TextStyle(color: Colors.white.withOpacity(0.7)),
            ),
            const SizedBox(height: 16),
            OutlinedButton.icon(
              onPressed: onRetry,
              icon: const Icon(Icons.refresh_rounded, size: 18),
              label: const Text('Retry'),
              style: OutlinedButton.styleFrom(
                foregroundColor: AppColors.primary,
                side: const BorderSide(color: AppColors.primary),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
