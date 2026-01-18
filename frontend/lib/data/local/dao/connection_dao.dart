import 'dart:convert';
import 'package:hive/hive.dart';
import '../../../domain/entities/connection.dart';
import '../../../domain/entities/user.dart';
import '../database/app_database.dart';
import '../entities/cached_connection.dart';

/// Data Access Object for cached connections (friends and blocked users)
class ConnectionDao {
  Box<CachedConnection> get _box => AppDatabase.connections;

  /// Get all accepted connections (friends)
  Future<List<CachedConnection>> getFriends() async {
    return _box.values.where((c) => c.isFriend).toList();
  }

  /// Get all blocked users
  Future<List<CachedConnection>> getBlockedUsers() async {
    return _box.values.where((c) => c.isBlocked).toList();
  }

  /// Get all connections (any status)
  Future<List<CachedConnection>> getAllConnections() async {
    return _box.values.toList();
  }

  /// Get a connection by ID
  Future<CachedConnection?> getConnection(String connectionId) async {
    return _box.get(connectionId);
  }

  /// Get connection with a specific user
  Future<CachedConnection?> getConnectionWithUser(String otherUserId) async {
    try {
      return _box.values.firstWhere((c) => c.otherUserId == otherUserId);
    } catch (_) {
      return null;
    }
  }

  /// Check if user is a friend
  Future<bool> isFriend(String userId) async {
    final connection = await getConnectionWithUser(userId);
    return connection?.isFriend ?? false;
  }

  /// Check if user is blocked
  Future<bool> isBlocked(String userId) async {
    final connection = await getConnectionWithUser(userId);
    return connection?.isBlocked ?? false;
  }

  /// Save multiple connections
  Future<void> saveConnections(List<CachedConnection> connections) async {
    final entries = <String, CachedConnection>{};
    for (final conn in connections) {
      entries[conn.id] = conn;
    }
    await _box.putAll(entries);
  }

  /// Save a single connection
  Future<void> saveConnection(CachedConnection connection) async {
    await _box.put(connection.id, connection);
  }

  /// Add a new connection
  Future<void> addConnection(CachedConnection connection) async {
    await _box.put(connection.id, connection);
  }

  /// Update connection status
  Future<void> updateConnectionStatus(
    String connectionId,
    String newStatus,
  ) async {
    final connection = _box.get(connectionId);
    if (connection != null) {
      connection.status = newStatus;
      connection.cachedAt = DateTime.now();
      if (newStatus == 'accepted') {
        connection.acceptedAt = DateTime.now();
      } else if (newStatus == 'rejected') {
        connection.rejectedAt = DateTime.now();
      }
      await connection.save();
    }
  }

  /// Remove a connection
  Future<void> removeConnection(String connectionId) async {
    await _box.delete(connectionId);
  }

  /// Remove connection with a specific user
  Future<void> removeConnectionWithUser(String otherUserId) async {
    final keysToDelete = _box
        .toMap()
        .entries
        .where((e) => e.value.otherUserId == otherUserId)
        .map((e) => e.key)
        .toList();
    await _box.deleteAll(keysToDelete);
  }

  /// Get friends count
  int getFriendsCount() {
    return _box.values.where((c) => c.isFriend).length;
  }

  /// Get blocked users count
  int getBlockedUsersCount() {
    return _box.values.where((c) => c.isBlocked).length;
  }

  /// Check if we have cached connections
  bool hasCachedConnections() {
    return _box.isNotEmpty;
  }

  /// Clear all connections
  Future<void> clearAll() async {
    await _box.clear();
  }
}

// Extension methods to convert between CachedConnection and Connection entity
extension CachedConnectionMapper on CachedConnection {
  /// Convert CachedConnection to domain Connection entity
  Connection toEntity() {
    return Connection(
      id: id,
      user1Id: user1Id,
      user2Id: user2Id,
      status: ConnectionStatus.values.firstWhere(
        (s) => s.name == status,
        orElse: () => ConnectionStatus.pending,
      ),
      message: message,
      createdAt: createdAt,
      acceptedAt: acceptedAt,
      rejectedAt: rejectedAt,
      otherUser: _parseOtherUser(),
    );
  }

  User? _parseOtherUser() {
    if (otherUserJson == null || otherUserJson!.isEmpty) return null;
    try {
      final map = jsonDecode(otherUserJson!) as Map<String, dynamic>;
      // Create a minimal User from cached data
      return User(
        id: map['id'] ?? '',
        username: map['username'] ?? '',
        email: map['email'] ?? '',
        displayName: map['display_name'],
        profilePictureUrl: map['profile_picture_url'],
        nativeLanguage: map['native_language'],
        learningLanguages: map['learning_languages'] != null
            ? List<String>.from(map['learning_languages'])
            : [],
        fluencyLevels: {},
        interests: [],
        emailVerified: false,
        createdAt: DateTime.now(),
        isOnline: map['is_online'] ?? false,
      );
    } catch (_) {
      return null;
    }
  }
}

extension ConnectionToCached on Connection {
  /// Convert domain Connection entity to CachedConnection
  CachedConnection toCached(String currentUserId) {
    // Determine which user is the "other" user
    final otherUserId = user1Id == currentUserId ? user2Id : user1Id;

    return CachedConnection(
      id: id,
      user1Id: user1Id,
      user2Id: user2Id,
      status: status.name,
      message: message,
      createdAt: createdAt,
      acceptedAt: acceptedAt,
      rejectedAt: rejectedAt,
      otherUserId: otherUserId,
      otherUserJson: _serializeOtherUser(),
    );
  }

  String? _serializeOtherUser() {
    if (otherUser == null) return null;
    return jsonEncode({
      'id': otherUser!.id,
      'username': otherUser!.username,
      'email': otherUser!.email,
      'display_name': otherUser!.displayName,
      'profile_picture_url': otherUser!.profilePictureUrl,
      'native_language': otherUser!.nativeLanguage,
      'learning_languages': otherUser!.learningLanguages,
      'is_online': otherUser!.isOnline,
    });
  }
}
