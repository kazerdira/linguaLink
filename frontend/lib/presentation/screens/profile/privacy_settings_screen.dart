import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import '../../../core/network/api_client.dart';
import '../../../core/theme/app_theme.dart';
import '../../../domain/entities/user.dart';
import '../../bloc/auth/bloc.dart';
import 'blocked_users_screen.dart';

class PrivacySettingsScreen extends StatefulWidget {
  const PrivacySettingsScreen({super.key});

  @override
  State<PrivacySettingsScreen> createState() => _PrivacySettingsScreenState();
}

class _PrivacySettingsScreenState extends State<PrivacySettingsScreen> {
  late PrivacySettings _settings;
  bool _isLoading = false;
  bool _hasChanges = false;

  @override
  void initState() {
    super.initState();
    final user = context.read<AuthBloc>().state.user;
    _settings = user?.privacySettings ?? const PrivacySettings();
  }

  void _updateSettings(PrivacySettings newSettings) {
    setState(() {
      _settings = newSettings;
      _hasChanges = true;
    });
  }

  Future<void> _saveSettings() async {
    setState(() => _isLoading = true);

    try {
      final apiClient = context.read<ApiClient>();
      await apiClient.updatePrivacySettings(
        profileVisibility: _settings.profileVisibility.toJson(),
        onlineStatusVisibility: _settings.onlineStatusVisibility.toJson(),
        lastSeenVisibility: _settings.lastSeenVisibility.toJson(),
        availabilityVisibility: _settings.availabilityVisibility.toJson(),
        connectionsVisibility: _settings.connectionsVisibility.toJson(),
        sendSeenReceipts: _settings.sendSeenReceipts,
        sendTypingIndicator: _settings.sendTypingIndicator,
        allowMessageForwarding: _settings.allowMessageForwarding,
      );

      // Update local user state
      final currentUser = context.read<AuthBloc>().state.user;
      if (currentUser != null) {
        final updatedUser = currentUser.copyWith(privacySettings: _settings);
        context.read<AuthBloc>().add(AuthUpdateUser(updatedUser));
      }

      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(
            content: Text('Privacy settings saved!'),
            backgroundColor: AppColors.success,
          ),
        );
        Navigator.pop(context, true);
      }
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text('Failed to save: ${e.toString()}'),
            backgroundColor: AppColors.error,
          ),
        );
      }
    } finally {
      if (mounted) setState(() => _isLoading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: AppColors.darkBackground,
      appBar: AppBar(
        backgroundColor: Colors.transparent,
        elevation: 0,
        leading: IconButton(
          onPressed: () => Navigator.pop(context),
          icon: Container(
            padding: const EdgeInsets.all(8),
            decoration: BoxDecoration(
              color: Colors.white.withOpacity(0.1),
              borderRadius: BorderRadius.circular(10),
            ),
            child: const Icon(Icons.arrow_back_rounded, color: Colors.white),
          ),
        ),
        title: const Text(
          'Privacy & Security',
          style: TextStyle(
            color: Colors.white,
            fontWeight: FontWeight.bold,
          ),
        ),
        actions: [
          if (_hasChanges)
            Padding(
              padding: const EdgeInsets.only(right: 16),
              child: TextButton(
                onPressed: _isLoading ? null : _saveSettings,
                child: _isLoading
                    ? const SizedBox(
                        width: 20,
                        height: 20,
                        child: CircularProgressIndicator(
                          strokeWidth: 2,
                          color: AppColors.primary,
                        ),
                      )
                    : const Text(
                        'Save',
                        style: TextStyle(
                          color: AppColors.primary,
                          fontWeight: FontWeight.bold,
                          fontSize: 16,
                        ),
                      ),
              ),
            ),
        ],
      ),
      body: SingleChildScrollView(
        padding: const EdgeInsets.all(20),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            // Header illustration
            Center(
              child: Container(
                padding: const EdgeInsets.all(20),
                decoration: BoxDecoration(
                  gradient: LinearGradient(
                    colors: [
                      const Color(0xFF3B82F6).withOpacity(0.2),
                      const Color(0xFF1D4ED8).withOpacity(0.1),
                    ],
                  ),
                  shape: BoxShape.circle,
                ),
                child: const Icon(
                  Icons.shield_rounded,
                  color: Color(0xFF3B82F6),
                  size: 48,
                ),
              ),
            ),
            const SizedBox(height: 12),
            Center(
              child: Text(
                'Control your privacy',
                style: TextStyle(
                  color: Colors.white.withOpacity(0.6),
                  fontSize: 14,
                ),
              ),
            ),
            const SizedBox(height: 32),

            // ═══════════════════════════════════════════════════════════════
            // PROFILE VISIBILITY
            // ═══════════════════════════════════════════════════════════════
            _buildSectionHeader(
              'Profile Visibility',
              Icons.visibility_rounded,
              const Color(0xFF8B5CF6),
            ),
            const SizedBox(height: 12),
            _buildSettingsCard([
              _buildVisibilityTile(
                icon: Icons.person_rounded,
                title: 'Profile',
                subtitle: 'Who can see your profile',
                value: _settings.profileVisibility,
                onChanged: (val) =>
                    _updateSettings(_settings.copyWith(profileVisibility: val)),
              ),
              _buildDivider(),
              _buildVisibilityTile(
                icon: Icons.circle,
                title: 'Online Status',
                subtitle: 'Who can see when you\'re online',
                value: _settings.onlineStatusVisibility,
                onChanged: (val) => _updateSettings(
                    _settings.copyWith(onlineStatusVisibility: val)),
              ),
              _buildDivider(),
              _buildVisibilityTile(
                icon: Icons.access_time_rounded,
                title: 'Last Seen',
                subtitle: 'Who can see your last active time',
                value: _settings.lastSeenVisibility,
                onChanged: (val) => _updateSettings(
                    _settings.copyWith(lastSeenVisibility: val)),
              ),
              _buildDivider(),
              _buildVisibilityTile(
                icon: Icons.people_rounded,
                title: 'Connections',
                subtitle: 'Who can see your connections list',
                value: _settings.connectionsVisibility,
                onChanged: (val) => _updateSettings(
                    _settings.copyWith(connectionsVisibility: val)),
              ),
            ]),

            const SizedBox(height: 28),

            // ═══════════════════════════════════════════════════════════════
            // MESSAGING PRIVACY
            // ═══════════════════════════════════════════════════════════════
            _buildSectionHeader(
              'Messaging',
              Icons.chat_rounded,
              const Color(0xFF10B981),
            ),
            const SizedBox(height: 12),
            _buildSettingsCard([
              _buildToggleTile(
                icon: Icons.done_all_rounded,
                title: 'Read Receipts',
                subtitle: 'Let others know when you\'ve read their messages',
                value: _settings.sendSeenReceipts,
                onChanged: (val) =>
                    _updateSettings(_settings.copyWith(sendSeenReceipts: val)),
              ),
              _buildDivider(),
              _buildToggleTile(
                icon: Icons.edit_rounded,
                title: 'Typing Indicator',
                subtitle: 'Show when you\'re typing a message',
                value: _settings.sendTypingIndicator,
                onChanged: (val) => _updateSettings(
                    _settings.copyWith(sendTypingIndicator: val)),
              ),
              _buildDivider(),
              _buildToggleTile(
                icon: Icons.forward_rounded,
                title: 'Message Forwarding',
                subtitle: 'Allow others to forward your messages',
                value: _settings.allowMessageForwarding,
                onChanged: (val) => _updateSettings(
                    _settings.copyWith(allowMessageForwarding: val)),
              ),
            ]),

            const SizedBox(height: 28),

            // ═══════════════════════════════════════════════════════════════
            // SECURITY (Info only for now)
            // ═══════════════════════════════════════════════════════════════
            _buildSectionHeader(
              'Security',
              Icons.lock_rounded,
              const Color(0xFFF59E0B),
            ),
            const SizedBox(height: 12),
            _buildSettingsCard([
              _buildInfoTile(
                icon: Icons.block_rounded,
                title: 'Blocked Users',
                subtitle: 'Manage users you\'ve blocked',
                onTap: () {
                  Navigator.push(
                    context,
                    MaterialPageRoute(
                      builder: (_) => const BlockedUsersScreen(),
                    ),
                  );
                },
              ),
              _buildDivider(),
              _buildInfoTile(
                icon: Icons.password_rounded,
                title: 'Change Password',
                subtitle: 'Update your account password',
                onTap: () {
                  ScaffoldMessenger.of(context).showSnackBar(
                    const SnackBar(
                      content: Text('Password change coming soon!'),
                      backgroundColor: AppColors.primary,
                    ),
                  );
                },
              ),
              _buildDivider(),
              _buildInfoTile(
                icon: Icons.security_rounded,
                title: 'Two-Factor Authentication',
                subtitle: 'Add an extra layer of security',
                comingSoon: true,
                onTap: () {},
              ),
              _buildDivider(),
              _buildInfoTile(
                icon: Icons.devices_rounded,
                title: 'Active Sessions',
                subtitle: 'Manage devices logged into your account',
                comingSoon: true,
                onTap: () {},
              ),
            ]),

            const SizedBox(height: 40),
          ],
        ),
      ),
    );
  }

  Widget _buildSectionHeader(String title, IconData icon, Color color) {
    return Row(
      children: [
        Container(
          padding: const EdgeInsets.all(8),
          decoration: BoxDecoration(
            color: color.withOpacity(0.15),
            borderRadius: BorderRadius.circular(8),
          ),
          child: Icon(icon, color: color, size: 18),
        ),
        const SizedBox(width: 12),
        Text(
          title,
          style: const TextStyle(
            color: Colors.white,
            fontSize: 16,
            fontWeight: FontWeight.bold,
          ),
        ),
      ],
    );
  }

  Widget _buildSettingsCard(List<Widget> children) {
    return Container(
      decoration: BoxDecoration(
        color: AppColors.darkCard,
        borderRadius: BorderRadius.circular(16),
        border: Border.all(color: Colors.white.withOpacity(0.05)),
      ),
      child: Column(children: children),
    );
  }

  Widget _buildVisibilityTile({
    required IconData icon,
    required String title,
    required String subtitle,
    required ProfileVisibility value,
    required ValueChanged<ProfileVisibility> onChanged,
  }) {
    return InkWell(
      onTap: () => _showVisibilityPicker(title, value, onChanged),
      borderRadius: BorderRadius.circular(12),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Row(
          children: [
            Container(
              padding: const EdgeInsets.all(10),
              decoration: BoxDecoration(
                color: AppColors.primary.withOpacity(0.15),
                borderRadius: BorderRadius.circular(10),
              ),
              child: Icon(
                icon,
                color: AppColors.primary,
                size: 20,
              ),
            ),
            const SizedBox(width: 14),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    title,
                    style: const TextStyle(
                      color: Colors.white,
                      fontSize: 15,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                  const SizedBox(height: 2),
                  Text(
                    subtitle,
                    style: TextStyle(
                      color: Colors.white.withOpacity(0.5),
                      fontSize: 12,
                    ),
                  ),
                ],
              ),
            ),
            Container(
              padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
              decoration: BoxDecoration(
                color: Colors.white.withOpacity(0.08),
                borderRadius: BorderRadius.circular(8),
              ),
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Text(
                    value.displayName,
                    style: TextStyle(
                      color: Colors.white.withOpacity(0.8),
                      fontSize: 12,
                      fontWeight: FontWeight.w500,
                    ),
                  ),
                  const SizedBox(width: 4),
                  Icon(
                    Icons.keyboard_arrow_down_rounded,
                    color: Colors.white.withOpacity(0.5),
                    size: 16,
                  ),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildToggleTile({
    required IconData icon,
    required String title,
    required String subtitle,
    required bool value,
    required ValueChanged<bool> onChanged,
  }) {
    return Padding(
      padding: const EdgeInsets.all(16),
      child: Row(
        children: [
          Container(
            padding: const EdgeInsets.all(10),
            decoration: BoxDecoration(
              color: value
                  ? AppColors.success.withOpacity(0.15)
                  : Colors.white.withOpacity(0.08),
              borderRadius: BorderRadius.circular(10),
            ),
            child: Icon(
              icon,
              color: value ? AppColors.success : Colors.white.withOpacity(0.5),
              size: 20,
            ),
          ),
          const SizedBox(width: 14),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  title,
                  style: const TextStyle(
                    color: Colors.white,
                    fontSize: 15,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                const SizedBox(height: 2),
                Text(
                  subtitle,
                  style: TextStyle(
                    color: Colors.white.withOpacity(0.5),
                    fontSize: 12,
                  ),
                ),
              ],
            ),
          ),
          Switch(
            value: value,
            onChanged: onChanged,
            activeColor: AppColors.success,
            activeTrackColor: AppColors.success.withOpacity(0.3),
            inactiveThumbColor: Colors.white.withOpacity(0.5),
            inactiveTrackColor: Colors.white.withOpacity(0.1),
          ),
        ],
      ),
    );
  }

  Widget _buildInfoTile({
    required IconData icon,
    required String title,
    required String subtitle,
    required VoidCallback onTap,
    bool comingSoon = false,
  }) {
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(12),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Row(
          children: [
            Container(
              padding: const EdgeInsets.all(10),
              decoration: BoxDecoration(
                color: Colors.white.withOpacity(0.08),
                borderRadius: BorderRadius.circular(10),
              ),
              child: Icon(
                icon,
                color: Colors.white.withOpacity(0.5),
                size: 20,
              ),
            ),
            const SizedBox(width: 14),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    children: [
                      Flexible(
                        child: Text(
                          title,
                          style: const TextStyle(
                            color: Colors.white,
                            fontSize: 15,
                            fontWeight: FontWeight.w600,
                          ),
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                      if (comingSoon) ...[
                        const SizedBox(width: 8),
                        Container(
                          padding: const EdgeInsets.symmetric(
                              horizontal: 6, vertical: 2),
                          decoration: BoxDecoration(
                            color: Colors.white.withOpacity(0.1),
                            borderRadius: BorderRadius.circular(4),
                          ),
                          child: Text(
                            'Soon',
                            style: TextStyle(
                              color: Colors.white.withOpacity(0.5),
                              fontSize: 9,
                              fontWeight: FontWeight.bold,
                            ),
                          ),
                        ),
                      ],
                    ],
                  ),
                  const SizedBox(height: 2),
                  Text(
                    subtitle,
                    style: TextStyle(
                      color: Colors.white.withOpacity(0.5),
                      fontSize: 12,
                    ),
                  ),
                ],
              ),
            ),
            Icon(
              Icons.chevron_right_rounded,
              color: Colors.white.withOpacity(0.3),
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildDivider() {
    return Divider(
      height: 1,
      thickness: 1,
      color: Colors.white.withOpacity(0.05),
      indent: 60,
    );
  }

  void _showVisibilityPicker(
    String title,
    ProfileVisibility current,
    ValueChanged<ProfileVisibility> onChanged,
  ) {
    showModalBottomSheet(
      context: context,
      backgroundColor: Colors.transparent,
      builder: (context) => Container(
        padding: const EdgeInsets.all(24),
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
            const SizedBox(height: 24),
            Text(
              'Who can see your $title?',
              style: const TextStyle(
                color: Colors.white,
                fontSize: 18,
                fontWeight: FontWeight.bold,
              ),
            ),
            const SizedBox(height: 20),
            ...ProfileVisibility.values.map((visibility) {
              final isSelected = visibility == current;
              return Padding(
                padding: const EdgeInsets.only(bottom: 8),
                child: InkWell(
                  onTap: () {
                    onChanged(visibility);
                    Navigator.pop(context);
                  },
                  borderRadius: BorderRadius.circular(12),
                  child: Container(
                    padding: const EdgeInsets.all(16),
                    decoration: BoxDecoration(
                      color: isSelected
                          ? AppColors.primary.withOpacity(0.15)
                          : Colors.white.withOpacity(0.05),
                      borderRadius: BorderRadius.circular(12),
                      border: Border.all(
                        color: isSelected
                            ? AppColors.primary.withOpacity(0.3)
                            : Colors.transparent,
                      ),
                    ),
                    child: Row(
                      children: [
                        Icon(
                          _getVisibilityIcon(visibility),
                          color: isSelected
                              ? AppColors.primary
                              : Colors.white.withOpacity(0.5),
                        ),
                        const SizedBox(width: 14),
                        Expanded(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text(
                                visibility.displayName,
                                style: TextStyle(
                                  color: Colors.white,
                                  fontSize: 15,
                                  fontWeight: isSelected
                                      ? FontWeight.bold
                                      : FontWeight.w500,
                                ),
                              ),
                              Text(
                                _getVisibilityDescription(visibility),
                                style: TextStyle(
                                  color: Colors.white.withOpacity(0.5),
                                  fontSize: 12,
                                ),
                              ),
                            ],
                          ),
                        ),
                        if (isSelected)
                          Icon(
                            Icons.check_circle_rounded,
                            color: AppColors.primary,
                          ),
                      ],
                    ),
                  ),
                ),
              );
            }).toList(),
            const SizedBox(height: 16),
          ],
        ),
      ),
    );
  }

  IconData _getVisibilityIcon(ProfileVisibility visibility) {
    switch (visibility) {
      case ProfileVisibility.everyone:
        return Icons.public_rounded;
      case ProfileVisibility.connections:
        return Icons.people_rounded;
      case ProfileVisibility.nobody:
        return Icons.lock_rounded;
    }
  }

  String _getVisibilityDescription(ProfileVisibility visibility) {
    switch (visibility) {
      case ProfileVisibility.everyone:
        return 'Anyone on LinguaLink can see this';
      case ProfileVisibility.connections:
        return 'Only your connections can see this';
      case ProfileVisibility.nobody:
        return 'This information is hidden from everyone';
    }
  }
}
