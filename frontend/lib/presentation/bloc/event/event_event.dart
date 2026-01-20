import 'package:equatable/equatable.dart';

abstract class EventEvent extends Equatable {
  const EventEvent();

  @override
  List<Object?> get props => [];
}

/// Load events for a group
class LoadEvents extends EventEvent {
  final String groupId;
  final int limit;
  final int offset;
  final bool? upcoming;

  const LoadEvents({
    required this.groupId,
    this.limit = 20,
    this.offset = 0,
    this.upcoming,
  });

  @override
  List<Object?> get props => [groupId, limit, offset, upcoming];
}

/// Load more events (pagination)
class LoadMoreEvents extends EventEvent {
  final String groupId;

  const LoadMoreEvents({required this.groupId});

  @override
  List<Object?> get props => [groupId];
}

/// Create a new event
class CreateEvent extends EventEvent {
  final String groupId;
  final String title;
  final String? description;
  final DateTime startsAt;
  final DateTime? endsAt;
  final String? location;
  final int? maxAttendees;

  const CreateEvent({
    required this.groupId,
    required this.title,
    this.description,
    required this.startsAt,
    this.endsAt,
    this.location,
    this.maxAttendees,
  });

  @override
  List<Object?> get props => [
        groupId,
        title,
        description,
        startsAt,
        endsAt,
        location,
        maxAttendees,
      ];
}

/// RSVP to an event
class RSVPToEvent extends EventEvent {
  final String groupId;
  final String eventId;
  final String status; // 'going', 'maybe', 'not_going'

  const RSVPToEvent({
    required this.groupId,
    required this.eventId,
    required this.status,
  });

  @override
  List<Object?> get props => [groupId, eventId, status];
}

/// Delete an event
class DeleteEvent extends EventEvent {
  final String groupId;
  final String eventId;

  const DeleteEvent({
    required this.groupId,
    required this.eventId,
  });

  @override
  List<Object?> get props => [groupId, eventId];
}

/// Refresh events
class RefreshEvents extends EventEvent {
  final String groupId;

  const RefreshEvents({required this.groupId});

  @override
  List<Object?> get props => [groupId];
}
