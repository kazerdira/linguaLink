import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import '../../../core/theme/app_theme.dart';
import '../../../core/utils/language_utils.dart';
import '../../bloc/auth/bloc.dart';
import '../../bloc/user/bloc.dart';

class LanguageSettingsScreen extends StatefulWidget {
  const LanguageSettingsScreen({super.key});

  @override
  State<LanguageSettingsScreen> createState() => _LanguageSettingsScreenState();
}

class _LanguageSettingsScreenState extends State<LanguageSettingsScreen> {
  String? _nativeLanguage;
  List<String> _learningLanguages = [];
  Map<String, String> _fluencyLevels = {};
  bool _isLoading = false;

  final List<String> _fluencyOptions = ['beginner', 'intermediate', 'advanced'];

  @override
  void initState() {
    super.initState();
    final user = context.read<AuthBloc>().state.user;
    _nativeLanguage = user?.nativeLanguage;
    _learningLanguages = List.from(user?.learningLanguages ?? []);
    _fluencyLevels = Map.from(user?.fluencyLevels ?? {});
  }

  void _saveLanguages() {
    context.read<UserBloc>().add(UpdateProfile(
          nativeLanguage: _nativeLanguage,
          learningLanguages: _learningLanguages,
          fluencyLevels: _fluencyLevels,
        ));
  }

  void _toggleLearningLanguage(String code) {
    setState(() {
      if (_learningLanguages.contains(code)) {
        _learningLanguages.remove(code);
        _fluencyLevels.remove(code);
      } else {
        _learningLanguages.add(code);
        _fluencyLevels[code] = 'beginner';
      }
    });
  }

  @override
  Widget build(BuildContext context) {
    final popularLanguages = LanguageUtils.getPopularLanguages();

    return BlocListener<UserBloc, UserState>(
      listener: (context, state) {
        if (state is UserProfileUpdated) {
          // Update AuthBloc with the new user data so the whole app sees the changes
          context.read<AuthBloc>().add(AuthUpdateUser(state.updatedUser));

          ScaffoldMessenger.of(context).showSnackBar(
            const SnackBar(
              content: Text('Language settings updated!'),
              backgroundColor: AppColors.success,
            ),
          );
          Navigator.pop(context);
        } else if (state is UserError) {
          ScaffoldMessenger.of(context).showSnackBar(
            SnackBar(
              content: Text(state.message),
              backgroundColor: AppColors.error,
            ),
          );
        }
        setState(() {
          _isLoading = state is UserLoading;
        });
      },
      child: Scaffold(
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
            'Language Settings',
            style: TextStyle(
              color: Colors.white,
              fontWeight: FontWeight.bold,
            ),
          ),
          actions: [
            Padding(
              padding: const EdgeInsets.only(right: 16),
              child: TextButton(
                onPressed: _isLoading ? null : _saveLanguages,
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
          padding: const EdgeInsets.all(12),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              // Native Language Section
              _buildSectionHeader(
                'Native Language',
                'Select the language you speak fluently',
                Icons.home_rounded,
              ),
              const SizedBox(height: 16),
              Container(
                decoration: BoxDecoration(
                  color: AppColors.darkCard,
                  borderRadius: BorderRadius.circular(16),
                  border: Border.all(color: Colors.white.withOpacity(0.1)),
                ),
                child: Column(
                  children: popularLanguages.map((entry) {
                    final code = entry.key;
                    final langInfo = entry.value;
                    final isSelected = _nativeLanguage == code;

                    return RadioListTile<String>(
                      value: code,
                      groupValue: _nativeLanguage,
                      onChanged: (val) {
                        setState(() => _nativeLanguage = val);
                      },
                      activeColor: AppColors.primary,
                      title: Row(
                        children: [
                          Text(
                            langInfo.flag,
                            style: const TextStyle(fontSize: 24),
                          ),
                          const SizedBox(width: 12),
                          Text(
                            langInfo.name,
                            style: TextStyle(
                              color:
                                  isSelected ? AppColors.primary : Colors.white,
                              fontWeight: isSelected
                                  ? FontWeight.bold
                                  : FontWeight.normal,
                            ),
                          ),
                        ],
                      ),
                      controlAffinity: ListTileControlAffinity.trailing,
                    );
                  }).toList(),
                ),
              ),

              const SizedBox(height: 32),

              // Learning Languages Section
              _buildSectionHeader(
                'Learning Languages',
                'Select the languages you want to learn',
                Icons.school_rounded,
              ),
              const SizedBox(height: 16),
              Container(
                decoration: BoxDecoration(
                  color: AppColors.darkCard,
                  borderRadius: BorderRadius.circular(16),
                  border: Border.all(color: Colors.white.withOpacity(0.1)),
                ),
                child: Column(
                  children: popularLanguages.map((entry) {
                    final code = entry.key;
                    final langInfo = entry.value;
                    final isLearning = _learningLanguages.contains(code);
                    final isNative = _nativeLanguage == code;

                    return Column(
                      children: [
                        CheckboxListTile(
                          value: isLearning,
                          onChanged: isNative
                              ? null
                              : (val) => _toggleLearningLanguage(code),
                          activeColor: AppColors.primary,
                          checkColor: Colors.white,
                          title: Row(
                            children: [
                              Text(
                                langInfo.flag,
                                style: const TextStyle(fontSize: 24),
                              ),
                              const SizedBox(width: 12),
                              Expanded(
                                child: Text(
                                  langInfo.name,
                                  style: TextStyle(
                                    color: isNative
                                        ? Colors.white.withOpacity(0.3)
                                        : isLearning
                                            ? AppColors.primary
                                            : Colors.white,
                                    fontWeight: isLearning
                                        ? FontWeight.bold
                                        : FontWeight.normal,
                                  ),
                                ),
                              ),
                              if (isNative)
                                Container(
                                  padding: const EdgeInsets.symmetric(
                                    horizontal: 8,
                                    vertical: 4,
                                  ),
                                  decoration: BoxDecoration(
                                    color: Colors.white.withOpacity(0.1),
                                    borderRadius: BorderRadius.circular(8),
                                  ),
                                  child: Text(
                                    'Native',
                                    style: TextStyle(
                                      color: Colors.white.withOpacity(0.5),
                                      fontSize: 11,
                                    ),
                                  ),
                                ),
                            ],
                          ),
                          controlAffinity: ListTileControlAffinity.trailing,
                        ),
                        // Fluency selector when language is selected
                        if (isLearning) _buildFluencySelector(code, langInfo),
                      ],
                    );
                  }).toList(),
                ),
              ),

              const SizedBox(height: 32),

              // Selected Languages Summary
              if (_learningLanguages.isNotEmpty) ...[
                _buildSectionHeader(
                  'Your Learning Journey',
                  '${_learningLanguages.length} language${_learningLanguages.length > 1 ? 's' : ''} selected',
                  Icons.rocket_launch_rounded,
                ),
                const SizedBox(height: 16),
                Wrap(
                  spacing: 8,
                  runSpacing: 8,
                  children: _learningLanguages.map((code) {
                    final flag = LanguageUtils.getFlag(code);
                    final name = LanguageUtils.getName(code);
                    final fluency = _fluencyLevels[code] ?? 'beginner';

                    return Container(
                      padding: const EdgeInsets.symmetric(
                        horizontal: 12,
                        vertical: 8,
                      ),
                      decoration: BoxDecoration(
                        gradient: AppColors.primaryGradient,
                        borderRadius: BorderRadius.circular(20),
                        boxShadow: [
                          BoxShadow(
                            color: AppColors.primary.withOpacity(0.3),
                            blurRadius: 8,
                            offset: const Offset(0, 2),
                          ),
                        ],
                      ),
                      child: Row(
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          Text(flag, style: const TextStyle(fontSize: 18)),
                          const SizedBox(width: 8),
                          Text(
                            name,
                            style: const TextStyle(
                              color: Colors.white,
                              fontWeight: FontWeight.bold,
                            ),
                          ),
                          const SizedBox(width: 8),
                          Container(
                            padding: const EdgeInsets.symmetric(
                              horizontal: 6,
                              vertical: 2,
                            ),
                            decoration: BoxDecoration(
                              color: Colors.white.withOpacity(0.2),
                              borderRadius: BorderRadius.circular(8),
                            ),
                            child: Text(
                              fluency.substring(0, 1).toUpperCase() +
                                  fluency.substring(1),
                              style: const TextStyle(
                                color: Colors.white,
                                fontSize: 10,
                                fontWeight: FontWeight.w600,
                              ),
                            ),
                          ),
                        ],
                      ),
                    );
                  }).toList(),
                ),
              ],

              const SizedBox(height: 40),
            ],
          ),
        ),
      ),
    );
  }

  Widget _buildSectionHeader(String title, String subtitle, IconData icon) {
    return Row(
      children: [
        Container(
          padding: const EdgeInsets.all(10),
          decoration: BoxDecoration(
            gradient: AppColors.primaryGradient,
            borderRadius: BorderRadius.circular(12),
          ),
          child: Icon(icon, color: Colors.white, size: 20),
        ),
        const SizedBox(width: 12),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                title,
                style: const TextStyle(
                  color: Colors.white,
                  fontSize: 18,
                  fontWeight: FontWeight.bold,
                ),
              ),
              Text(
                subtitle,
                style: TextStyle(
                  color: Colors.white.withOpacity(0.5),
                  fontSize: 13,
                ),
              ),
            ],
          ),
        ),
      ],
    );
  }

  Widget _buildFluencySelector(String code, LanguageInfo langInfo) {
    final currentFluency = _fluencyLevels[code] ?? 'beginner';

    return Container(
      margin: const EdgeInsets.only(left: 40, right: 8, bottom: 12),
      padding: const EdgeInsets.all(8),
      decoration: BoxDecoration(
        color: AppColors.primary.withOpacity(0.1),
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: AppColors.primary.withOpacity(0.3)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            'Your ${langInfo.name} level:',
            style: TextStyle(
              color: Colors.white.withOpacity(0.7),
              fontSize: 11,
            ),
          ),
          const SizedBox(height: 6),
          Row(
            children: _fluencyOptions.map((level) {
              final isSelected = currentFluency == level;
              final starCount = level == 'beginner'
                  ? 1
                  : level == 'intermediate'
                      ? 2
                      : 3;
              return Expanded(
                child: GestureDetector(
                  onTap: () {
                    setState(() {
                      _fluencyLevels[code] = level;
                    });
                  },
                  child: Container(
                    margin: const EdgeInsets.symmetric(horizontal: 2),
                    padding: const EdgeInsets.symmetric(vertical: 8),
                    decoration: BoxDecoration(
                      gradient: isSelected ? AppColors.primaryGradient : null,
                      color: isSelected ? null : Colors.white.withOpacity(0.1),
                      borderRadius: BorderRadius.circular(8),
                      border: Border.all(
                        color: isSelected
                            ? Colors.transparent
                            : Colors.white.withOpacity(0.2),
                      ),
                    ),
                    child: Column(
                      children: [
                        Icon(
                          level == 'beginner'
                              ? Icons.emoji_nature_rounded
                              : level == 'intermediate'
                                  ? Icons.trending_up_rounded
                                  : Icons.star_rounded,
                          color: isSelected
                              ? Colors.white
                              : Colors.white.withOpacity(0.5),
                          size: 16,
                        ),
                        const SizedBox(height: 4),
                        Row(
                          mainAxisAlignment: MainAxisAlignment.center,
                          children: List.generate(
                              3,
                              (i) => Icon(
                                    Icons.star_rounded,
                                    size: 10,
                                    color: i < starCount
                                        ? (isSelected
                                            ? Colors.white
                                            : AppColors.primary)
                                        : Colors.white.withOpacity(0.2),
                                  )),
                        ),
                      ],
                    ),
                  ),
                ),
              );
            }).toList(),
          ),
        ],
      ),
    );
  }
}
