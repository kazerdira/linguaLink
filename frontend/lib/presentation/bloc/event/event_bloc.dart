import 'package:flutter_bloc/flutter_bloc.dart';
import '../../../core/network/api_client.dart';
import '../../../data/models/event_model.dart';
import '../../../domain/entities/event.dart';
import 'event_event.dart';
import 'event_state.dart';

class EventBloc extends Bloc<EventEvent, EventState> {
  final ApiClient _apiClient;

  // Cache data
  List<GroupEvent> _cachedEvents = [];
  String? _currentGroupId;
  int _currentOffset = 0;
  static const int _pageSize = 20;

  EventBloc({required ApiClient apiClient})
      : _apiClient = apiClient,
        super(EventInitial()) {
    on<LoadEvents>(_onLoadEvents);
    on<LoadMoreEvents>(_onLoadMoreEvents);
    on<CreateEvent>(_onCreateEvent);
    on<RSVPToEvent>(_onRSVPToEvent);
    on<DeleteEvent>(_onDeleteEvent);
    on<RefreshEvents>(_onRefreshEvents);
  }

  List<GroupEvent> get cachedEvents => _cachedEvents;

  Future<void> _onLoadEvents(
    LoadEvents event,
    Emitter<EventState> emit,
  ) async {
    try {
      emit(EventsLoading());

      _currentGroupId = event.groupId;
      _currentOffset = 0;

      final response = await _apiClient.getGroupEvents(
        event.groupId,
        limit: event.limit,
        offset: event.offset,
        upcoming: event.upcoming,
      );

      final eventsJson = response['events'] as List<dynamic>? ?? [];
      final events = eventsJson
          .map((json) => GroupEventModel.fromJson(json as Map<String, dynamic>))
          .toList();

      _cachedEvents = events;
      _currentOffset = events.length;

      final total = response['total'] as int? ?? events.length;
      final hasMore = events.length >= event.limit;

      emit(EventsLoaded(
        events: events,
        total: total,
        groupId: event.groupId,
        hasMore: hasMore,
      ));
    } catch (e) {
      emit(EventError(e.toString()));
    }
  }

  Future<void> _onLoadMoreEvents(
    LoadMoreEvents event,
    Emitter<EventState> emit,
  ) async {
    if (state is! EventsLoaded) return;
    final currentState = state as EventsLoaded;

    if (!currentState.hasMore) return;

    try {
      final response = await _apiClient.getGroupEvents(
        event.groupId,
        limit: _pageSize,
        offset: _currentOffset,
      );

      final eventsJson = response['events'] as List<dynamic>? ?? [];
      final newEvents = eventsJson
          .map((json) => GroupEventModel.fromJson(json as Map<String, dynamic>))
          .toList();

      _cachedEvents = [..._cachedEvents, ...newEvents];
      _currentOffset += newEvents.length;

      final total = response['total'] as int? ?? _cachedEvents.length;
      final hasMore = newEvents.length >= _pageSize;

      emit(currentState.copyWith(
        events: _cachedEvents,
        total: total,
        hasMore: hasMore,
      ));
    } catch (e) {
      emit(EventError(e.toString(), previousState: currentState));
    }
  }

  Future<void> _onCreateEvent(
    CreateEvent event,
    Emitter<EventState> emit,
  ) async {
    final previousState = state;

    try {
      emit(EventCreating());

      final response = await _apiClient.createEvent(
        event.groupId,
        title: event.title,
        description: event.description,
        startsAt: event.startsAt,
        endsAt: event.endsAt,
        location: event.location,
        maxAttendees: event.maxAttendees,
      );

      final eventJson = response['event'] as Map<String, dynamic>? ?? response;
      final createdEvent = GroupEventModel.fromJson(eventJson);

      // Add to cache at the beginning
      _cachedEvents = [createdEvent, ..._cachedEvents];

      emit(EventCreated(createdEvent));

      // Restore to loaded state with updated events
      if (previousState is EventsLoaded) {
        emit(previousState.copyWith(events: _cachedEvents));
      } else if (_currentGroupId != null) {
        emit(EventsLoaded(
          events: _cachedEvents,
          total: _cachedEvents.length,
          groupId: _currentGroupId!,
          hasMore: false,
        ));
      }
    } catch (e) {
      emit(EventError(e.toString(), previousState: previousState));
    }
  }

  Future<void> _onRSVPToEvent(
    RSVPToEvent event,
    Emitter<EventState> emit,
  ) async {
    final previousState = state;

    try {
      emit(EventRSVPing(event.eventId));

      final response = await _apiClient.rsvpEvent(
        event.groupId,
        event.eventId,
        status: event.status,
      );

      final eventJson = response['event'] as Map<String, dynamic>? ?? response;
      final updatedEvent = GroupEventModel.fromJson(eventJson);

      // Update cache
      _cachedEvents = _cachedEvents.map((e) {
        if (e.id == event.eventId) {
          return updatedEvent;
        }
        return e;
      }).toList();

      emit(EventRSVPed(updatedEvent));

      // Restore to loaded state
      if (previousState is EventsLoaded) {
        emit(previousState.copyWith(events: _cachedEvents));
      }
    } catch (e) {
      emit(EventError(e.toString(), previousState: previousState));
    }
  }

  Future<void> _onDeleteEvent(
    DeleteEvent event,
    Emitter<EventState> emit,
  ) async {
    final previousState = state;

    try {
      emit(EventDeleting(event.eventId));

      await _apiClient.deleteEvent(event.groupId, event.eventId);

      // Remove from cache
      _cachedEvents =
          _cachedEvents.where((e) => e.id != event.eventId).toList();

      emit(EventDeleted(event.eventId));

      // Restore to loaded state
      if (previousState is EventsLoaded) {
        emit(previousState.copyWith(
          events: _cachedEvents,
          total: _cachedEvents.length,
        ));
      }
    } catch (e) {
      emit(EventError(e.toString(), previousState: previousState));
    }
  }

  Future<void> _onRefreshEvents(
    RefreshEvents event,
    Emitter<EventState> emit,
  ) async {
    add(LoadEvents(groupId: event.groupId));
  }
}
