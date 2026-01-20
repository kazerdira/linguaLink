import 'package:equatable/equatable.dart';
import '../../../domain/entities/event.dart';

abstract class EventState extends Equatable {
  const EventState();

  @override
  List<Object?> get props => [];
}

/// Initial state
class EventInitial extends EventState {}

/// Loading events
class EventsLoading extends EventState {}

/// Events loaded successfully
class EventsLoaded extends EventState {
  final List<GroupEvent> events;
  final int total;
  final bool hasMore;
  final String groupId;

  const EventsLoaded({
    required this.events,
    required this.total,
    required this.groupId,
    this.hasMore = false,
  });

  @override
  List<Object?> get props => [events, total, hasMore, groupId];

  EventsLoaded copyWith({
    List<GroupEvent>? events,
    int? total,
    bool? hasMore,
    String? groupId,
  }) {
    return EventsLoaded(
      events: events ?? this.events,
      total: total ?? this.total,
      hasMore: hasMore ?? this.hasMore,
      groupId: groupId ?? this.groupId,
    );
  }
}

/// Creating an event
class EventCreating extends EventState {}

/// Event created successfully
class EventCreated extends EventState {
  final GroupEvent event;

  const EventCreated(this.event);

  @override
  List<Object?> get props => [event];
}

/// RSVPing to an event
class EventRSVPing extends EventState {
  final String eventId;

  const EventRSVPing(this.eventId);

  @override
  List<Object?> get props => [eventId];
}

/// RSVP submitted successfully
class EventRSVPed extends EventState {
  final GroupEvent event;

  const EventRSVPed(this.event);

  @override
  List<Object?> get props => [event];
}

/// Deleting an event
class EventDeleting extends EventState {
  final String eventId;

  const EventDeleting(this.eventId);

  @override
  List<Object?> get props => [eventId];
}

/// Event deleted successfully
class EventDeleted extends EventState {
  final String eventId;

  const EventDeleted(this.eventId);

  @override
  List<Object?> get props => [eventId];
}

/// Error state
class EventError extends EventState {
  final String message;
  final EventState? previousState;

  const EventError(this.message, {this.previousState});

  @override
  List<Object?> get props => [message, previousState];
}
