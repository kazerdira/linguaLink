import 'dart:async';
import 'package:flutter/foundation.dart';
import 'websocket_service.dart';

/// Represents the online status of a user
class UserPresence {
  final String userId;
  final bool isOnline;
  final DateTime? lastSeen;

  UserPresence({
    required this.userId,
    required this.isOnline,
    this.lastSeen,
  });
}

/// Service to track and manage user online presence across the app
class PresenceService extends ChangeNotifier {
  final WebSocketService _webSocketService;
  StreamSubscription<Map<String, dynamic>>? _presenceSubscription;

  // Cache of user presence status
  final Map<String, UserPresence> _presenceCache = {};

  PresenceService({required WebSocketService webSocketService})
      : _webSocketService = webSocketService {
    _initPresenceListener();
  }

  void _initPresenceListener() {
    _presenceSubscription = _webSocketService.presenceStream.listen((data) {
      final oderId = data['user_id'] as String?;
      // Handle both 'is_online' bool and 'status' string from backend
      final isOnline =
          data['is_online'] as bool? ?? (data['status'] == 'online');
      final lastSeenData = data['last_seen'];
      DateTime? lastSeen;

      if (lastSeenData != null) {
        if (lastSeenData is String) {
          lastSeen = DateTime.tryParse(lastSeenData);
        } else if (lastSeenData is Map) {
          // Handle Go time.Time serialization
          lastSeen = DateTime.now();
        }
      }

      if (oderId != null) {
        print(
            '📡 Presence update: $oderId is ${isOnline ? "online" : "offline"}');
        _presenceCache[oderId] = UserPresence(
          userId: oderId,
          isOnline: isOnline,
          lastSeen: lastSeen,
        );
        notifyListeners();
      }
    });
  }

  /// Get the presence status for a specific user
  UserPresence? getPresence(String userId) {
    return _presenceCache[userId];
  }

  /// Check if a user is online
  bool isUserOnline(String userId) {
    return _presenceCache[userId]?.isOnline ?? false;
  }

  /// Get the last seen time for a user
  DateTime? getLastSeen(String userId) {
    return _presenceCache[userId]?.lastSeen;
  }

  /// Stream of presence updates (can be used with StreamBuilder)
  Stream<UserPresence?> presenceUpdates(String userId) {
    return Stream.periodic(const Duration(milliseconds: 100))
        .map((_) => _presenceCache[userId])
        .distinct();
  }

  /// Get a formatted "last seen" string
  String getLastSeenText(String userId) {
    final presence = _presenceCache[userId];
    if (presence == null) return '';
    if (presence.isOnline) return 'Online';

    final lastSeen = presence.lastSeen;
    if (lastSeen == null) return 'Offline';

    final now = DateTime.now();
    final difference = now.difference(lastSeen);

    if (difference.inMinutes < 1) {
      return 'Just now';
    } else if (difference.inMinutes < 60) {
      return '${difference.inMinutes}m ago';
    } else if (difference.inHours < 24) {
      return '${difference.inHours}h ago';
    } else if (difference.inDays < 7) {
      return '${difference.inDays}d ago';
    } else {
      return '${lastSeen.day}/${lastSeen.month}/${lastSeen.year}';
    }
  }

  @override
  void dispose() {
    _presenceSubscription?.cancel();
    super.dispose();
  }
}
