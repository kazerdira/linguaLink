import 'dart:async';
import 'package:flutter_bloc/flutter_bloc.dart';
import '../../../data/repositories/connection_repository.dart';
import '../../../domain/entities/connection.dart';
import '../../../domain/entities/connection_request.dart';
import 'connection_event.dart';
import 'connection_state.dart';

class ConnectionBloc extends Bloc<ConnectionEvent, ConnectionState> {
  final ConnectionRepository _repository;
  StreamSubscription<ConnectionChangeEvent>? _connectionChangeSubscription;

  ConnectionBloc({required ConnectionRepository repository})
      : _repository = repository,
        super(ConnectionInitial()) {
    on<LoadConnections>(_onLoadConnections);
    on<SendConnectionRequest>(_onSendConnectionRequest);
    on<CancelConnectionRequest>(_onCancelConnectionRequest);
    on<AcceptConnectionRequest>(_onAcceptConnectionRequest);
    on<RejectConnectionRequest>(_onRejectConnectionRequest);
    on<RemoveConnection>(_onRemoveConnection);
    on<LoadConnectionRequests>(_onLoadConnectionRequests);
    on<LoadSentConnectionRequests>(_onLoadSentConnectionRequests);
    on<BlockUser>(_onBlockUser);
    on<UnblockUser>(_onUnblockUser);
    on<ConnectionChangedFromWebSocket>(_onConnectionChangedFromWebSocket);

    // Subscribe to WebSocket connection changes
    _connectionChangeSubscription =
        _repository.connectionChangeStream.listen((event) {
      print('🔗 ConnectionBloc received change: ${event.type}');
      add(ConnectionChangedFromWebSocket(
        type: event.type,
        userId: event.userId,
        connectionId: event.connectionId,
      ));
    });
  }

  @override
  Future<void> close() {
    _connectionChangeSubscription?.cancel();
    return super.close();
  }

  Future<void> _onConnectionChangedFromWebSocket(
    ConnectionChangedFromWebSocket event,
    Emitter<ConnectionState> emit,
  ) async {
    print('🔗 Processing connection change: ${event.type}');

    // Emit the change event so listeners can react
    switch (event.type) {
      case 'accepted':
        emit(ConnectionAcceptedByOther(event.userId));
        break;
      case 'removed':
        emit(ConnectionRemovedByOther(event.userId));
        break;
      case 'blocked':
        emit(BlockedByOther(event.userId));
        break;
      case 'unblocked':
        emit(UnblockedByOther(event.userId));
        break;
    }

    // Automatically reload connections after any change (silent to avoid shimmer)
    add(const LoadConnections(status: 'accepted', silent: true));
  }

  Future<void> _onLoadConnections(
    LoadConnections event,
    Emitter<ConnectionState> emit,
  ) async {
    try {
      // Only show loading shimmer if not a silent refresh
      if (!event.silent) {
        emit(ConnectionLoading());
      }

      // Convert string status to ConnectionStatus enum if provided
      ConnectionStatus? status;
      if (event.status != null) {
        status = ConnectionStatus.fromString(event.status!);
      }

      final connections = await _repository.getMyConnections(
        status: status,
        limit: event.limit,
        offset: event.offset,
      );

      final total = connections.length;
      final hasMore = connections.length >= event.limit;

      emit(ConnectionsLoaded(
        connections: connections,
        total: total,
        hasMore: hasMore,
      ));
    } catch (e) {
      emit(ConnectionError(e.toString()));
    }
  }

  Future<void> _onSendConnectionRequest(
    SendConnectionRequest event,
    Emitter<ConnectionState> emit,
  ) async {
    try {
      emit(ConnectionLoading());

      await _repository.sendConnectionRequest(
        event.targetUserId,
        message: event.message,
      );

      emit(ConnectionRequestSent(null));
    } catch (e) {
      emit(ConnectionError(e.toString()));
    }
  }

  Future<void> _onCancelConnectionRequest(
    CancelConnectionRequest event,
    Emitter<ConnectionState> emit,
  ) async {
    try {
      await _repository.cancelConnectionRequestByTarget(event.targetUserId);
      emit(ConnectionRequestCancelled(event.targetUserId));
    } catch (e) {
      emit(ConnectionError(e.toString()));
    }
  }

  Future<void> _onAcceptConnectionRequest(
    AcceptConnectionRequest event,
    Emitter<ConnectionState> emit,
  ) async {
    // Store the current requests for optimistic update
    List<ConnectionRequest>? previousRequests;
    if (state is ConnectionRequestsLoaded) {
      previousRequests = (state as ConnectionRequestsLoaded).requests;
    }

    try {
      // Optimistic update: immediately remove from pending list
      if (previousRequests != null) {
        final updatedRequests =
            previousRequests.where((r) => r.id != event.connectionId).toList();
        emit(ConnectionRequestsLoaded(updatedRequests));
      }

      await _repository.acceptConnectionRequest(event.connectionId);

      // Emit accepted state - listeners will handle refreshing connections
      emit(ConnectionRequestAccepted(event.connectionId));

      // No need to re-fetch - optimistic update is correct
      // The accepted request is already removed from the list
    } catch (e) {
      emit(ConnectionError(e.toString()));
      // Restore original state on error
      if (previousRequests != null) {
        emit(ConnectionRequestsLoaded(previousRequests));
      }
    }
  }

  Future<void> _onRejectConnectionRequest(
    RejectConnectionRequest event,
    Emitter<ConnectionState> emit,
  ) async {
    // Store the current requests for optimistic update
    List<ConnectionRequest>? previousRequests;
    if (state is ConnectionRequestsLoaded) {
      previousRequests = (state as ConnectionRequestsLoaded).requests;
    }

    try {
      // Optimistic update: immediately remove from pending list
      if (previousRequests != null) {
        final updatedRequests =
            previousRequests.where((r) => r.id != event.connectionId).toList();
        emit(ConnectionRequestsLoaded(updatedRequests));
      }

      await _repository.rejectConnectionRequest(event.connectionId);

      // Emit rejected state
      emit(ConnectionRequestRejected(event.connectionId));

      // No need to re-fetch - optimistic update is correct
    } catch (e) {
      emit(ConnectionError(e.toString()));
      // Restore original state on error
      if (previousRequests != null) {
        emit(ConnectionRequestsLoaded(previousRequests));
      }
    }
  }

  Future<void> _onLoadConnectionRequests(
    LoadConnectionRequests event,
    Emitter<ConnectionState> emit,
  ) async {
    try {
      emit(ConnectionLoading());
      final requests = await _repository.getConnectionRequests(
        limit: event.limit,
        offset: event.offset,
      );
      emit(ConnectionRequestsLoaded(requests));
    } catch (e) {
      emit(ConnectionError(e.toString()));
    }
  }

  Future<void> _onLoadSentConnectionRequests(
    LoadSentConnectionRequests event,
    Emitter<ConnectionState> emit,
  ) async {
    try {
      emit(ConnectionLoading());
      final requests = await _repository.getSentConnectionRequests(
        limit: event.limit,
        offset: event.offset,
      );
      emit(SentConnectionRequestsLoaded(requests));
    } catch (e) {
      emit(ConnectionError(e.toString()));
    }
  }

  Future<void> _onBlockUser(
    BlockUser event,
    Emitter<ConnectionState> emit,
  ) async {
    try {
      await _repository.blockUser(event.userId);
      emit(UserBlocked(event.userId));
    } catch (e) {
      emit(ConnectionError(e.toString()));
    }
  }

  Future<void> _onRemoveConnection(
    RemoveConnection event,
    Emitter<ConnectionState> emit,
  ) async {
    try {
      await _repository.removeConnection(event.connectionId);
      emit(ConnectionRemoved(event.connectionId));
      // Reload the connections to refresh the list
      add(const LoadConnections());
    } catch (e) {
      emit(ConnectionError(e.toString()));
    }
  }

  Future<void> _onUnblockUser(
    UnblockUser event,
    Emitter<ConnectionState> emit,
  ) async {
    try {
      await _repository.unblockUser(event.userId);
      emit(UserUnblocked(event.userId));
    } catch (e) {
      emit(ConnectionError(e.toString()));
    }
  }
}
