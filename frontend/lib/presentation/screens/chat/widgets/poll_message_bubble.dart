import 'package:flutter/material.dart';
import 'package:flutter_animate/flutter_animate.dart';
import '../../../../core/theme/app_theme.dart';
import '../../../../domain/entities/poll.dart';

/// Widget for displaying a poll message in chat with inline voting
class PollMessageBubble extends StatefulWidget {
  final Poll poll;
  final bool isMe;
  final String senderName;
  final DateTime createdAt;
  final Future<void> Function(List<int> optionIndices)? onVote;

  const PollMessageBubble({
    super.key,
    required this.poll,
    required this.isMe,
    required this.senderName,
    required this.createdAt,
    this.onVote,
  });

  @override
  State<PollMessageBubble> createState() => _PollMessageBubbleState();
}

class _PollMessageBubbleState extends State<PollMessageBubble> {
  Set<int> _selectedOptions = {};
  bool _isVoting = false;

  @override
  void initState() {
    super.initState();
    _selectedOptions = widget.poll.userVotes.toSet();
  }

  @override
  void didUpdateWidget(PollMessageBubble oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.poll.userVotes != widget.poll.userVotes) {
      _selectedOptions = widget.poll.userVotes.toSet();
    }
  }

  bool get _canVote =>
      widget.poll.isActive && !widget.poll.isExpired && widget.onVote != null;

  bool get _showResults => widget.poll.hasVoted || widget.poll.isClosed;

  void _toggleOption(int index) {
    if (!_canVote || _isVoting || widget.poll.hasVoted) return;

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

  Future<void> _submitVote() async {
    if (_selectedOptions.isEmpty || _isVoting) return;

    setState(() => _isVoting = true);
    try {
      await widget.onVote?.call(_selectedOptions.toList());
    } finally {
      if (mounted) {
        setState(() => _isVoting = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final time =
        "${widget.createdAt.hour.toString().padLeft(2, '0')}:${widget.createdAt.minute.toString().padLeft(2, '0')}";

    return Padding(
      padding: const EdgeInsets.only(bottom: 4),
      child: Row(
        mainAxisAlignment:
            widget.isMe ? MainAxisAlignment.end : MainAxisAlignment.start,
        crossAxisAlignment: CrossAxisAlignment.end,
        children: [
          Flexible(
            child: Column(
              crossAxisAlignment: widget.isMe
                  ? CrossAxisAlignment.end
                  : CrossAxisAlignment.start,
              children: [
                Container(
                  constraints: BoxConstraints(
                    maxWidth: MediaQuery.of(context).size.width * 0.85,
                    minWidth: MediaQuery.of(context).size.width * 0.6,
                  ),
                  decoration: BoxDecoration(
                    gradient: AppColors.primaryGradient.scale(0.3),
                    borderRadius: BorderRadius.circular(12),
                    border: Border.all(
                      color: AppColors.primary.withOpacity(0.3),
                      width: 1,
                    ),
                  ),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      _buildHeader(),
                      Padding(
                        padding: const EdgeInsets.all(12),
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Text(
                              widget.poll.question,
                              style: const TextStyle(
                                color: Colors.white,
                                fontSize: 15,
                                fontWeight: FontWeight.w500,
                                height: 1.3,
                              ),
                            ),
                            if (widget.poll.allowMultipleAnswers &&
                                !widget.poll.hasVoted)
                              Padding(
                                padding: const EdgeInsets.only(top: 4),
                                child: Text(
                                  'Select multiple options',
                                  style: TextStyle(
                                    color: Colors.white.withOpacity(0.5),
                                    fontSize: 11,
                                    fontStyle: FontStyle.italic,
                                  ),
                                ),
                              ),
                            const SizedBox(height: 12),
                            ...widget.poll.options
                                .map((option) => _buildOption(option)),
                            const SizedBox(height: 8),
                            _buildFooter(),
                          ],
                        ),
                      ),
                    ],
                  ),
                ),
                const SizedBox(height: 4),
                Text(
                  time,
                  style: TextStyle(
                    color: Colors.white.withOpacity(0.4),
                    fontSize: 11,
                  ),
                ),
              ],
            ),
          ),
        ],
      ),
    ).animate().fadeIn(duration: 200.ms).slideY(begin: 0.05);
  }

  Widget _buildHeader() {
    return Container(
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        color: AppColors.primary.withOpacity(0.2),
        borderRadius: const BorderRadius.only(
          topLeft: Radius.circular(11),
          topRight: Radius.circular(11),
        ),
      ),
      child: Row(
        children: [
          Container(
            padding: const EdgeInsets.all(6),
            decoration: BoxDecoration(
              color: AppColors.primary.withOpacity(0.3),
              borderRadius: BorderRadius.circular(8),
            ),
            child: const Icon(
              Icons.poll_rounded,
              color: Colors.white,
              size: 18,
            ),
          ),
          const SizedBox(width: 10),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  'Poll',
                  style: TextStyle(
                    color: AppColors.primary,
                    fontSize: 11,
                    fontWeight: FontWeight.w600,
                    letterSpacing: 0.5,
                  ),
                ),
                Text(
                  widget.senderName,
                  style: TextStyle(
                    color: Colors.white.withOpacity(0.7),
                    fontSize: 11,
                  ),
                ),
              ],
            ),
          ),
          if (widget.poll.isClosed || widget.poll.isExpired)
            Container(
              padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
              decoration: BoxDecoration(
                color: Colors.red.withOpacity(0.3),
                borderRadius: BorderRadius.circular(8),
              ),
              child: Text(
                'Closed',
                style: TextStyle(
                  color: Colors.red.shade300,
                  fontSize: 10,
                  fontWeight: FontWeight.w600,
                ),
              ),
            ),
        ],
      ),
    );
  }

  Widget _buildOption(PollOption option) {
    final isSelected = _selectedOptions.contains(option.index);
    final wasVoted = widget.poll.userVotes.contains(option.index);
    final percentage = option.percentage;
    final canTap = _canVote && !widget.poll.hasVoted && !_isVoting;

    return Padding(
      padding: const EdgeInsets.only(bottom: 6),
      child: GestureDetector(
        onTap: canTap ? () => _toggleOption(option.index) : null,
        child: AnimatedContainer(
          duration: const Duration(milliseconds: 200),
          decoration: BoxDecoration(
            color: Colors.white.withOpacity(0.05),
            borderRadius: BorderRadius.circular(8),
            border: Border.all(
              color: isSelected || wasVoted
                  ? AppColors.primary.withOpacity(0.6)
                  : Colors.transparent,
              width: 1.5,
            ),
          ),
          child: ClipRRect(
            borderRadius: BorderRadius.circular(7),
            child: Stack(
              children: [
                if (_showResults)
                  LayoutBuilder(
                    builder: (context, constraints) {
                      return AnimatedContainer(
                        duration: const Duration(milliseconds: 500),
                        curve: Curves.easeOutCubic,
                        width: constraints.maxWidth * (percentage / 100),
                        height: 44,
                        decoration: BoxDecoration(
                          color: wasVoted
                              ? AppColors.primary.withOpacity(0.3)
                              : Colors.white.withOpacity(0.08),
                        ),
                      );
                    },
                  ),
                Container(
                  height: 44,
                  padding: const EdgeInsets.symmetric(horizontal: 12),
                  child: Row(
                    children: [
                      AnimatedContainer(
                        duration: const Duration(milliseconds: 200),
                        width: 20,
                        height: 20,
                        decoration: BoxDecoration(
                          shape: widget.poll.allowMultipleAnswers
                              ? BoxShape.rectangle
                              : BoxShape.circle,
                          borderRadius: widget.poll.allowMultipleAnswers
                              ? BorderRadius.circular(4)
                              : null,
                          border: Border.all(
                            color: isSelected || wasVoted
                                ? AppColors.primary
                                : Colors.white.withOpacity(0.4),
                            width: 2,
                          ),
                          color: isSelected || wasVoted
                              ? AppColors.primary
                              : Colors.transparent,
                        ),
                        child: isSelected || wasVoted
                            ? const Icon(
                                Icons.check_rounded,
                                color: Colors.white,
                                size: 14,
                              )
                            : null,
                      ),
                      const SizedBox(width: 10),
                      Expanded(
                        child: Text(
                          option.text,
                          style: TextStyle(
                            color: Colors.white.withOpacity(0.9),
                            fontSize: 14,
                            fontWeight:
                                wasVoted ? FontWeight.w500 : FontWeight.normal,
                          ),
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                      if (_showResults) ...[
                        const SizedBox(width: 8),
                        Text(
                          '${percentage.toStringAsFixed(0)}%',
                          style: TextStyle(
                            color: wasVoted
                                ? AppColors.primary
                                : Colors.white.withOpacity(0.6),
                            fontSize: 13,
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                      ],
                    ],
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }

  Widget _buildFooter() {
    return Row(
      children: [
        Icon(
          Icons.how_to_vote_rounded,
          color: Colors.white.withOpacity(0.5),
          size: 14,
        ),
        const SizedBox(width: 4),
        Text(
          '${widget.poll.totalVotes} ${widget.poll.totalVotes == 1 ? 'vote' : 'votes'}',
          style: TextStyle(
            color: Colors.white.withOpacity(0.5),
            fontSize: 12,
          ),
        ),
        const Spacer(),
        if (_canVote && !widget.poll.hasVoted)
          GestureDetector(
            onTap:
                _selectedOptions.isNotEmpty && !_isVoting ? _submitVote : null,
            child: AnimatedContainer(
              duration: const Duration(milliseconds: 200),
              padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 8),
              decoration: BoxDecoration(
                color: _selectedOptions.isNotEmpty
                    ? AppColors.primary
                    : Colors.white.withOpacity(0.1),
                borderRadius: BorderRadius.circular(16),
              ),
              child: _isVoting
                  ? const SizedBox(
                      width: 16,
                      height: 16,
                      child: CircularProgressIndicator(
                        strokeWidth: 2,
                        valueColor: AlwaysStoppedAnimation(Colors.white),
                      ),
                    )
                  : Text(
                      'Vote',
                      style: TextStyle(
                        color: _selectedOptions.isNotEmpty
                            ? Colors.white
                            : Colors.white.withOpacity(0.5),
                        fontSize: 13,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
            ),
          ),
        if (widget.poll.hasVoted && !widget.poll.isClosed)
          Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              Icon(
                Icons.check_circle_rounded,
                color: AppColors.primary,
                size: 14,
              ),
              const SizedBox(width: 4),
              Text(
                'Voted',
                style: TextStyle(
                  color: AppColors.primary,
                  fontSize: 12,
                  fontWeight: FontWeight.w500,
                ),
              ),
            ],
          ),
      ],
    );
  }
}
