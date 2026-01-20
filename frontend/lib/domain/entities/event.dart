import 'package:equatable/equatable.dart';

/// Represents a group event
class GroupEvent extends Equatable {
  final String id;
  final String groupId;
  final String createdBy;
  final String creatorName;
  final String title;
  final String? description;
  final DateTime startsAt;
  final DateTime? endsAt;
  final String? location;
  final int? maxAttendees;
  final int goingCount;
  final int maybeCount;
  final int notGoingCount;
  final String? userRsvpStatus; // 'going', 'maybe', 'not_going', or null
  final DateTime createdAt;

  const GroupEvent({
    required this.id,
    required this.groupId,
    required this.createdBy,
    required this.creatorName,
    required this.title,
    this.description,
    required this.startsAt,
    this.endsAt,
    this.location,
    this.maxAttendees,
    this.goingCount = 0,
    this.maybeCount = 0,
    this.notGoingCount = 0,
    this.userRsvpStatus,
    required this.createdAt,
  });

  /// Whether the event has started
  bool get hasStarted => DateTime.now().isAfter(startsAt);

  /// Whether the event has ended
  bool get hasEnded => endsAt != null && DateTime.now().isAfter(endsAt!);

  /// Whether the event is currently happening
  bool get isOngoing => hasStarted && !hasEnded;

  /// Whether the event is upcoming
  bool get isUpcoming => !hasStarted;

  /// Whether the user has RSVPed
  bool get hasRsvped => userRsvpStatus != null;

  /// Whether the user is going
  bool get isGoing => userRsvpStatus == 'going';

  /// Whether the event is at capacity
  bool get isAtCapacity => maxAttendees != null && goingCount >= maxAttendees!;

  /// Total responses count
  int get totalResponses => goingCount + maybeCount + notGoingCount;

  @override
  List<Object?> get props => [
        id,
        groupId,
        createdBy,
        creatorName,
        title,
        description,
        startsAt,
        endsAt,
        location,
        maxAttendees,
        goingCount,
        maybeCount,
        notGoingCount,
        userRsvpStatus,
        createdAt,
      ];
}
