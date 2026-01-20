import 'package:flutter/material.dart';
import 'package:flutter_animate/flutter_animate.dart';
import 'package:intl/intl.dart';
import '../../../../core/theme/app_theme.dart';
import '../../../../domain/entities/event.dart';

/// Widget for displaying an event message in chat with inline RSVP
class EventMessageBubble extends StatefulWidget {
  final GroupEvent event;
  final bool isMe;
  final String senderName;
  final DateTime createdAt;
  final Future<void> Function(String rsvpStatus)? onRsvp;

  const EventMessageBubble({
    super.key,
    required this.event,
    required this.isMe,
    required this.senderName,
    required this.createdAt,
    this.onRsvp,
  });

  @override
  State<EventMessageBubble> createState() => _EventMessageBubbleState();
}

class _EventMessageBubbleState extends State<EventMessageBubble> {
  bool _isSubmitting = false;
  String? _pendingRsvp;

  bool get _canRsvp => !widget.event.hasEnded && widget.onRsvp != null;

  Future<void> _submitRsvp(String status) async {
    if (_isSubmitting) return;

    // If already selected, don't do anything
    if (widget.event.userRsvpStatus == status) return;

    setState(() {
      _isSubmitting = true;
      _pendingRsvp = status;
    });

    try {
      await widget.onRsvp?.call(status);
    } finally {
      if (mounted) {
        setState(() {
          _isSubmitting = false;
          _pendingRsvp = null;
        });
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
                    gradient: LinearGradient(
                      colors: [
                        Colors.orange.withOpacity(0.2),
                        Colors.deepOrange.withOpacity(0.1),
                      ],
                      begin: Alignment.topLeft,
                      end: Alignment.bottomRight,
                    ),
                    borderRadius: BorderRadius.circular(12),
                    border: Border.all(
                      color: Colors.orange.withOpacity(0.3),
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
                              widget.event.title,
                              style: const TextStyle(
                                color: Colors.white,
                                fontSize: 16,
                                fontWeight: FontWeight.w600,
                                height: 1.3,
                              ),
                            ),
                            if (widget.event.description != null &&
                                widget.event.description!.isNotEmpty) ...[
                              const SizedBox(height: 6),
                              Text(
                                widget.event.description!,
                                maxLines: 2,
                                overflow: TextOverflow.ellipsis,
                                style: TextStyle(
                                  color: Colors.white.withOpacity(0.7),
                                  fontSize: 13,
                                  height: 1.4,
                                ),
                              ),
                            ],
                            const SizedBox(height: 12),
                            _buildEventDetails(),
                            const SizedBox(height: 12),
                            _buildRsvpSection(),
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
        color: Colors.orange.withOpacity(0.2),
        borderRadius: const BorderRadius.only(
          topLeft: Radius.circular(11),
          topRight: Radius.circular(11),
        ),
      ),
      child: Row(
        children: [
          Container(
            padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
            decoration: BoxDecoration(
              color: Colors.orange.withOpacity(0.3),
              borderRadius: BorderRadius.circular(8),
            ),
            child: Column(
              children: [
                Text(
                  DateFormat('MMM').format(widget.event.startsAt).toUpperCase(),
                  style: TextStyle(
                    color: Colors.orange.shade300,
                    fontSize: 10,
                    fontWeight: FontWeight.w600,
                    letterSpacing: 0.5,
                  ),
                ),
                Text(
                  DateFormat('dd').format(widget.event.startsAt),
                  style: const TextStyle(
                    color: Colors.white,
                    fontSize: 18,
                    fontWeight: FontWeight.bold,
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(width: 12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  'Event',
                  style: TextStyle(
                    color: Colors.orange.shade300,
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
          _buildStatusBadge(),
        ],
      ),
    );
  }

  Widget _buildStatusBadge() {
    if (widget.event.hasEnded) {
      return Container(
        padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
        decoration: BoxDecoration(
          color: Colors.grey.withOpacity(0.3),
          borderRadius: BorderRadius.circular(8),
        ),
        child: const Text(
          'Ended',
          style: TextStyle(
            color: Colors.grey,
            fontSize: 10,
            fontWeight: FontWeight.w600,
          ),
        ),
      );
    } else if (widget.event.isOngoing) {
      return Container(
        padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
        decoration: BoxDecoration(
          color: Colors.green.withOpacity(0.3),
          borderRadius: BorderRadius.circular(8),
        ),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Container(
              width: 6,
              height: 6,
              decoration: const BoxDecoration(
                color: Colors.green,
                shape: BoxShape.circle,
              ),
            ),
            const SizedBox(width: 4),
            const Text(
              'Live',
              style: TextStyle(
                color: Colors.green,
                fontSize: 10,
                fontWeight: FontWeight.w600,
              ),
            ),
          ],
        ),
      );
    }
    return const SizedBox.shrink();
  }

  Widget _buildEventDetails() {
    return Column(
      children: [
        Row(
          children: [
            Icon(
              Icons.access_time_rounded,
              color: Colors.white.withOpacity(0.6),
              size: 14,
            ),
            const SizedBox(width: 6),
            Text(
              _formatEventTime(),
              style: TextStyle(
                color: Colors.white.withOpacity(0.7),
                fontSize: 12,
              ),
            ),
          ],
        ),
        if (widget.event.location != null &&
            widget.event.location!.isNotEmpty) ...[
          const SizedBox(height: 6),
          Row(
            children: [
              Icon(
                Icons.location_on_rounded,
                color: Colors.white.withOpacity(0.6),
                size: 14,
              ),
              const SizedBox(width: 6),
              Expanded(
                child: Text(
                  widget.event.location!,
                  style: TextStyle(
                    color: Colors.white.withOpacity(0.7),
                    fontSize: 12,
                  ),
                  overflow: TextOverflow.ellipsis,
                ),
              ),
            ],
          ),
        ],
      ],
    );
  }

  String _formatEventTime() {
    final startTime = DateFormat('h:mm a').format(widget.event.startsAt);
    if (widget.event.endsAt != null) {
      final endTime = DateFormat('h:mm a').format(widget.event.endsAt!);
      return '$startTime - $endTime';
    }
    return startTime;
  }

  Widget _buildRsvpSection() {
    return Column(
      children: [
        // Attendance summary
        Row(
          children: [
            Icon(
              Icons.people_rounded,
              color: Colors.white.withOpacity(0.5),
              size: 14,
            ),
            const SizedBox(width: 4),
            Text(
              '${widget.event.goingCount} going',
              style: TextStyle(
                color: Colors.white.withOpacity(0.6),
                fontSize: 12,
              ),
            ),
            if (widget.event.maybeCount > 0) ...[
              const SizedBox(width: 8),
              Text(
                '• ${widget.event.maybeCount} maybe',
                style: TextStyle(
                  color: Colors.white.withOpacity(0.4),
                  fontSize: 12,
                ),
              ),
            ],
          ],
        ),
        if (_canRsvp) ...[
          const SizedBox(height: 12),
          // RSVP buttons
          Row(
            children: [
              Expanded(
                child: _buildRsvpButton(
                  status: 'going',
                  label: 'Going',
                  icon: Icons.check_circle_outline_rounded,
                  selectedIcon: Icons.check_circle_rounded,
                  color: Colors.green,
                ),
              ),
              const SizedBox(width: 8),
              Expanded(
                child: _buildRsvpButton(
                  status: 'maybe',
                  label: 'Maybe',
                  icon: Icons.help_outline_rounded,
                  selectedIcon: Icons.help_rounded,
                  color: Colors.orange,
                ),
              ),
              const SizedBox(width: 8),
              Expanded(
                child: _buildRsvpButton(
                  status: 'not_going',
                  label: 'Can\'t go',
                  icon: Icons.cancel_outlined,
                  selectedIcon: Icons.cancel_rounded,
                  color: Colors.red,
                ),
              ),
            ],
          ),
        ] else if (widget.event.hasRsvped) ...[
          const SizedBox(height: 8),
          _buildCurrentRsvpStatus(),
        ],
      ],
    );
  }

  Widget _buildRsvpButton({
    required String status,
    required String label,
    required IconData icon,
    required IconData selectedIcon,
    required Color color,
  }) {
    final isSelected = widget.event.userRsvpStatus == status;
    final isLoading = _isSubmitting && _pendingRsvp == status;

    return GestureDetector(
      onTap: !_isSubmitting ? () => _submitRsvp(status) : null,
      child: AnimatedContainer(
        duration: const Duration(milliseconds: 200),
        padding: const EdgeInsets.symmetric(vertical: 10),
        decoration: BoxDecoration(
          color: isSelected
              ? color.withOpacity(0.3)
              : Colors.white.withOpacity(0.05),
          borderRadius: BorderRadius.circular(8),
          border: Border.all(
            color: isSelected ? color.withOpacity(0.6) : Colors.transparent,
            width: 1.5,
          ),
        ),
        child: isLoading
            ? Center(
                child: SizedBox(
                  width: 16,
                  height: 16,
                  child: CircularProgressIndicator(
                    strokeWidth: 2,
                    valueColor: AlwaysStoppedAnimation(color),
                  ),
                ),
              )
            : Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Icon(
                    isSelected ? selectedIcon : icon,
                    color: isSelected ? color : Colors.white.withOpacity(0.6),
                    size: 20,
                  ),
                  const SizedBox(height: 4),
                  Text(
                    label,
                    style: TextStyle(
                      color: isSelected ? color : Colors.white.withOpacity(0.6),
                      fontSize: 11,
                      fontWeight:
                          isSelected ? FontWeight.w600 : FontWeight.normal,
                    ),
                  ),
                ],
              ),
      ),
    );
  }

  Widget _buildCurrentRsvpStatus() {
    String label;
    IconData icon;
    Color color;

    switch (widget.event.userRsvpStatus) {
      case 'going':
        label = 'You\'re going';
        icon = Icons.check_circle_rounded;
        color = Colors.green;
        break;
      case 'maybe':
        label = 'You responded maybe';
        icon = Icons.help_rounded;
        color = Colors.orange;
        break;
      case 'not_going':
        label = 'You can\'t go';
        icon = Icons.cancel_rounded;
        color = Colors.red;
        break;
      default:
        return const SizedBox.shrink();
    }

    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
      decoration: BoxDecoration(
        color: color.withOpacity(0.2),
        borderRadius: BorderRadius.circular(8),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Icon(icon, color: color, size: 16),
          const SizedBox(width: 6),
          Text(
            label,
            style: TextStyle(
              color: color,
              fontSize: 12,
              fontWeight: FontWeight.w500,
            ),
          ),
        ],
      ),
    );
  }
}
