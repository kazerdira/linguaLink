import 'package:equatable/equatable.dart';

abstract class ConnectionEvent extends Equatable {
  const ConnectionEvent();

  @override
  List<Object?> get props => [];
}

class LoadConnections extends ConnectionEvent {
  final String? status;
  final int limit;
  final int offset;
  final bool silent; // When true, don't show loading shimmer

  const LoadConnections({
    this.status,
    this.limit = 20,
    this.offset = 0,
    this.silent = false,
  });

  @override
  List<Object?> get props => [status, limit, offset, silent];
}

class SendConnectionRequest extends ConnectionEvent {
  final String targetUserId;
  final String? message;

  const SendConnectionRequest({
    required this.targetUserId,
    this.message,
  });

  @override
  List<Object?> get props => [targetUserId, message];
}

class AcceptConnectionRequest extends ConnectionEvent {
  final String connectionId;

  const AcceptConnectionRequest(this.connectionId);

  @override
  List<Object> get props => [connectionId];
}

class RejectConnectionRequest extends ConnectionEvent {
  final String connectionId;

  const RejectConnectionRequest(this.connectionId);

  @override
  List<Object> get props => [connectionId];
}

class CancelConnectionRequest extends ConnectionEvent {
  final String targetUserId;

  const CancelConnectionRequest({required this.targetUserId});

  @override
  List<Object> get props => [targetUserId];
}

class RemoveConnection extends ConnectionEvent {
  final String connectionId;

  const RemoveConnection(this.connectionId);

  @override
  List<Object> get props => [connectionId];
}

class LoadConnectionRequests extends ConnectionEvent {
  final int limit;
  final int offset;

  const LoadConnectionRequests({this.limit = 50, this.offset = 0});

  @override
  List<Object> get props => [limit, offset];
}

class LoadSentConnectionRequests extends ConnectionEvent {
  final int limit;
  final int offset;

  const LoadSentConnectionRequests({this.limit = 50, this.offset = 0});

  @override
  List<Object> get props => [limit, offset];
}

class BlockUser extends ConnectionEvent {
  final String userId;
  final String? reason;

  const BlockUser({
    required this.userId,
    this.reason,
  });

  @override
  List<Object?> get props => [userId, reason];
}

class UnblockUser extends ConnectionEvent {
  final String userId;

  const UnblockUser(this.userId);

  @override
  List<Object> get props => [userId];
}

/// Event triggered when a connection change is received from WebSocket
class ConnectionChangedFromWebSocket extends ConnectionEvent {
  final String type; // 'accepted', 'removed', 'blocked', 'unblocked'
  final String userId;
  final String? connectionId;

  const ConnectionChangedFromWebSocket({
    required this.type,
    required this.userId,
    this.connectionId,
  });

  @override
  List<Object?> get props => [type, userId, connectionId];
}
