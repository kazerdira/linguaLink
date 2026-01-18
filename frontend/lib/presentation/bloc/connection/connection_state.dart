import 'package:equatable/equatable.dart';
import '../../../domain/entities/connection.dart';
import '../../../domain/entities/connection_request.dart';

abstract class ConnectionState extends Equatable {
  const ConnectionState();

  @override
  List<Object?> get props => [];
}

class ConnectionInitial extends ConnectionState {}

class ConnectionLoading extends ConnectionState {}

class ConnectionsLoaded extends ConnectionState {
  final List<Connection> connections;
  final int total;
  final bool hasMore;

  const ConnectionsLoaded({
    required this.connections,
    required this.total,
    this.hasMore = false,
  });

  @override
  List<Object> get props => [connections, total, hasMore];
}

class ConnectionRequestSent extends ConnectionState {
  final Connection? connection;

  const ConnectionRequestSent(this.connection);

  @override
  List<Object?> get props => [connection];
}

class ConnectionRequestAccepted extends ConnectionState {
  final String connectionId;

  const ConnectionRequestAccepted(this.connectionId);

  @override
  List<Object> get props => [connectionId];
}

class ConnectionRequestRejected extends ConnectionState {
  final String connectionId;

  const ConnectionRequestRejected(this.connectionId);

  @override
  List<Object> get props => [connectionId];
}

class ConnectionRequestCancelled extends ConnectionState {
  final String targetUserId;

  const ConnectionRequestCancelled(this.targetUserId);

  @override
  List<Object> get props => [targetUserId];
}

class ConnectionRemoved extends ConnectionState {
  final String connectionId;

  const ConnectionRemoved(this.connectionId);

  @override
  List<Object> get props => [connectionId];
}

class UserBlocked extends ConnectionState {
  final String userId;

  const UserBlocked(this.userId);

  @override
  List<Object> get props => [userId];
}

class UserUnblocked extends ConnectionState {
  final String userId;

  const UserUnblocked(this.userId);

  @override
  List<Object> get props => [userId];
}

class ConnectionRequestsLoaded extends ConnectionState {
  final List<ConnectionRequest> requests;

  const ConnectionRequestsLoaded(this.requests);

  @override
  List<Object> get props => [requests];
}

class SentConnectionRequestsLoaded extends ConnectionState {
  final List<ConnectionRequest> requests;

  const SentConnectionRequestsLoaded(this.requests);

  @override
  List<Object> get props => [requests];
}

class ConnectionError extends ConnectionState {
  final String message;

  const ConnectionError(this.message);

  @override
  List<Object> get props => [message];
}

// Real-time WebSocket states - when OTHER user makes changes
class ConnectionAcceptedByOther extends ConnectionState {
  final String userId;

  const ConnectionAcceptedByOther(this.userId);

  @override
  List<Object> get props => [userId];
}

class ConnectionRemovedByOther extends ConnectionState {
  final String userId;

  const ConnectionRemovedByOther(this.userId);

  @override
  List<Object> get props => [userId];
}

class BlockedByOther extends ConnectionState {
  final String userId;

  const BlockedByOther(this.userId);

  @override
  List<Object> get props => [userId];
}

class UnblockedByOther extends ConnectionState {
  final String userId;

  const UnblockedByOther(this.userId);

  @override
  List<Object> get props => [userId];
}
