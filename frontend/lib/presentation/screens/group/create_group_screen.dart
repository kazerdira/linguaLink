import 'dart:ui';
import 'package:flutter/material.dart';
import 'package:flutter_animate/flutter_animate.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import '../../../core/theme/app_theme.dart';
import '../../../core/utils/language_utils.dart';
import '../../bloc/group/bloc.dart';

/// Create Group Screen - Nebula Glass design for creating a new group
class CreateGroupScreen extends StatefulWidget {
  const CreateGroupScreen({super.key});

  @override
  State<CreateGroupScreen> createState() => _CreateGroupScreenState();
}

class _CreateGroupScreenState extends State<CreateGroupScreen> {
  final _formKey = GlobalKey<FormState>();
  final _nameController = TextEditingController();
  final _handleController = TextEditingController();
  final _descriptionController = TextEditingController();

  String _selectedLanguage = 'en';
  String _selectedCategory = 'general';
  String? _selectedProficiencyFrom;
  String? _selectedProficiencyTo;
  bool _isPublic = true;
  String _joinApproval = 'auto';
  int? _maxMembers;

  bool _isLoading = false;

  final List<String> _categories = [
    'general',
    'conversation',
    'grammar',
    'vocabulary',
    'pronunciation',
    'reading',
    'writing',
    'listening',
    'culture',
    'business',
    'travel',
    'exam_prep',
    'other',
  ];

  final List<String> _proficiencyLevels = [
    'A1',
    'A2',
    'B1',
    'B2',
    'C1',
    'C2',
  ];

  @override
  void dispose() {
    _nameController.dispose();
    _handleController.dispose();
    _descriptionController.dispose();
    super.dispose();
  }

  void _createGroup() {
    if (_formKey.currentState?.validate() != true) return;

    setState(() => _isLoading = true);

    context.read<GroupBloc>().add(CreateGroup(
          name: _nameController.text.trim(),
          handle: _handleController.text.trim().toLowerCase(),
          description: _descriptionController.text.trim().isEmpty
              ? null
              : _descriptionController.text.trim(),
          languageCode: _selectedLanguage,
          category: _selectedCategory,
          proficiencyFrom: _selectedProficiencyFrom,
          proficiencyTo: _selectedProficiencyTo,
          isPublic: _isPublic,
          joinApproval: _joinApproval,
          maxMembers: _maxMembers,
        ));
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: AppColors.darkBackground,
      body: BlocListener<GroupBloc, GroupState>(
        listener: (context, state) {
          if (state is GroupCreated) {
            setState(() => _isLoading = false);
            ScaffoldMessenger.of(context).showSnackBar(
              SnackBar(
                content: const Row(
                  children: [
                    Icon(Icons.check_circle, color: Colors.white),
                    SizedBox(width: 12),
                    Text('Group created successfully!'),
                  ],
                ),
                backgroundColor: AppColors.success,
                behavior: SnackBarBehavior.floating,
                shape: RoundedRectangleBorder(
                  borderRadius: BorderRadius.circular(12),
                ),
              ),
            );
            Navigator.pop(context);
            // Reload groups
            context.read<GroupBloc>().add(const LoadMyGroups());
          }
          if (state is GroupError) {
            setState(() => _isLoading = false);
            ScaffoldMessenger.of(context).showSnackBar(
              SnackBar(
                content: Text(state.message),
                backgroundColor: AppColors.error,
                behavior: SnackBarBehavior.floating,
              ),
            );
          }
        },
        child: SafeArea(
          child: Column(
            children: [
              _buildAppBar(),
              Expanded(
                child: SingleChildScrollView(
                  padding: const EdgeInsets.all(16),
                  child: Form(
                    key: _formKey,
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        _buildHeaderCard(),
                        const SizedBox(height: 24),
                        _buildBasicInfoSection(),
                        const SizedBox(height: 24),
                        _buildLanguageSection(),
                        const SizedBox(height: 24),
                        _buildSettingsSection(),
                        const SizedBox(height: 32),
                        _buildCreateButton(),
                        const SizedBox(height: 40),
                      ],
                    ),
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _buildAppBar() {
    return Container(
      padding: const EdgeInsets.fromLTRB(8, 8, 8, 0),
      child: Row(
        children: [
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
          const SizedBox(width: 8),
          const Text(
            'Create Group',
            style: TextStyle(
              color: Colors.white,
              fontSize: 20,
              fontWeight: FontWeight.bold,
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildHeaderCard() {
    return Container(
      padding: const EdgeInsets.all(20),
      decoration: BoxDecoration(
        gradient: LinearGradient(
          begin: Alignment.topLeft,
          end: Alignment.bottomRight,
          colors: [
            AppColors.primary.withOpacity(0.15),
            AppColors.accent.withOpacity(0.1),
          ],
        ),
        borderRadius: BorderRadius.circular(20),
        border: Border.all(color: AppColors.primary.withOpacity(0.2)),
      ),
      child: Row(
        children: [
          Container(
            padding: const EdgeInsets.all(16),
            decoration: BoxDecoration(
              gradient: AppColors.oceanGradient,
              borderRadius: BorderRadius.circular(16),
            ),
            child: const Icon(
              Icons.groups_rounded,
              color: Colors.white,
              size: 32,
            ),
          ),
          const SizedBox(width: 16),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const Text(
                  'Start Your Community',
                  style: TextStyle(
                    color: Colors.white,
                    fontSize: 18,
                    fontWeight: FontWeight.bold,
                  ),
                ),
                const SizedBox(height: 4),
                Text(
                  'Create a group to connect with language learners',
                  style: TextStyle(
                    color: Colors.white.withOpacity(0.6),
                    fontSize: 13,
                  ),
                ),
              ],
            ),
          ),
        ],
      ),
    ).animate().fadeIn(duration: 400.ms).slideY(begin: -0.1);
  }

  Widget _buildBasicInfoSection() {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        _buildSectionTitle('Basic Information'),
        const SizedBox(height: 12),

        // Name Field
        _buildGlassTextField(
          controller: _nameController,
          label: 'Group Name',
          hint: 'Enter a name for your group',
          icon: Icons.group_rounded,
          validator: (value) {
            if (value == null || value.trim().isEmpty) {
              return 'Please enter a group name';
            }
            if (value.trim().length < 3) {
              return 'Name must be at least 3 characters';
            }
            return null;
          },
        ),
        const SizedBox(height: 16),

        // Handle Field
        _buildGlassTextField(
          controller: _handleController,
          label: 'Unique Handle',
          hint: 'e.g. my_spanish_group',
          icon: Icons.alternate_email_rounded,
          prefixText: '@',
          validator: (value) {
            if (value == null || value.trim().isEmpty) {
              return 'Please enter a unique handle';
            }
            final handle = value.trim().toLowerCase();
            if (handle.length < 3) {
              return 'Handle must be at least 3 characters';
            }
            if (handle.length > 30) {
              return 'Handle must be 30 characters or less';
            }
            if (!RegExp(r'^[a-z0-9_]+$').hasMatch(handle)) {
              return 'Only lowercase letters, numbers, and underscores';
            }
            return null;
          },
        ),
        const SizedBox(height: 16),

        // Description Field
        _buildGlassTextField(
          controller: _descriptionController,
          label: 'Description (Optional)',
          hint: 'Describe what your group is about',
          icon: Icons.description_rounded,
          maxLines: 3,
        ),
      ],
    );
  }

  Widget _buildLanguageSection() {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        _buildSectionTitle('Language & Category'),
        const SizedBox(height: 12),

        Row(
          children: [
            // Language Selector
            Expanded(
              child: _buildDropdownField(
                label: 'Language',
                value: _selectedLanguage,
                icon: Icons.language_rounded,
                items: LanguageUtils.languages.entries
                    .map((e) => DropdownMenuItem(
                          value: e.key,
                          child: Row(
                            children: [
                              Text(e.value.flag),
                              const SizedBox(width: 8),
                              Text(
                                e.value.name,
                                style: const TextStyle(color: Colors.white),
                              ),
                            ],
                          ),
                        ))
                    .toList(),
                onChanged: (value) {
                  if (value != null) {
                    setState(() => _selectedLanguage = value);
                  }
                },
              ),
            ),
            const SizedBox(width: 12),

            // Category Selector
            Expanded(
              child: _buildDropdownField(
                label: 'Category',
                value: _selectedCategory,
                icon: Icons.category_rounded,
                items: _categories
                    .map((c) => DropdownMenuItem(
                          value: c,
                          child: Text(
                            _formatCategoryName(c),
                            style: const TextStyle(color: Colors.white),
                          ),
                        ))
                    .toList(),
                onChanged: (value) {
                  if (value != null) {
                    setState(() => _selectedCategory = value);
                  }
                },
              ),
            ),
          ],
        ),
        const SizedBox(height: 16),

        // Proficiency Range
        Row(
          children: [
            Expanded(
              child: _buildDropdownField<String?>(
                label: 'Min Level',
                value: _selectedProficiencyFrom,
                icon: Icons.signal_cellular_alt_1_bar_rounded,
                items: [
                  const DropdownMenuItem(
                    value: null,
                    child: Text('Any', style: TextStyle(color: Colors.white70)),
                  ),
                  ..._proficiencyLevels.map((p) => DropdownMenuItem(
                        value: p,
                        child: Text(p,
                            style: const TextStyle(color: Colors.white)),
                      )),
                ],
                onChanged: (value) {
                  setState(() => _selectedProficiencyFrom = value);
                },
              ),
            ),
            const SizedBox(width: 12),
            Expanded(
              child: _buildDropdownField<String?>(
                label: 'Max Level',
                value: _selectedProficiencyTo,
                icon: Icons.signal_cellular_alt_rounded,
                items: [
                  const DropdownMenuItem(
                    value: null,
                    child: Text('Any', style: TextStyle(color: Colors.white70)),
                  ),
                  ..._proficiencyLevels.map((p) => DropdownMenuItem(
                        value: p,
                        child: Text(p,
                            style: const TextStyle(color: Colors.white)),
                      )),
                ],
                onChanged: (value) {
                  setState(() => _selectedProficiencyTo = value);
                },
              ),
            ),
          ],
        ),
      ],
    );
  }

  Widget _buildSettingsSection() {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        _buildSectionTitle('Settings'),
        const SizedBox(height: 12),

        // Public/Private Toggle
        _buildSettingsTile(
          icon: Icons.public_rounded,
          title: 'Public Group',
          subtitle: 'Anyone can discover and join',
          trailing: Switch(
            value: _isPublic,
            onChanged: (value) => setState(() => _isPublic = value),
            activeColor: AppColors.primary,
          ),
        ),
        const SizedBox(height: 12),

        // Join Approval
        _buildDropdownField(
          label: 'Join Approval',
          value: _joinApproval,
          icon: Icons.how_to_reg_rounded,
          items: const [
            DropdownMenuItem(
              value: 'auto',
              child: Text('Automatic', style: TextStyle(color: Colors.white)),
            ),
            DropdownMenuItem(
              value: 'approval',
              child: Text('Requires Approval',
                  style: TextStyle(color: Colors.white)),
            ),
            DropdownMenuItem(
              value: 'invite_only',
              child: Text('Invite Only', style: TextStyle(color: Colors.white)),
            ),
          ],
          onChanged: (value) {
            if (value != null) setState(() => _joinApproval = value);
          },
        ),
        const SizedBox(height: 16),

        // Max Members
        _buildGlassTextField(
          label: 'Max Members (Optional)',
          hint: 'Leave empty for no limit',
          icon: Icons.people_rounded,
          keyboardType: TextInputType.number,
          onChanged: (value) {
            final parsed = int.tryParse(value);
            setState(() => _maxMembers = parsed);
          },
        ),
      ],
    );
  }

  Widget _buildSectionTitle(String title) {
    return Text(
      title,
      style: const TextStyle(
        color: Colors.white,
        fontSize: 16,
        fontWeight: FontWeight.bold,
      ),
    );
  }

  Widget _buildGlassTextField({
    TextEditingController? controller,
    required String label,
    String? hint,
    required IconData icon,
    int maxLines = 1,
    TextInputType? keyboardType,
    String? Function(String?)? validator,
    void Function(String)? onChanged,
    String? prefixText,
  }) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          label,
          style: TextStyle(
            color: Colors.white.withOpacity(0.7),
            fontSize: 13,
            fontWeight: FontWeight.w500,
          ),
        ),
        const SizedBox(height: 8),
        Container(
          decoration: BoxDecoration(
            color: AppColors.darkCard,
            borderRadius: BorderRadius.circular(14),
            border: Border.all(color: Colors.white.withOpacity(0.05)),
          ),
          child: TextFormField(
            controller: controller,
            maxLines: maxLines,
            keyboardType: keyboardType,
            validator: validator,
            onChanged: onChanged,
            style: const TextStyle(color: Colors.white),
            decoration: InputDecoration(
              hintText: hint,
              hintStyle: TextStyle(color: Colors.white.withOpacity(0.3)),
              prefixIcon: Icon(icon, color: AppColors.primary, size: 20),
              prefixText: prefixText,
              prefixStyle: TextStyle(
                color: AppColors.primary,
                fontSize: 16,
                fontWeight: FontWeight.w500,
              ),
              border: InputBorder.none,
              contentPadding: const EdgeInsets.all(16),
            ),
          ),
        ),
      ],
    );
  }

  Widget _buildDropdownField<T>({
    required String label,
    required T value,
    required IconData icon,
    required List<DropdownMenuItem<T>> items,
    required void Function(T?) onChanged,
  }) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          label,
          style: TextStyle(
            color: Colors.white.withOpacity(0.7),
            fontSize: 13,
            fontWeight: FontWeight.w500,
          ),
        ),
        const SizedBox(height: 8),
        Container(
          padding: const EdgeInsets.symmetric(horizontal: 12),
          decoration: BoxDecoration(
            color: AppColors.darkCard,
            borderRadius: BorderRadius.circular(14),
            border: Border.all(color: Colors.white.withOpacity(0.05)),
          ),
          child: DropdownButtonHideUnderline(
            child: DropdownButton<T>(
              value: value,
              isExpanded: true,
              dropdownColor: AppColors.darkCard,
              icon: Icon(Icons.arrow_drop_down,
                  color: Colors.white.withOpacity(0.5)),
              items: items,
              onChanged: onChanged,
            ),
          ),
        ),
      ],
    );
  }

  Widget _buildSettingsTile({
    required IconData icon,
    required String title,
    required String subtitle,
    required Widget trailing,
  }) {
    return Container(
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: AppColors.darkCard,
        borderRadius: BorderRadius.circular(14),
        border: Border.all(color: Colors.white.withOpacity(0.05)),
      ),
      child: Row(
        children: [
          Icon(icon, color: AppColors.accent, size: 22),
          const SizedBox(width: 12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  title,
                  style: const TextStyle(
                    color: Colors.white,
                    fontWeight: FontWeight.w600,
                  ),
                ),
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
          trailing,
        ],
      ),
    );
  }

  Widget _buildCreateButton() {
    return GestureDetector(
      onTap: _isLoading ? null : _createGroup,
      child: Container(
        width: double.infinity,
        padding: const EdgeInsets.symmetric(vertical: 16),
        decoration: BoxDecoration(
          gradient: _isLoading
              ? LinearGradient(
                  colors: [
                    AppColors.primary.withOpacity(0.5),
                    AppColors.accent.withOpacity(0.5),
                  ],
                )
              : AppColors.primaryGradient,
          borderRadius: BorderRadius.circular(16),
          boxShadow: _isLoading
              ? []
              : [
                  BoxShadow(
                    color: AppColors.primary.withOpacity(0.4),
                    blurRadius: 20,
                    offset: const Offset(0, 8),
                  ),
                ],
        ),
        child: Center(
          child: _isLoading
              ? const SizedBox(
                  width: 24,
                  height: 24,
                  child: CircularProgressIndicator(
                    color: Colors.white,
                    strokeWidth: 2,
                  ),
                )
              : const Row(
                  mainAxisAlignment: MainAxisAlignment.center,
                  children: [
                    Icon(Icons.add_rounded, color: Colors.white),
                    SizedBox(width: 8),
                    Text(
                      'Create Group',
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
    );
  }

  String _formatCategoryName(String category) {
    return category
        .replaceAll('_', ' ')
        .split(' ')
        .map((word) => word[0].toUpperCase() + word.substring(1))
        .join(' ');
  }
}
