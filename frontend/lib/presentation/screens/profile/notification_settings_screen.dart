import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import '../../../core/network/api_client.dart';
import '../../../core/theme/app_theme.dart';
import '../../../domain/entities/user.dart';
import '../../bloc/auth/bloc.dart';

class NotificationSettingsScreen extends StatefulWidget {
  const NotificationSettingsScreen({super.key});

  @override
  State<NotificationSettingsScreen> createState() =>
      _NotificationSettingsScreenState();
}

class _NotificationSettingsScreenState
    extends State<NotificationSettingsScreen> {
  late NotificationPrefs _prefs;
  bool _isLoading = false;
  bool _hasChanges = false;

  @override
  void initState() {
    super.initState();
    final user = context.read<AuthBloc>().state.user;
    _prefs = user?.notificationPrefs ?? const NotificationPrefs();
  }

  void _updatePref(NotificationPrefs newPrefs) {
    setState(() {
      _prefs = newPrefs;
      _hasChanges = true;
    });
  }

  Future<void> _saveSettings() async {
    setState(() => _isLoading = true);

    try {
      final apiClient = context.read<ApiClient>();
      await apiClient.updateNotificationPrefs(
        pushEnabled: _prefs.pushEnabled,
        emailEnabled: _prefs.emailEnabled,
        messageSound: _prefs.messageSound,
        mentionSound: _prefs.mentionSound,
        connectionReqs: _prefs.connectionReqs,
        groupInvites: _prefs.groupInvites,
      );

      // Update local user state
      final currentUser = context.read<AuthBloc>().state.user;
      if (currentUser != null) {
        final updatedUser = currentUser.copyWith(notificationPrefs: _prefs);
        context.read<AuthBloc>().add(AuthUpdateUser(updatedUser));
      }

      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(
            content: Text('Notification settings saved!'),
            backgroundColor: AppColors.success,
          ),
        );
        Navigator.pop(context, true); // Return true to indicate changes saved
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
          'Notifications',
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
                      const Color(0xFFF59E0B).withOpacity(0.2),
                      const Color(0xFFD97706).withOpacity(0.1),
                    ],
                  ),
                  shape: BoxShape.circle,
                ),
                child: const Icon(
                  Icons.notifications_active_rounded,
                  color: Color(0xFFF59E0B),
                  size: 48,
                ),
              ),
            ),
            const SizedBox(height: 12),
            Center(
              child: Text(
                'Stay in the loop',
                style: TextStyle(
                  color: Colors.white.withOpacity(0.6),
                  fontSize: 14,
                ),
              ),
            ),
            const SizedBox(height: 32),

            // ═══════════════════════════════════════════════════════════════
            // DELIVERY METHODS
            // ═══════════════════════════════════════════════════════════════
            _buildSectionHeader(
              'Delivery Methods',
              Icons.send_rounded,
              const Color(0xFF3B82F6),
            ),
            const SizedBox(height: 12),
            _buildSettingsCard([
              _buildToggleTile(
                icon: Icons.phone_android_rounded,
                title: 'Push Notifications',
                subtitle: 'Receive instant alerts on your device',
                value: _prefs.pushEnabled,
                onChanged: (val) =>
                    _updatePref(_prefs.copyWith(pushEnabled: val)),
              ),
              _buildDivider(),
              _buildToggleTile(
                icon: Icons.email_rounded,
                title: 'Email Notifications',
                subtitle: 'Get important updates via email',
                value: _prefs.emailEnabled,
                onChanged: (val) =>
                    _updatePref(_prefs.copyWith(emailEnabled: val)),
              ),
            ]),

            const SizedBox(height: 28),

            // ═══════════════════════════════════════════════════════════════
            // SOUNDS
            // ═══════════════════════════════════════════════════════════════
            _buildSectionHeader(
              'Sounds',
              Icons.volume_up_rounded,
              const Color(0xFF8B5CF6),
            ),
            const SizedBox(height: 12),
            _buildSettingsCard([
              _buildToggleTile(
                icon: Icons.chat_bubble_rounded,
                title: 'Message Sound',
                subtitle: 'Play sound when you receive messages',
                value: _prefs.messageSound,
                onChanged: (val) =>
                    _updatePref(_prefs.copyWith(messageSound: val)),
              ),
              _buildDivider(),
              _buildToggleTile(
                icon: Icons.alternate_email_rounded,
                title: 'Mention Sound',
                subtitle: 'Play sound when someone mentions you',
                value: _prefs.mentionSound,
                onChanged: (val) =>
                    _updatePref(_prefs.copyWith(mentionSound: val)),
              ),
            ]),

            const SizedBox(height: 28),

            // ═══════════════════════════════════════════════════════════════
            // ACTIVITY
            // ═══════════════════════════════════════════════════════════════
            _buildSectionHeader(
              'Activity Alerts',
              Icons.notifications_none_rounded,
              const Color(0xFF10B981),
            ),
            const SizedBox(height: 12),
            _buildSettingsCard([
              _buildToggleTile(
                icon: Icons.person_add_rounded,
                title: 'Connection Requests',
                subtitle: 'Get notified when someone wants to connect',
                value: _prefs.connectionReqs,
                onChanged: (val) =>
                    _updatePref(_prefs.copyWith(connectionReqs: val)),
              ),
              _buildDivider(),
              _buildToggleTile(
                icon: Icons.group_add_rounded,
                title: 'Group Invites',
                subtitle: 'Get notified when invited to groups',
                value: _prefs.groupInvites,
                onChanged: (val) =>
                    _updatePref(_prefs.copyWith(groupInvites: val)),
              ),
            ]),

            const SizedBox(height: 40),

            // Info note
            Container(
              padding: const EdgeInsets.all(16),
              decoration: BoxDecoration(
                color: Colors.white.withOpacity(0.05),
                borderRadius: BorderRadius.circular(12),
                border: Border.all(color: Colors.white.withOpacity(0.1)),
              ),
              child: Row(
                children: [
                  Icon(
                    Icons.info_outline_rounded,
                    color: Colors.white.withOpacity(0.5),
                    size: 20,
                  ),
                  const SizedBox(width: 12),
                  Expanded(
                    child: Text(
                      'You can also manage notifications in your device settings.',
                      style: TextStyle(
                        color: Colors.white.withOpacity(0.5),
                        fontSize: 13,
                      ),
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
                  ? AppColors.primary.withOpacity(0.15)
                  : Colors.white.withOpacity(0.08),
              borderRadius: BorderRadius.circular(10),
            ),
            child: Icon(
              icon,
              color: value ? AppColors.primary : Colors.white.withOpacity(0.5),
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
            activeColor: AppColors.primary,
            activeTrackColor: AppColors.primary.withOpacity(0.3),
            inactiveThumbColor: Colors.white.withOpacity(0.5),
            inactiveTrackColor: Colors.white.withOpacity(0.1),
          ),
        ],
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
}
