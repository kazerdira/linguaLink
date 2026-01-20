import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_animate/flutter_animate.dart';
import 'package:intl/intl.dart';
import '../../../core/network/api_client.dart';
import '../../../core/theme/app_theme.dart';
import '../../../domain/entities/poll.dart';
import '../../bloc/poll/bloc.dart';

/// Screen for viewing and managing group polls
class GroupPollsScreen extends StatefulWidget {
  final String groupId;
  final String groupName;
  final bool canCreatePoll;

  const GroupPollsScreen({
    super.key,
    required this.groupId,
    required this.groupName,
    this.canCreatePoll = true,
  });

  @override
  State<GroupPollsScreen> createState() => _GroupPollsScreenState();
}

class _GroupPollsScreenState extends State<GroupPollsScreen> {
  late PollBloc _pollBloc;

  @override
  void initState() {
    super.initState();
    _pollBloc = PollBloc(apiClient: context.read<ApiClient>());
    _pollBloc.add(LoadPolls(groupId: widget.groupId));
  }

  @override
  void dispose() {
    _pollBloc.close();
    super.dispose();
  }

  void _showCreatePollDialog() {
    showModalBottomSheet(
      context: context,
      isScrollControlled: true,
      backgroundColor: Colors.transparent,
      builder: (context) => _CreatePollSheet(
        onCreatePoll:
            (question, options, allowMultiple, isAnonymous, closesAt) {
          _pollBloc.add(CreatePoll(
            groupId: widget.groupId,
            question: question,
            options: options,
            allowMultipleAnswers: allowMultiple,
            isAnonymous: isAnonymous,
            closesAt: closesAt,
          ));
          Navigator.pop(context);
        },
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return BlocProvider.value(
      value: _pollBloc,
      child: Scaffold(
        backgroundColor: AppColors.darkBackground,
        appBar: AppBar(
          backgroundColor: Colors.transparent,
          elevation: 0,
          title: Text(
            '${widget.groupName} Polls',
            style: const TextStyle(color: Colors.white),
          ),
          leading: IconButton(
            icon: const Icon(Icons.arrow_back_rounded, color: Colors.white),
            onPressed: () => Navigator.pop(context),
          ),
        ),
        floatingActionButton: widget.canCreatePoll
            ? FloatingActionButton.extended(
                onPressed: _showCreatePollDialog,
                backgroundColor: AppColors.primary,
                icon: const Icon(Icons.add),
                label: const Text('Create Poll'),
              ).animate().scale(delay: 300.ms)
            : null,
        body: BlocConsumer<PollBloc, PollState>(
          listener: (context, state) {
            if (state is PollCreated) {
              ScaffoldMessenger.of(context).showSnackBar(
                SnackBar(
                  content: const Text('Poll created successfully!'),
                  backgroundColor: AppColors.success,
                ),
              );
            }
            if (state is PollVoted) {
              ScaffoldMessenger.of(context).showSnackBar(
                SnackBar(
                  content: const Text('Vote submitted!'),
                  backgroundColor: AppColors.success,
                ),
              );
            }
            if (state is PollError) {
              ScaffoldMessenger.of(context).showSnackBar(
                SnackBar(
                  content: Text(state.message),
                  backgroundColor: AppColors.error,
                ),
              );
            }
          },
          builder: (context, state) {
            if (state is PollsLoading) {
              return const Center(
                child: CircularProgressIndicator(color: AppColors.primary),
              );
            }

            if (state is PollsLoaded) {
              if (state.polls.isEmpty) {
                return _buildEmptyState();
              }
              return _buildPollsList(state.polls);
            }

            if (state is PollError && state.previousState == null) {
              return _buildErrorState(state.message);
            }

            return const Center(
              child: CircularProgressIndicator(color: AppColors.primary),
            );
          },
        ),
      ),
    );
  }

  Widget _buildEmptyState() {
    return Center(
      child: Column(
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          Container(
            padding: const EdgeInsets.all(24),
            decoration: BoxDecoration(
              gradient: AppColors.primaryGradient.scale(0.3),
              shape: BoxShape.circle,
            ),
            child: Icon(
              Icons.poll_rounded,
              size: 64,
              color: Colors.white.withOpacity(0.5),
            ),
          ),
          const SizedBox(height: 24),
          Text(
            'No Polls Yet',
            style: TextStyle(
              color: Colors.white.withOpacity(0.8),
              fontSize: 20,
              fontWeight: FontWeight.bold,
            ),
          ),
          const SizedBox(height: 8),
          Text(
            'Create a poll to get the group\'s opinion',
            style: TextStyle(
              color: Colors.white.withOpacity(0.5),
              fontSize: 14,
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildErrorState(String message) {
    return Center(
      child: Column(
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          Icon(Icons.error_outline, size: 64, color: AppColors.error),
          const SizedBox(height: 16),
          Text(
            'Failed to load polls',
            style: const TextStyle(
              color: Colors.white,
              fontSize: 18,
              fontWeight: FontWeight.bold,
            ),
          ),
          const SizedBox(height: 8),
          Text(
            message,
            style: TextStyle(color: Colors.white.withOpacity(0.5)),
            textAlign: TextAlign.center,
          ),
          const SizedBox(height: 24),
          ElevatedButton(
            onPressed: () => _pollBloc.add(LoadPolls(groupId: widget.groupId)),
            style: ElevatedButton.styleFrom(backgroundColor: AppColors.primary),
            child: const Text('Retry'),
          ),
        ],
      ),
    );
  }

  Widget _buildPollsList(List<Poll> polls) {
    return RefreshIndicator(
      onRefresh: () async {
        _pollBloc.add(RefreshPolls(groupId: widget.groupId));
      },
      color: AppColors.primary,
      child: ListView.builder(
        padding: const EdgeInsets.all(16),
        itemCount: polls.length,
        itemBuilder: (context, index) {
          final poll = polls[index];
          return _PollCard(
            poll: poll,
            groupId: widget.groupId,
            onVote: (optionIndices) {
              _pollBloc.add(VoteOnPoll(
                groupId: widget.groupId,
                pollId: poll.id,
                optionIndices: optionIndices,
              ));
            },
            onClose: () {
              _pollBloc.add(ClosePoll(
                groupId: widget.groupId,
                pollId: poll.id,
              ));
            },
          ).animate(delay: (50 * index).ms).fadeIn().slideX(begin: 0.1);
        },
      ),
    );
  }
}

/// Individual poll card
class _PollCard extends StatefulWidget {
  final Poll poll;
  final String groupId;
  final Function(List<int>) onVote;
  final VoidCallback onClose;

  const _PollCard({
    required this.poll,
    required this.groupId,
    required this.onVote,
    required this.onClose,
  });

  @override
  State<_PollCard> createState() => _PollCardState();
}

class _PollCardState extends State<_PollCard> {
  Set<int> _selectedOptions = {};

  @override
  void initState() {
    super.initState();
    // Pre-select user's previous votes
    _selectedOptions = widget.poll.userVotes.toSet();
  }

  @override
  void didUpdateWidget(_PollCard oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.poll.userVotes != widget.poll.userVotes) {
      _selectedOptions = widget.poll.userVotes.toSet();
    }
  }

  void _toggleOption(int index) {
    if (widget.poll.hasVoted || !widget.poll.isActive) return;

    setState(() {
      if (widget.poll.allowMultipleAnswers) {
        if (_selectedOptions.contains(index)) {
          _selectedOptions.remove(index);
        } else {
          _selectedOptions.add(index);
        }
      } else {
        _selectedOptions = {index};
      }
    });
  }

  void _submitVote() {
    if (_selectedOptions.isEmpty) return;
    widget.onVote(_selectedOptions.toList());
  }

  @override
  Widget build(BuildContext context) {
    final poll = widget.poll;

    return Container(
      margin: const EdgeInsets.only(bottom: 16),
      decoration: BoxDecoration(
        color: AppColors.darkCard,
        borderRadius: BorderRadius.circular(20),
        border: Border.all(color: Colors.white.withOpacity(0.05)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          // Header
          Padding(
            padding: const EdgeInsets.all(16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  children: [
                    CircleAvatar(
                      radius: 16,
                      backgroundColor: AppColors.primary.withOpacity(0.2),
                      child: Text(
                        poll.creatorName.isNotEmpty
                            ? poll.creatorName[0].toUpperCase()
                            : '?',
                        style: TextStyle(
                          color: AppColors.primary,
                          fontWeight: FontWeight.bold,
                        ),
                      ),
                    ),
                    const SizedBox(width: 10),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(
                            poll.creatorName,
                            style: const TextStyle(
                              color: Colors.white,
                              fontWeight: FontWeight.w600,
                            ),
                          ),
                          Text(
                            _formatDate(poll.createdAt),
                            style: TextStyle(
                              color: Colors.white.withOpacity(0.5),
                              fontSize: 12,
                            ),
                          ),
                        ],
                      ),
                    ),
                    _buildStatusBadge(poll),
                  ],
                ),
                const SizedBox(height: 16),
                Text(
                  poll.question,
                  style: const TextStyle(
                    color: Colors.white,
                    fontSize: 16,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                if (poll.allowMultipleAnswers) ...[
                  const SizedBox(height: 8),
                  Text(
                    'Select multiple options',
                    style: TextStyle(
                      color: AppColors.accent,
                      fontSize: 12,
                    ),
                  ),
                ],
              ],
            ),
          ),

          // Options
          ...poll.options.asMap().entries.map((entry) {
            final index = entry.key;
            final option = entry.value;
            final isSelected = _selectedOptions.contains(index);
            final showResults = poll.hasVoted || !poll.isActive;

            return _buildOptionRow(
              index: index,
              option: option,
              isSelected: isSelected,
              showResults: showResults,
              poll: poll,
            );
          }),

          // Vote button
          if (poll.isActive && !poll.hasVoted)
            Padding(
              padding: const EdgeInsets.all(16),
              child: SizedBox(
                width: double.infinity,
                child: ElevatedButton(
                  onPressed: _selectedOptions.isNotEmpty ? _submitVote : null,
                  style: ElevatedButton.styleFrom(
                    backgroundColor: AppColors.primary,
                    padding: const EdgeInsets.symmetric(vertical: 14),
                    shape: RoundedRectangleBorder(
                      borderRadius: BorderRadius.circular(12),
                    ),
                  ),
                  child: const Text('Vote'),
                ),
              ),
            ),

          // Footer
          Padding(
            padding: const EdgeInsets.fromLTRB(16, 0, 16, 16),
            child: Row(
              children: [
                Icon(
                  Icons.how_to_vote_rounded,
                  size: 16,
                  color: Colors.white.withOpacity(0.5),
                ),
                const SizedBox(width: 6),
                Text(
                  '${poll.totalVotes} votes',
                  style: TextStyle(
                    color: Colors.white.withOpacity(0.5),
                    fontSize: 13,
                  ),
                ),
                if (poll.closesAt != null) ...[
                  const SizedBox(width: 16),
                  Icon(
                    Icons.schedule_rounded,
                    size: 16,
                    color: Colors.white.withOpacity(0.5),
                  ),
                  const SizedBox(width: 6),
                  Text(
                    poll.isActive
                        ? 'Closes ${_formatDate(poll.closesAt!)}'
                        : 'Closed',
                    style: TextStyle(
                      color: Colors.white.withOpacity(0.5),
                      fontSize: 13,
                    ),
                  ),
                ],
              ],
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildStatusBadge(Poll poll) {
    final isActive = poll.isActive;

    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 4),
      decoration: BoxDecoration(
        color: isActive
            ? AppColors.success.withOpacity(0.2)
            : Colors.white.withOpacity(0.1),
        borderRadius: BorderRadius.circular(12),
      ),
      child: Text(
        isActive ? 'Active' : 'Closed',
        style: TextStyle(
          color: isActive ? AppColors.success : Colors.white.withOpacity(0.5),
          fontSize: 12,
          fontWeight: FontWeight.w600,
        ),
      ),
    );
  }

  Widget _buildOptionRow({
    required int index,
    required PollOption option,
    required bool isSelected,
    required bool showResults,
    required Poll poll,
  }) {
    return GestureDetector(
      onTap: () => _toggleOption(index),
      child: Container(
        margin: const EdgeInsets.symmetric(horizontal: 16, vertical: 4),
        padding: const EdgeInsets.all(12),
        decoration: BoxDecoration(
          color: isSelected
              ? AppColors.primary.withOpacity(0.2)
              : Colors.white.withOpacity(0.05),
          borderRadius: BorderRadius.circular(12),
          border: Border.all(
            color: isSelected
                ? AppColors.primary.withOpacity(0.5)
                : Colors.transparent,
          ),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                // Selection indicator
                Container(
                  width: 24,
                  height: 24,
                  decoration: BoxDecoration(
                    shape: poll.allowMultipleAnswers
                        ? BoxShape.rectangle
                        : BoxShape.circle,
                    borderRadius: poll.allowMultipleAnswers
                        ? BorderRadius.circular(6)
                        : null,
                    color: isSelected
                        ? AppColors.primary
                        : Colors.white.withOpacity(0.1),
                    border: Border.all(
                      color: isSelected
                          ? AppColors.primary
                          : Colors.white.withOpacity(0.3),
                    ),
                  ),
                  child: isSelected
                      ? Icon(
                          poll.allowMultipleAnswers
                              ? Icons.check_rounded
                              : Icons.circle,
                          size: poll.allowMultipleAnswers ? 16 : 10,
                          color: Colors.white,
                        )
                      : null,
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: Text(
                    option.text,
                    style: const TextStyle(
                      color: Colors.white,
                      fontSize: 14,
                    ),
                  ),
                ),
                if (showResults)
                  Text(
                    '${option.percentage.toStringAsFixed(0)}%',
                    style: TextStyle(
                      color: AppColors.primary,
                      fontWeight: FontWeight.bold,
                    ),
                  ),
              ],
            ),
            if (showResults) ...[
              const SizedBox(height: 8),
              ClipRRect(
                borderRadius: BorderRadius.circular(4),
                child: LinearProgressIndicator(
                  value: option.percentage / 100,
                  backgroundColor: Colors.white.withOpacity(0.1),
                  valueColor: AlwaysStoppedAnimation<Color>(
                    isSelected ? AppColors.primary : AppColors.accent,
                  ),
                  minHeight: 6,
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }

  String _formatDate(DateTime date) {
    final now = DateTime.now();
    final diff = now.difference(date);

    if (diff.inDays == 0) {
      if (diff.inHours == 0) {
        return '${diff.inMinutes}m ago';
      }
      return '${diff.inHours}h ago';
    } else if (diff.inDays == 1) {
      return 'Yesterday';
    } else if (diff.inDays < 7) {
      return '${diff.inDays}d ago';
    }
    return DateFormat('MMM d').format(date);
  }
}

/// Bottom sheet for creating a new poll
class _CreatePollSheet extends StatefulWidget {
  final Function(
    String question,
    List<String> options,
    bool allowMultiple,
    bool isAnonymous,
    DateTime? closesAt,
  ) onCreatePoll;

  const _CreatePollSheet({required this.onCreatePoll});

  @override
  State<_CreatePollSheet> createState() => _CreatePollSheetState();
}

class _CreatePollSheetState extends State<_CreatePollSheet> {
  final _questionController = TextEditingController();
  final List<TextEditingController> _optionControllers = [
    TextEditingController(),
    TextEditingController(),
  ];
  bool _allowMultiple = false;
  bool _isAnonymous = false;
  DateTime? _closesAt;

  @override
  void dispose() {
    _questionController.dispose();
    for (final controller in _optionControllers) {
      controller.dispose();
    }
    super.dispose();
  }

  void _addOption() {
    if (_optionControllers.length >= 10) return;
    setState(() {
      _optionControllers.add(TextEditingController());
    });
  }

  void _removeOption(int index) {
    if (_optionControllers.length <= 2) return;
    setState(() {
      _optionControllers[index].dispose();
      _optionControllers.removeAt(index);
    });
  }

  void _createPoll() {
    final question = _questionController.text.trim();
    final options = _optionControllers
        .map((c) => c.text.trim())
        .where((text) => text.isNotEmpty)
        .toList();

    if (question.isEmpty) {
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: const Text('Please enter a question'),
          backgroundColor: AppColors.error,
        ),
      );
      return;
    }

    if (options.length < 2) {
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: const Text('Please add at least 2 options'),
          backgroundColor: AppColors.error,
        ),
      );
      return;
    }

    widget.onCreatePoll(
      question,
      options,
      _allowMultiple,
      _isAnonymous,
      _closesAt,
    );
  }

  Future<void> _selectClosesAt() async {
    final now = DateTime.now();
    final date = await showDatePicker(
      context: context,
      initialDate: now.add(const Duration(days: 1)),
      firstDate: now,
      lastDate: now.add(const Duration(days: 30)),
      builder: (context, child) => Theme(
        data: ThemeData.dark().copyWith(
          colorScheme: ColorScheme.dark(
            primary: AppColors.primary,
            surface: AppColors.darkCard,
          ),
        ),
        child: child!,
      ),
    );

    if (date != null && mounted) {
      final time = await showTimePicker(
        context: context,
        initialTime: TimeOfDay.now(),
        builder: (context, child) => Theme(
          data: ThemeData.dark().copyWith(
            colorScheme: ColorScheme.dark(
              primary: AppColors.primary,
              surface: AppColors.darkCard,
            ),
          ),
          child: child!,
        ),
      );

      if (time != null) {
        setState(() {
          _closesAt = DateTime(
            date.year,
            date.month,
            date.day,
            time.hour,
            time.minute,
          );
        });
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    return Container(
      decoration: BoxDecoration(
        color: AppColors.darkCard,
        borderRadius: const BorderRadius.vertical(top: Radius.circular(24)),
      ),
      padding: EdgeInsets.only(
        bottom: MediaQuery.of(context).viewInsets.bottom,
      ),
      child: SingleChildScrollView(
        padding: const EdgeInsets.all(24),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          mainAxisSize: MainAxisSize.min,
          children: [
            // Handle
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
            const SizedBox(height: 20),

            // Title
            const Text(
              'Create Poll',
              style: TextStyle(
                color: Colors.white,
                fontSize: 24,
                fontWeight: FontWeight.bold,
              ),
            ),
            const SizedBox(height: 24),

            // Question
            TextField(
              controller: _questionController,
              style: const TextStyle(color: Colors.white),
              decoration: InputDecoration(
                labelText: 'Question',
                labelStyle: TextStyle(color: Colors.white.withOpacity(0.7)),
                filled: true,
                fillColor: Colors.white.withOpacity(0.05),
                border: OutlineInputBorder(
                  borderRadius: BorderRadius.circular(12),
                  borderSide: BorderSide.none,
                ),
                focusedBorder: OutlineInputBorder(
                  borderRadius: BorderRadius.circular(12),
                  borderSide: BorderSide(color: AppColors.primary),
                ),
              ),
            ),
            const SizedBox(height: 20),

            // Options
            const Text(
              'Options',
              style: TextStyle(
                color: Colors.white,
                fontSize: 16,
                fontWeight: FontWeight.w600,
              ),
            ),
            const SizedBox(height: 12),
            ...List.generate(_optionControllers.length, (index) {
              return Padding(
                padding: const EdgeInsets.only(bottom: 12),
                child: Row(
                  children: [
                    Expanded(
                      child: TextField(
                        controller: _optionControllers[index],
                        style: const TextStyle(color: Colors.white),
                        decoration: InputDecoration(
                          hintText: 'Option ${index + 1}',
                          hintStyle:
                              TextStyle(color: Colors.white.withOpacity(0.5)),
                          filled: true,
                          fillColor: Colors.white.withOpacity(0.05),
                          border: OutlineInputBorder(
                            borderRadius: BorderRadius.circular(12),
                            borderSide: BorderSide.none,
                          ),
                          contentPadding: const EdgeInsets.symmetric(
                            horizontal: 16,
                            vertical: 12,
                          ),
                        ),
                      ),
                    ),
                    if (_optionControllers.length > 2)
                      IconButton(
                        onPressed: () => _removeOption(index),
                        icon: Icon(
                          Icons.remove_circle_outline,
                          color: AppColors.error,
                        ),
                      ),
                  ],
                ),
              );
            }),
            if (_optionControllers.length < 10)
              TextButton.icon(
                onPressed: _addOption,
                icon: const Icon(Icons.add_rounded),
                label: const Text('Add Option'),
                style: TextButton.styleFrom(
                  foregroundColor: AppColors.primary,
                ),
              ),
            const SizedBox(height: 20),

            // Settings
            SwitchListTile(
              value: _allowMultiple,
              onChanged: (value) => setState(() => _allowMultiple = value),
              title: const Text(
                'Allow multiple answers',
                style: TextStyle(color: Colors.white),
              ),
              activeColor: AppColors.primary,
              contentPadding: EdgeInsets.zero,
            ),
            SwitchListTile(
              value: _isAnonymous,
              onChanged: (value) => setState(() => _isAnonymous = value),
              title: const Text(
                'Anonymous voting',
                style: TextStyle(color: Colors.white),
              ),
              activeColor: AppColors.primary,
              contentPadding: EdgeInsets.zero,
            ),

            // Closes at
            ListTile(
              contentPadding: EdgeInsets.zero,
              title: const Text(
                'End date',
                style: TextStyle(color: Colors.white),
              ),
              subtitle: Text(
                _closesAt != null
                    ? DateFormat('MMM d, yyyy HH:mm').format(_closesAt!)
                    : 'No end date',
                style: TextStyle(color: Colors.white.withOpacity(0.5)),
              ),
              trailing: IconButton(
                onPressed: _selectClosesAt,
                icon: Icon(Icons.calendar_today, color: AppColors.primary),
              ),
              onTap: _selectClosesAt,
            ),
            const SizedBox(height: 24),

            // Create button
            SizedBox(
              width: double.infinity,
              child: ElevatedButton(
                onPressed: _createPoll,
                style: ElevatedButton.styleFrom(
                  backgroundColor: AppColors.primary,
                  padding: const EdgeInsets.symmetric(vertical: 16),
                  shape: RoundedRectangleBorder(
                    borderRadius: BorderRadius.circular(14),
                  ),
                ),
                child: const Text(
                  'Create Poll',
                  style: TextStyle(
                    fontSize: 16,
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ),
            ),
            const SizedBox(height: 16),
          ],
        ),
      ),
    );
  }
}
