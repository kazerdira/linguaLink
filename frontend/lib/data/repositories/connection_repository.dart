import 'dart:async';
import '../../core/network/api_client.dart';
import '../../domain/entities/connection.dart';
import '../../domain/entities/connection_request.dart';
import '../../domain/repositories/i_connection_repository.dart';
import '../local/dao/chat_dao.dart';
import '../local/dao/connection_dao.dart';
import '../models/connection_model.dart';
import '../models/connection_request_model.dart';
import '../services/websocket_service.dart';

/// Event for connection changes from WebSocket
class ConnectionChangeEvent {
  final String type; // 'accepted', 'removed', 'blocked', 'unblocked'
  final String userId;
  final String? connectionId;

  ConnectionChangeEvent({
    required this.type,
    required this.userId,
    this.connectionId,
  });
}

class ConnectionRepository implements IConnectionRepository {
  final ApiClient _apiClient;
  final ConnectionDao _connectionDao;
  final ChatDao _chatDao;
  final WebSocketService? _webSocketService;
  String? _currentUserId;

  // Stream controllers for real-time events
  final StreamController<ConnectionChangeEvent> _connectionChangeController =
      StreamController<ConnectionChangeEvent>.broadcast();

  /// Stream of connection changes from WebSocket
  Stream<ConnectionChangeEvent> get connectionChangeStream =>
      _connectionChangeController.stream;

  ConnectionRepository({
    ApiClient? apiClient,
    ConnectionDao? connectionDao,
    ChatDao? chatDao,
    WebSocketService? webSocketService,
  })  : _apiClient = apiClient ?? ApiClient(),
        _connectionDao = connectionDao ?? ConnectionDao(),
        _chatDao = chatDao ?? ChatDao(),
        _webSocketService = webSocketService {
    _initializeWebSocketListeners();
  }

  void _initializeWebSocketListeners() {
    // Listen to connection change events
    _webSocketService?.connectionChangeStream.listen((data) {
      print('🔗 Connection change event: $data');
      final type = data['type'] as String? ?? '';
      final userId = data['user_id'] as String? ?? '';
      final connectionId = data['connection_id'] as String?;

      _connectionChangeController.add(ConnectionChangeEvent(
        type: type,
        userId: userId,
        connectionId: connectionId,
      ));

      // Surgical cache updates instead of clearing everything
      if (type == 'removed') {
        // Remove specific connection from cache
        if (connectionId != null) {
          _connectionDao.removeConnection(connectionId);
        } else {
          _connectionDao.removeConnectionWithUser(userId);
        }
      }
      // For 'accepted', we let the UI trigger a refresh to get full data
    });

    // Listen to block status events
    _webSocketService?.blockStatusStream.listen((data) {
      print('🚫 Block status event in ConnectionRepository: $data');
      final blockerId = data['blocker_id'] as String? ?? '';
      final blocked = data['blocked'] as bool? ?? false;

      _connectionChangeController.add(ConnectionChangeEvent(
        type: blocked ? 'blocked' : 'unblocked',
        userId: blockerId,
      ));

      // Surgical update: remove/update specific connection, don't nuke entire cache
      if (blocked) {
        // When blocked, remove the friend connection (they're no longer a friend)
        _connectionDao.removeConnectionWithUser(blockerId);
      }
      // For unblock, the connection is already gone, UI will refresh if needed
    });
  }

  /// Set the current user ID (needed for connection caching)
  void setCurrentUserId(String userId) {
    _currentUserId = userId;
  }

  @override
  Future<void> sendConnectionRequest(String userId, {String? message}) async {
    await _apiClient.sendConnectionRequest(
      targetUserId: userId,
      message: message,
    );
  }

  @override
  Future<void> acceptConnectionRequest(String requestId) async {
    await _apiClient.acceptConnectionRequest(requestId);
    // Connection will be refreshed when getMyConnections is called
  }

  @override
  Future<void> rejectConnectionRequest(String requestId) async {
    await _apiClient.rejectConnectionRequest(requestId);
  }

  @override
  Future<void> cancelConnectionRequest(String requestId) async {
    await _apiClient.cancelConnectionRequest(requestId);
  }

  @override
  Future<void> cancelConnectionRequestByTarget(String targetUserId) async {
    await _apiClient.cancelConnectionRequestByTarget(targetUserId);
  }

  @override
  Future<void> blockUser(String userId) async {
    await _apiClient.blockUser(userId);

    // Update chat cache: when WE block someone, blockedByMe=true
    await _chatDao.updateBlockStatusByUserId(
      userId,
      isBlocked: true,
      blockedByMe: true,
    );

    // Refresh connections to get the blocked status
    _refreshConnectionsInBackground();
  }

  @override
  Future<void> unblockUser(String userId) async {
    await _apiClient.unblockUser(userId);

    // Update chat cache: no longer blocked
    await _chatDao.updateBlockStatusByUserId(
      userId,
      isBlocked: false,
      blockedByMe: false,
    );

    // Remove from blocked cache
    await _connectionDao.removeConnectionWithUser(userId);
  }

  @override
  Future<List<BlockedUser>> getBlockedUsers({int? limit, int? offset}) async {
    final blocked = await _apiClient.getBlockedUsers(
      limit: limit ?? 50,
      offset: offset ?? 0,
    );
    return blocked.map((json) => BlockedUser.fromJson(json)).toList();
  }

  @override
  Future<void> removeConnection(String connectionId) async {
    await _apiClient.removeConnection(connectionId);

    // Remove from cache
    await _connectionDao.removeConnection(connectionId);
  }

  @override
  Future<List<Connection>> getMyConnections({
    ConnectionStatus? status,
    int? limit,
    int? offset,
  }) async {
    // CACHE-FIRST for first page of accepted connections
    if (offset == null || offset == 0) {
      if (status == ConnectionStatus.accepted) {
        final cached = await _connectionDao.getFriends();
        if (cached.isNotEmpty) {
          _refreshConnectionsInBackground(status: status);
          return cached.map((c) => c.toEntity()).toList();
        }
      } else if (status == ConnectionStatus.blocked) {
        final cached = await _connectionDao.getBlockedUsers();
        if (cached.isNotEmpty) {
          _refreshConnectionsInBackground(status: status);
          return cached.map((c) => c.toEntity()).toList();
        }
      }
    }

    // Fetch from network
    return _fetchAndCacheConnections(
        status: status, limit: limit, offset: offset);
  }

  /// Fetch connections from network and cache them
  Future<List<Connection>> _fetchAndCacheConnections({
    ConnectionStatus? status,
    int? limit,
    int? offset,
  }) async {
    final data = await _apiClient.getMyConnections(
      status: status?.name,
      limit: limit ?? 50,
      offset: offset ?? 0,
    );
    final connections = (data['connections'] as List)
        .map((json) => ConnectionModel.fromJson(json))
        .toList();

    // Cache the results
    if (connections.isNotEmpty && _currentUserId != null) {
      await _connectionDao.saveConnections(
        connections.map((c) => c.toCached(_currentUserId!)).toList(),
      );
    }

    return connections;
  }

  /// Refresh connections in background
  void _refreshConnectionsInBackground({ConnectionStatus? status}) {
    _fetchAndCacheConnections(status: status).catchError((e) {
      print('⚠️ Background connection refresh failed: $e');
      return <Connection>[];
    });
  }

  @override
  Future<List<ConnectionRequest>> getConnectionRequests(
      {int? limit, int? offset}) async {
    // Connection requests are always fetched fresh (time-sensitive)
    final data = await _apiClient.getConnectionRequests(
      limit: limit ?? 50,
      offset: offset ?? 0,
    );
    final requests = data['requests'] as List? ?? [];
    return requests
        .map((json) => ConnectionRequestModel.fromJson(json))
        .toList();
  }

  @override
  Future<List<ConnectionRequest>> getSentConnectionRequests(
      {int? limit, int? offset}) async {
    // Sent requests are always fetched fresh
    final data = await _apiClient.getSentConnectionRequests(
      limit: limit ?? 50,
      offset: offset ?? 0,
    );
    final requests = data['requests'] as List? ?? [];
    return requests
        .map((json) => ConnectionRequestModel.fromJson(json))
        .toList();
  }

  // ========================
  // Helper Methods for Cache
  // ========================

  /// Check if a user is a friend (from cache)
  Future<bool> isFriendCached(String userId) async {
    return _connectionDao.isFriend(userId);
  }

  /// Check if a user is blocked (from cache)
  Future<bool> isBlockedCached(String userId) async {
    return _connectionDao.isBlocked(userId);
  }

  /// Get friends count from cache
  int getFriendsCount() {
    return _connectionDao.getFriendsCount();
  }

  /// Get blocked users count from cache
  int getBlockedUsersCount() {
    return _connectionDao.getBlockedUsersCount();
  }

  /// Clear all connection cache
  Future<void> clearCache() async {
    await _connectionDao.clearAll();
  }
}
