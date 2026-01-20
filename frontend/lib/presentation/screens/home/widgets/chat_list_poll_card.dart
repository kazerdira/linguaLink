import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import '../../../../core/network/api_client.dart';
import '../../../../core/theme/app_theme.dart';
import '../../../../data/models/poll_model.dart';
import '../../../../domain/entities/poll.dart';

/// Compact inline poll card for chat list items
class ChatListPollCard extends StatefulWidget {
  final String groupId;
  final String pollId;
  final VoidCallback? onVoteComplete;

  const ChatListPollCard({
    super.key,
    required this.groupId,
    required this.pollId,
    this.onVoteComplete,
  });

  @override
  State<ChatListPollCard> createState() => _ChatListPollCardState();
}

class _ChatListPollCardState extends State<ChatListPollCard> {
  Poll? _poll;
  bool _isLoading = true;
  bool _isVoting = false;
  String? _error;
  final Set<int> _selectedOptions = {};

  @override
  void initState() {
    super.initState();
    _loadPoll();
  }

  Future<void> _loadPoll() async {
    try {
      final apiClient = ApiClient();
      final data = await apiClient.getPoll(widget.groupId, widget.pollId);
      if (mounted) {
        setState(() {
          _poll = PollModel.fromJson(data);
          _isLoading = false;
        });
      }
    } catch (e) {
      if (mounted) {
        setState(() {
          _error = 'Failed to load poll';
          _isLoading = false;
        });
      }
    }
  }

  Future<void> _vote() async {
    if (_selectedOptions.isEmpty || _poll == null) return;

    setState(() => _isVoting = true);
    HapticFeedback.mediumImpact();

    try {
      final apiClient = ApiClient();
      final data = await apiClient.votePoll(
        widget.groupId,
        widget.pollId,
        optionIndices: _selectedOptions.toList(),
      );
      if (mounted) {
        setState(() {
          _poll = PollModel.fromJson(data);
          _isVoting = false;
        });
        widget.onVoteComplete?.call();
      }
    } catch (e) {
      if (mounted) {
        setState(() => _isVoting = false);
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text('Failed to vote: $e')),
        );
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_isLoading) {
      return _buildLoadingState();
    }

    if (_error != null || _poll == null) {
      return _buildErrorState();
    }

    final poll = _poll!;
    final hasVoted = poll.hasVoted;

    return Container(
      margin: const EdgeInsets.only(top: 6),
      padding: const EdgeInsets.all(10),
      decoration: BoxDecoration(
        gradient: LinearGradient(
          colors: [
            AppColors.primary.withOpacity(0.15),
            AppColors.primary.withOpacity(0.05),
          ],
        ),
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: AppColors.primary.withOpacity(0.3)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          // Poll header
          Row(
            children: [
              Icon(Icons.poll, size: 14, color: AppColors.primary),
              const SizedBox(width: 6),
              Expanded(
                child: Text(
                  poll.question,
                  style: const TextStyle(
                    color: Colors.white,
                    fontSize: 12,
                    fontWeight: FontWeight.w600,
                  ),
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                ),
              ),
              if (hasVoted)
                Container(
                  padding:
                      const EdgeInsets.symmetric(horizontal: 6, vertical: 2),
                  decoration: BoxDecoration(
                    color: AppColors.success.withOpacity(0.2),
                    borderRadius: BorderRadius.circular(8),
                  ),
                  child: const Text(
                    '✓ Voted',
                    style: TextStyle(
                      color: AppColors.success,
                      fontSize: 9,
                      fontWeight: FontWeight.bold,
                    ),
                  ),
                ),
            ],
          ),

          if (!hasVoted) ...[
            const SizedBox(height: 8),
            // Compact options (show max 3)
            ...poll.options.take(3).map((opt) {
              final index = poll.options.indexOf(opt);
              final isSelected = _selectedOptions.contains(index);
              return GestureDetector(
                onTap: () {
                  HapticFeedback.selectionClick();
                  setState(() {
                    if (poll.allowMultipleAnswers) {
                      if (isSelected) {
                        _selectedOptions.remove(index);
                      } else {
                        _selectedOptions.add(index);
                      }
                    } else {
                      _selectedOptions.clear();
                      _selectedOptions.add(index);
                    }
                  });
                },
                child: Container(
                  margin: const EdgeInsets.only(bottom: 4),
                  padding:
                      const EdgeInsets.symmetric(horizontal: 8, vertical: 6),
                  decoration: BoxDecoration(
                    color: isSelected
                        ? AppColors.primary.withOpacity(0.3)
                        : Colors.white.withOpacity(0.05),
                    borderRadius: BorderRadius.circular(6),
                    border: Border.all(
                      color: isSelected
                          ? AppColors.primary
                          : Colors.white.withOpacity(0.1),
                    ),
                  ),
                  child: Row(
                    children: [
                      Icon(
                        isSelected
                            ? (poll.allowMultipleAnswers
                                ? Icons.check_box
                                : Icons.radio_button_checked)
                            : (poll.allowMultipleAnswers
                                ? Icons.check_box_outline_blank
                                : Icons.radio_button_off),
                        size: 14,
                        color: isSelected
                            ? AppColors.primary
                            : Colors.white.withOpacity(0.5),
                      ),
                      const SizedBox(width: 6),
                      Expanded(
                        child: Text(
                          opt.text,
                          style: TextStyle(
                            color: Colors.white.withOpacity(0.9),
                            fontSize: 11,
                          ),
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                    ],
                  ),
                ),
              );
            }),
            if (poll.options.length > 3)
              Padding(
                padding: const EdgeInsets.only(top: 2),
                child: Text(
                  '+${poll.options.length - 3} more options',
                  style: TextStyle(
                    color: Colors.white.withOpacity(0.5),
                    fontSize: 10,
                  ),
                ),
              ),
            const SizedBox(height: 6),
            // Vote button
            SizedBox(
              width: double.infinity,
              height: 28,
              child: ElevatedButton(
                onPressed: _selectedOptions.isEmpty || _isVoting ? null : _vote,
                style: ElevatedButton.styleFrom(
                  backgroundColor: AppColors.primary,
                  foregroundColor: Colors.white,
                  padding: EdgeInsets.zero,
                  shape: RoundedRectangleBorder(
                    borderRadius: BorderRadius.circular(6),
                  ),
                ),
                child: _isVoting
                    ? const SizedBox(
                        width: 14,
                        height: 14,
                        child: CircularProgressIndicator(
                          strokeWidth: 2,
                          color: Colors.white,
                        ),
                      )
                    : const Text(
                        'Vote',
                        style: TextStyle(
                          fontSize: 11,
                          fontWeight: FontWeight.bold,
                        ),
                      ),
              ),
            ),
          ] else ...[
            // Show results summary
            const SizedBox(height: 6),
            Text(
              '${poll.totalVotes} vote${poll.totalVotes == 1 ? '' : 's'}',
              style: TextStyle(
                color: Colors.white.withOpacity(0.6),
                fontSize: 10,
              ),
            ),
          ],
        ],
      ),
    );
  }

  Widget _buildLoadingState() {
    return Container(
      margin: const EdgeInsets.only(top: 6),
      padding: const EdgeInsets.all(10),
      decoration: BoxDecoration(
        color: Colors.white.withOpacity(0.05),
        borderRadius: BorderRadius.circular(12),
      ),
      child: Row(
        children: [
          SizedBox(
            width: 12,
            height: 12,
            child: CircularProgressIndicator(
              strokeWidth: 2,
              color: Colors.white.withOpacity(0.5),
            ),
          ),
          const SizedBox(width: 8),
          Text(
            'Loading poll...',
            style: TextStyle(
              color: Colors.white.withOpacity(0.5),
              fontSize: 11,
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildErrorState() {
    return Container(
      margin: const EdgeInsets.only(top: 6),
      padding: const EdgeInsets.all(10),
      decoration: BoxDecoration(
        color: AppColors.error.withOpacity(0.1),
        borderRadius: BorderRadius.circular(12),
      ),
      child: Row(
        children: [
          Icon(Icons.error_outline, size: 14, color: AppColors.error),
          const SizedBox(width: 6),
          Text(
            _error ?? 'Failed to load poll',
            style: TextStyle(
              color: AppColors.error.withOpacity(0.8),
              fontSize: 11,
            ),
          ),
        ],
      ),
    );
  }
}
