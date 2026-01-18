import '../entities/connection.dart';
import '../entities/connection_request.dart';

/// Represents a blocked user
class BlockedUser {
  final String id;
  final String userId;
  final String username;
  final DateTime blockedAt;

  const BlockedUser({
    required this.id,
    required this.userId,
    required this.username,
    required this.blockedAt,
  });

  factory BlockedUser.fromJson(Map<String, dynamic> json) {
    return BlockedUser(
      id: json['id'] ?? '',
      userId: json['user_id'] ?? '',
      username: json['username'] ?? '',
      blockedAt: json['blocked_at'] != null
          ? DateTime.parse(json['blocked_at'])
          : DateTime.now(),
    );
  }
}

abstract class IConnectionRepository {
  Future<void> sendConnectionRequest(String userId, {String? message});
  Future<void> acceptConnectionRequest(String requestId);
  Future<void> rejectConnectionRequest(String requestId);
  Future<void> cancelConnectionRequest(String requestId);
  Future<void> cancelConnectionRequestByTarget(String targetUserId);
  Future<void> removeConnection(String connectionId);
  Future<void> blockUser(String userId);
  Future<void> unblockUser(String userId);
  Future<List<BlockedUser>> getBlockedUsers({int? limit, int? offset});
  Future<List<Connection>> getMyConnections({
    ConnectionStatus? status,
    int? limit,
    int? offset,
  });
  Future<List<ConnectionRequest>> getConnectionRequests(
      {int? limit, int? offset});
  Future<List<ConnectionRequest>> getSentConnectionRequests(
      {int? limit, int? offset});
}
