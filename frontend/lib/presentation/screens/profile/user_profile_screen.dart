import 'dart:ui';
import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import '../../../core/network/api_client.dart';
import '../../../core/theme/app_theme.dart';
import '../../../core/utils/language_utils.dart';
import '../../../core/widgets/app_widgets.dart';
import '../chat/chat_screen.dart';

/// Screen for viewing another user's public profile
/// Design: "Nebula Glass" Aesthetic
class UserProfileScreen extends StatefulWidget {
  final String userId;
  final String? initialDisplayName;
  final String? initialAvatarUrl;

  const UserProfileScreen({
    super.key,
    required this.userId,
    this.initialDisplayName,
    this.initialAvatarUrl,
  });

  @override
  State<UserProfileScreen> createState() => _UserProfileScreenState();
}

class _UserProfileScreenState extends State<UserProfileScreen> {
  Map<String, dynamic>? _userData;
  List<dynamic>? _connections;
  bool _isLoadingProfile = true;
  bool _isLoadingConnections = false;
  String? _profileError;
  String? _connectionsError;
  bool _canViewConnections = false;

  @override
  void initState() {
    super.initState();
    _loadProfile();
  }

  Future<void> _loadProfile() async {
    setState(() {
      _isLoadingProfile = true;
      _profileError = null;
    });

    try {
      final apiClient = context.read<ApiClient>();
      final response = await apiClient.getUserProfile(widget.userId);
      final user = response['user'] as Map<String, dynamic>?;

      if (mounted) {
        setState(() {
          _userData = user;
          _isLoadingProfile = false;
          _canViewConnections = user?['can_view_connections'] ?? false;
        });

        if (_canViewConnections) {
          _loadConnections();
        }
      }
    } catch (e) {
      if (mounted) {
        setState(() {
          _profileError = 'Failed to load profile';
          _isLoadingProfile = false;
        });
      }
    }
  }

  Future<void> _loadConnections() async {
    if (!_canViewConnections) return;

    setState(() {
      _isLoadingConnections = true;
      _connectionsError = null;
    });

    try {
      final apiClient = context.read<ApiClient>();
      final response = await apiClient.getUserConnections(widget.userId);
      final connections = response['connections'] as List<dynamic>?;

      if (mounted) {
        setState(() {
          _connections = connections;
          _isLoadingConnections = false;
        });
      }
    } catch (e) {
      if (mounted) {
        setState(() {
          _connectionsError = 'Failed to load connections';
          _isLoadingConnections = false;
        });
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: Colors.black,
      extendBodyBehindAppBar: true,
      body: Stack(
        children: [
          // 1. Ambient Background Layer
          _buildAmbientBackground(),

          // 2. Main Scroll View
          CustomScrollView(
            physics: const BouncingScrollPhysics(),
            slivers: [
              _buildModernAppBar(),
              if (_isLoadingProfile)
                const SliverFillRemaining(
                  child: Center(
                    child: CircularProgressIndicator(color: AppColors.primary),
                  ),
                )
              else if (_profileError != null)
                _buildErrorState()
              else
                SliverToBoxAdapter(
                  child: Padding(
                    padding: const EdgeInsets.symmetric(horizontal: 20.0),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        const SizedBox(height: 20),
                        _buildStatsRow(),
                        const SizedBox(height: 30),
                        _buildSectionTitle('Languages', Icons.translate),
                        const SizedBox(height: 16),
                        _buildHorizontalLanguages(),
                        const SizedBox(height: 30),
                        _buildBioCard(),
                        const SizedBox(height: 30),
                        if ((_userData?['interests'] as List?)?.isNotEmpty ??
                            false) ...[
                          _buildSectionTitle(
                              'Passions', Icons.local_fire_department_rounded),
                          const SizedBox(height: 16),
                          _buildInterestsCloud(),
                          const SizedBox(height: 30),
                        ],
                        _buildSectionTitle('Network', Icons.hub_rounded),
                        const SizedBox(height: 16),
                        _buildConnectionsGlassList(),
                        const SizedBox(height: 120),
                      ],
                    ),
                  ),
                ),
            ],
          ),
        ],
      ),
      floatingActionButton: _buildModernFAB(),
      floatingActionButtonLocation: FloatingActionButtonLocation.centerFloat,
    );
  }

  Widget _buildAmbientBackground() {
    return Positioned.fill(
      child: Container(
        decoration: BoxDecoration(
          gradient: RadialGradient(
            center: const Alignment(-0.5, -0.6),
            radius: 1.5,
            colors: [
              AppColors.primary.withOpacity(0.3),
              AppColors.darkBackground,
              Colors.black,
            ],
          ),
        ),
        child: BackdropFilter(
          filter: ImageFilter.blur(sigmaX: 30, sigmaY: 30),
          child: Container(color: Colors.transparent),
        ),
      ),
    );
  }

  Widget _buildModernAppBar() {
    final displayName = _userData?['display_name'] ??
        widget.initialDisplayName ??
        _userData?['username'] ??
        'User';
    final avatarUrl =
        _userData?['profile_picture_url'] ?? widget.initialAvatarUrl;
    final isOnline = _userData?['is_online'] ?? false;
    final lastSeen = _userData?['last_seen'];

    return SliverAppBar(
      expandedHeight: 380,
      pinned: true,
      backgroundColor: Colors.transparent,
      elevation: 0,
      stretch: true,
      leading: Container(
        margin: const EdgeInsets.all(8),
        decoration: BoxDecoration(
          color: Colors.black.withOpacity(0.2),
          shape: BoxShape.circle,
        ),
        child: IconButton(
          icon: const Icon(Icons.arrow_back_ios_new, size: 18),
          onPressed: () => Navigator.pop(context),
        ),
      ),
      actions: [
        Container(
          margin: const EdgeInsets.all(8),
          decoration: BoxDecoration(
            color: Colors.black.withOpacity(0.2),
            shape: BoxShape.circle,
          ),
          child: IconButton(
            icon: const Icon(Icons.more_horiz),
            onPressed: () => _showMoreOptions(),
          ),
        ),
      ],
      flexibleSpace: FlexibleSpaceBar(
        background: Stack(
          alignment: Alignment.center,
          fit: StackFit.expand,
          children: [
            // Subtle Gradient Overlay
            Container(
              decoration: BoxDecoration(
                gradient: LinearGradient(
                  begin: Alignment.topCenter,
                  end: Alignment.bottomCenter,
                  colors: [
                    Colors.transparent,
                    Colors.black.withOpacity(0.8),
                  ],
                  stops: const [0.6, 1.0],
                ),
              ),
            ),
            // Profile Content
            Padding(
              padding: const EdgeInsets.only(top: 80, bottom: 20),
              child: Column(
                mainAxisAlignment: MainAxisAlignment.center,
                children: [
                  // Glowing Avatar
                  Container(
                    decoration: BoxDecoration(
                      shape: BoxShape.circle,
                      boxShadow: [
                        BoxShadow(
                          color: isOnline
                              ? AppColors.success.withOpacity(0.4)
                              : AppColors.primary.withOpacity(0.2),
                          blurRadius: 30,
                          spreadRadius: 5,
                        )
                      ],
                    ),
                    child: Stack(
                      children: [
                        UserAvatar(
                          name: displayName,
                          imageUrl: avatarUrl,
                          size: 110,
                          showBorder: false,
                        ),
                        if (isOnline)
                          Positioned(
                            right: 4,
                            bottom: 4,
                            child: Container(
                              padding: const EdgeInsets.all(4),
                              decoration: const BoxDecoration(
                                color: Colors.black,
                                shape: BoxShape.circle,
                              ),
                              child: Container(
                                width: 18,
                                height: 18,
                                decoration: BoxDecoration(
                                  color: AppColors.success,
                                  shape: BoxShape.circle,
                                  border:
                                      Border.all(color: Colors.white, width: 2),
                                ),
                              ),
                            ),
                          ),
                      ],
                    ),
                  ),
                  const SizedBox(height: 20),
                  // Name with Gradient Text
                  ShaderMask(
                    shaderCallback: (bounds) => LinearGradient(
                      colors: [Colors.white, Colors.white.withOpacity(0.8)],
                      begin: Alignment.topCenter,
                      end: Alignment.bottomCenter,
                    ).createShader(bounds),
                    child: Text(
                      displayName,
                      textAlign: TextAlign.center,
                      style: const TextStyle(
                        color: Colors.white,
                        fontSize: 32,
                        fontWeight: FontWeight.w800,
                        letterSpacing: -0.5,
                      ),
                    ),
                  ),
                  if (_userData?['username'] != null)
                    Padding(
                      padding: const EdgeInsets.only(top: 4),
                      child: Text(
                        '@${_userData!['username']}',
                        style: TextStyle(
                          color: Colors.white.withOpacity(0.5),
                          fontSize: 16,
                          fontWeight: FontWeight.w500,
                        ),
                      ),
                    ),
                  const SizedBox(height: 16),
                  // Status Pill
                  if (!isOnline && lastSeen != null)
                    Container(
                      padding: const EdgeInsets.symmetric(
                          horizontal: 16, vertical: 8),
                      decoration: BoxDecoration(
                        color: Colors.white.withOpacity(0.08),
                        borderRadius: BorderRadius.circular(20),
                        border:
                            Border.all(color: Colors.white.withOpacity(0.1)),
                      ),
                      child: Row(
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          Icon(Icons.access_time_filled,
                              size: 14, color: Colors.white.withOpacity(0.5)),
                          const SizedBox(width: 6),
                          Text(
                            'Seen ${_formatLastSeen(lastSeen)}',
                            style: TextStyle(
                              color: Colors.white.withOpacity(0.7),
                              fontSize: 12,
                              fontWeight: FontWeight.w600,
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
    );
  }

  Widget _buildStatsRow() {
    final connectionStatus = _userData?['connection_status'];
    final learningCount =
        (_userData?['learning_languages'] as List?)?.length ?? 0;
    final connectionsCount =
        _canViewConnections ? (_connections?.length ?? 0) : null;

    return Container(
      padding: const EdgeInsets.symmetric(vertical: 20),
      decoration: BoxDecoration(
        color: Colors.white.withOpacity(0.03),
        borderRadius: BorderRadius.circular(24),
        border: Border.all(color: Colors.white.withOpacity(0.05)),
      ),
      child: Row(
        mainAxisAlignment: MainAxisAlignment.spaceEvenly,
        children: [
          _buildStatItem('Learning', '$learningCount', 'Langs'),
          Container(height: 30, width: 1, color: Colors.white.withOpacity(0.1)),
          _buildStatItem('Status',
              connectionStatus == 'connected' ? 'Friends' : 'Guest', '',
              active: connectionStatus == 'connected'),
          if (connectionsCount != null) ...[
            Container(
                height: 30, width: 1, color: Colors.white.withOpacity(0.1)),
            _buildStatItem('Network', '$connectionsCount', ''),
          ],
        ],
      ),
    );
  }

  Widget _buildStatItem(String label, String value, String suffix,
      {bool active = false}) {
    return Column(
      children: [
        Row(
          crossAxisAlignment: CrossAxisAlignment.end,
          children: [
            Text(
              value,
              style: TextStyle(
                color: active ? AppColors.success : Colors.white,
                fontSize: 20,
                fontWeight: FontWeight.bold,
              ),
            ),
            if (suffix.isNotEmpty)
              Padding(
                padding: const EdgeInsets.only(bottom: 2, left: 4),
                child: Text(
                  suffix,
                  style: TextStyle(
                    color: Colors.white.withOpacity(0.5),
                    fontSize: 12,
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ),
          ],
        ),
        const SizedBox(height: 4),
        Text(
          label.toUpperCase(),
          style: TextStyle(
            color: Colors.white.withOpacity(0.4),
            fontSize: 10,
            letterSpacing: 1.2,
            fontWeight: FontWeight.w600,
          ),
        ),
      ],
    );
  }

  Widget _buildHorizontalLanguages() {
    final nativeLanguage = _userData?['native_language'];
    final learningLanguages =
        (_userData?['learning_languages'] as List?)?.cast<String>() ?? [];
    final fluencyLevels =
        _userData?['fluency_levels'] as Map<String, dynamic>? ?? {};

    if (nativeLanguage == null && learningLanguages.isEmpty) {
      return const SizedBox.shrink();
    }

    return Wrap(
      spacing: 8,
      runSpacing: 8,
      children: [
        if (nativeLanguage != null)
          _buildLanguageChip(nativeLanguage, 'Native', fluencyLevels,
              isNative: true),
        ...learningLanguages.map((lang) {
          return _buildLanguageChip(lang, 'Learning', fluencyLevels);
        }),
      ],
    );
  }

  Widget _buildLanguageChip(
      String langCode, String type, Map<String, dynamic> levels,
      {bool isNative = false}) {
    final level =
        isNative ? 'native' : (levels[langCode]?.toString() ?? 'beginner');
    final stars = _getLevelStars(level);

    return ClipRRect(
      borderRadius: BorderRadius.circular(10),
      child: BackdropFilter(
        filter: ImageFilter.blur(sigmaX: 10, sigmaY: 10),
        child: Container(
          padding: const EdgeInsets.all(6),
          decoration: BoxDecoration(
            color: isNative
                ? AppColors.primary.withOpacity(0.15)
                : Colors.white.withOpacity(0.08),
            borderRadius: BorderRadius.circular(10),
            border: Border.all(
              width: 1,
              color: isNative
                  ? AppColors.primary.withOpacity(0.3)
                  : Colors.white.withOpacity(0.1),
            ),
          ),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Text(
                    LanguageUtils.getFlag(langCode),
                    style: const TextStyle(fontSize: 14),
                  ),
                  const SizedBox(width: 4),
                  Text(
                    langCode.toUpperCase(),
                    style: TextStyle(
                      color: isNative ? AppColors.primary : Colors.white,
                      fontWeight: FontWeight.bold,
                      fontSize: 10,
                      letterSpacing: 0.5,
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 2),
              Row(
                mainAxisSize: MainAxisSize.min,
                children: List.generate(5, (i) {
                  return Icon(
                    i < stars ? Icons.star_rounded : Icons.star_outline_rounded,
                    size: 8,
                    color: isNative
                        ? AppColors.primary
                        : (i < stars
                            ? Colors.amber
                            : Colors.white.withOpacity(0.3)),
                  );
                }),
              ),
            ],
          ),
        ),
      ),
    );
  }

  int _getLevelStars(String level) {
    switch (level.toLowerCase()) {
      case 'native':
        return 5;
      case 'fluent':
        return 4;
      case 'advanced':
        return 4;
      case 'intermediate':
        return 3;
      case 'elementary':
        return 2;
      case 'beginner':
      default:
        return 1;
    }
  }

  Widget _buildBioCard() {
    final bio = _userData?['bio'];
    if (bio == null || bio.isEmpty) return const SizedBox.shrink();

    return ClipRRect(
      borderRadius: BorderRadius.circular(24),
      child: BackdropFilter(
        filter: ImageFilter.blur(sigmaX: 10, sigmaY: 10),
        child: Container(
          width: double.infinity,
          padding: const EdgeInsets.all(24),
          decoration: BoxDecoration(
            color: Colors.white.withOpacity(0.05),
            border: Border.all(color: Colors.white.withOpacity(0.05)),
            borderRadius: BorderRadius.circular(24),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              const Icon(Icons.format_quote_rounded,
                  color: AppColors.accent, size: 30),
              const SizedBox(height: 8),
              Text(
                bio,
                style: TextStyle(
                  color: Colors.white.withOpacity(0.9),
                  fontSize: 16,
                  height: 1.6,
                  fontStyle: FontStyle.italic,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _buildInterestsCloud() {
    final interests = (_userData?['interests'] as List?)?.cast<String>() ?? [];

    return Wrap(
      spacing: 8,
      runSpacing: 12,
      children: interests.map((interest) {
        return Container(
          padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 10),
          decoration: BoxDecoration(
            gradient: LinearGradient(
              colors: [
                const Color(0xFFEC4899).withOpacity(0.2),
                const Color(0xFF8B5CF6).withOpacity(0.2),
              ],
            ),
            borderRadius: BorderRadius.circular(30),
            border: Border.all(color: Colors.white.withOpacity(0.1)),
          ),
          child: Text(
            '#$interest',
            style: const TextStyle(
              color: Colors.white,
              fontSize: 13,
              fontWeight: FontWeight.w600,
            ),
          ),
        );
      }).toList(),
    );
  }

  Widget _buildConnectionsGlassList() {
    if (!_canViewConnections) {
      return Container(
        padding: const EdgeInsets.all(30),
        decoration: BoxDecoration(
          color: Colors.white.withOpacity(0.03),
          borderRadius: BorderRadius.circular(20),
          border: Border.all(color: Colors.white.withOpacity(0.05)),
        ),
        child: Column(
          children: [
            Icon(Icons.lock_outline_rounded,
                size: 40, color: Colors.white.withOpacity(0.2)),
            const SizedBox(height: 12),
            Text(
              'Private Network',
              style: TextStyle(
                color: Colors.white.withOpacity(0.4),
                fontWeight: FontWeight.w600,
              ),
            )
          ],
        ),
      );
    }

    if (_isLoadingConnections) {
      return const Center(child: CircularProgressIndicator(strokeWidth: 2));
    }

    if (_connectionsError != null) {
      return Container(
        padding: const EdgeInsets.all(20),
        decoration: BoxDecoration(
          color: Colors.white.withOpacity(0.03),
          borderRadius: BorderRadius.circular(20),
        ),
        child: Column(
          children: [
            Text(
              _connectionsError!,
              style: TextStyle(color: Colors.white.withOpacity(0.5)),
            ),
            TextButton(
              onPressed: _loadConnections,
              child: const Text('Retry'),
            ),
          ],
        ),
      );
    }

    if (_connections == null || _connections!.isEmpty) {
      return Text(
        'No connections yet',
        style: TextStyle(color: Colors.white.withOpacity(0.4)),
      );
    }

    return Column(
      children: _connections!.take(5).map((conn) {
        final user = conn['user'] as Map<String, dynamic>?;
        if (user == null) return const SizedBox.shrink();

        final displayName = user['display_name'] ?? user['username'] ?? 'User';
        final avatarUrl = user['profile_picture_url'];
        final lang = user['native_language'];
        final isOnline = user['is_online'] ?? false;

        return Padding(
          padding: const EdgeInsets.only(bottom: 12),
          child: InkWell(
            onTap: () => Navigator.push(
              context,
              MaterialPageRoute(
                builder: (_) => UserProfileScreen(
                  userId: user['id'],
                  initialDisplayName: displayName,
                  initialAvatarUrl: avatarUrl,
                ),
              ),
            ),
            borderRadius: BorderRadius.circular(16),
            child: Container(
              padding: const EdgeInsets.all(12),
              decoration: BoxDecoration(
                color: Colors.white.withOpacity(0.05),
                borderRadius: BorderRadius.circular(16),
              ),
              child: Row(
                children: [
                  Stack(
                    children: [
                      UserAvatar(
                          name: displayName, imageUrl: avatarUrl, size: 50),
                      if (isOnline)
                        Positioned(
                          right: 0,
                          bottom: 0,
                          child: Container(
                            width: 14,
                            height: 14,
                            decoration: BoxDecoration(
                              color: AppColors.success,
                              shape: BoxShape.circle,
                              border: Border.all(
                                  color: AppColors.darkBackground, width: 2),
                            ),
                          ),
                        ),
                    ],
                  ),
                  const SizedBox(width: 16),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          displayName,
                          style: const TextStyle(
                            color: Colors.white,
                            fontWeight: FontWeight.bold,
                            fontSize: 16,
                          ),
                        ),
                        if (lang != null)
                          Text(
                            '${LanguageUtils.getFlag(lang)} ${LanguageUtils.getName(lang)}',
                            style: TextStyle(
                              color: Colors.white.withOpacity(0.5),
                              fontSize: 13,
                            ),
                          ),
                      ],
                    ),
                  ),
                  Container(
                    padding: const EdgeInsets.all(8),
                    decoration: BoxDecoration(
                      color: Colors.white.withOpacity(0.05),
                      shape: BoxShape.circle,
                    ),
                    child: const Icon(Icons.arrow_forward_ios_rounded,
                        size: 12, color: Colors.white),
                  )
                ],
              ),
            ),
          ),
        );
      }).toList(),
    );
  }

  Widget _buildSectionTitle(String title, IconData icon) {
    return Row(
      children: [
        Icon(icon, color: AppColors.accent, size: 20),
        const SizedBox(width: 10),
        Text(
          title.toUpperCase(),
          style: const TextStyle(
            color: Colors.white,
            fontWeight: FontWeight.bold,
            fontSize: 14,
            letterSpacing: 1.0,
          ),
        ),
      ],
    );
  }

  Widget? _buildModernFAB() {
    if (_userData == null) return null;
    final connectionStatus = _userData!['connection_status'] ?? 'none';

    if (connectionStatus == 'connected') {
      return Container(
        margin: const EdgeInsets.only(bottom: 10),
        child: ClipRRect(
          borderRadius: BorderRadius.circular(30),
          child: BackdropFilter(
            filter: ImageFilter.blur(sigmaX: 10, sigmaY: 10),
            child: Material(
              color: Colors.transparent,
              child: InkWell(
                onTap: () {
                  final displayName = _userData!['display_name'] ??
                      _userData!['username'] ??
                      'User';
                  final avatarUrl = _userData!['profile_picture_url'] ?? '';
                  final isOnline = _userData!['is_online'] ?? false;
                  final chatId = _userData!['chat_id'] as String?;

                  Navigator.push(
                    context,
                    MaterialPageRoute(
                      builder: (_) => ChatScreen(
                        chatId: chatId,
                        userId: chatId == null || chatId.isEmpty
                            ? widget.userId
                            : null,
                        userName: displayName,
                        userAvatar: avatarUrl,
                        isOnline: isOnline,
                      ),
                    ),
                  );
                },
                child: Container(
                  padding:
                      const EdgeInsets.symmetric(horizontal: 32, vertical: 16),
                  decoration: BoxDecoration(
                    gradient: LinearGradient(
                      colors: [AppColors.primary, AppColors.accent],
                      begin: Alignment.topLeft,
                      end: Alignment.bottomRight,
                    ),
                    borderRadius: BorderRadius.circular(30),
                    boxShadow: [
                      BoxShadow(
                        color: AppColors.primary.withOpacity(0.4),
                        blurRadius: 20,
                        offset: const Offset(0, 8),
                      )
                    ],
                  ),
                  child: const Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Icon(Icons.chat_bubble_outline_rounded,
                          color: Colors.white),
                      SizedBox(width: 12),
                      Text(
                        'Start Conversation',
                        style: TextStyle(
                          color: Colors.white,
                          fontSize: 16,
                          fontWeight: FontWeight.bold,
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

    // TODO: Add connect button for non-connected users
    return null;
  }

  Widget _buildErrorState() {
    return SliverFillRemaining(
      child: Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(Icons.cloud_off_rounded,
                size: 64, color: Colors.white.withOpacity(0.2)),
            const SizedBox(height: 16),
            Text(
              _profileError!,
              style: TextStyle(color: Colors.white.withOpacity(0.5)),
            ),
            const SizedBox(height: 16),
            TextButton(
              onPressed: _loadProfile,
              child: const Text('Try Again',
                  style: TextStyle(color: AppColors.primary)),
            ),
          ],
        ),
      ),
    );
  }

  void _showMoreOptions() {
    showModalBottomSheet(
      context: context,
      backgroundColor: Colors.transparent,
      builder: (context) => Container(
        margin: const EdgeInsets.all(16),
        decoration: BoxDecoration(
          color: const Color(0xFF1A1A1A),
          borderRadius: BorderRadius.circular(24),
          border: Border.all(color: Colors.white.withOpacity(0.1)),
        ),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Container(
              width: 40,
              height: 4,
              margin: const EdgeInsets.only(top: 16, bottom: 24),
              decoration: BoxDecoration(
                color: Colors.white.withOpacity(0.2),
                borderRadius: BorderRadius.circular(2),
              ),
            ),
            _buildOptionTile(Icons.ios_share_rounded, 'Share Profile'),
            _buildOptionTile(Icons.block_rounded, 'Block User',
                color: Colors.redAccent),
            _buildOptionTile(Icons.flag_rounded, 'Report User',
                color: Colors.orangeAccent),
            const SizedBox(height: 24),
          ],
        ),
      ),
    );
  }

  Widget _buildOptionTile(IconData icon, String text, {Color? color}) {
    return ListTile(
      leading: Container(
        padding: const EdgeInsets.all(8),
        decoration: BoxDecoration(
          color: (color ?? Colors.white).withOpacity(0.1),
          shape: BoxShape.circle,
        ),
        child: Icon(icon, color: color ?? Colors.white, size: 20),
      ),
      title: Text(text,
          style: TextStyle(
              color: color ?? Colors.white, fontWeight: FontWeight.w600)),
      onTap: () => Navigator.pop(context),
    );
  }

  String _formatLastSeen(String lastSeen) {
    try {
      final date = DateTime.parse(lastSeen);
      final now = DateTime.now();
      final diff = now.difference(date);
      if (diff.inMinutes < 1) return 'now';
      if (diff.inMinutes < 60) return '${diff.inMinutes}m';
      if (diff.inHours < 24) return '${diff.inHours}h';
      if (diff.inDays < 7) return '${diff.inDays}d';
      return '${date.day}/${date.month}';
    } catch (_) {
      return '';
    }
  }

  String _capitalizeLevel(String level) {
    if (level.isEmpty) return level;
    return level[0].toUpperCase() + level.substring(1);
  }
}
