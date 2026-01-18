import 'dart:async';
import 'package:connectivity_plus/connectivity_plus.dart';
import '../local/dao/chat_dao.dart';
import '../local/dao/connection_dao.dart';
import '../local/dao/message_dao.dart';
import '../local/dao/user_dao.dart';
import '../local/database/app_database.dart';

/// Service for background synchronization, cache management, and offline support
class SyncService {
  final ChatDao _chatDao;
  final MessageDao _messageDao;
  final UserDao _userDao;
  final ConnectionDao _connectionDao;

  StreamSubscription<ConnectivityResult>? _connectivitySubscription;
  Timer? _cleanupTimer;
  bool _isOnline = true;

  /// Callback to trigger sync operations (to be set by repository layer)
  Function()? onConnectivityRestored;

  SyncService({
    ChatDao? chatDao,
    MessageDao? messageDao,
    UserDao? userDao,
    ConnectionDao? connectionDao,
  })  : _chatDao = chatDao ?? ChatDao(),
        _messageDao = messageDao ?? MessageDao(),
        _userDao = userDao ?? UserDao(),
        _connectionDao = connectionDao ?? ConnectionDao();

  /// Initialize the sync service
  Future<void> initialize() async {
    // Listen to connectivity changes
    _connectivitySubscription =
        Connectivity().onConnectivityChanged.listen(_handleConnectivityChange);

    // Check initial connectivity
    final result = await Connectivity().checkConnectivity();
    _isOnline = result != ConnectivityResult.none;

    // Schedule periodic cache cleanup (every 6 hours)
    _cleanupTimer = Timer.periodic(
      const Duration(hours: 6),
      (_) => cleanupStaleCache(),
    );

    print('✅ SyncService initialized, online: $_isOnline');
  }

  /// Handle connectivity changes
  void _handleConnectivityChange(ConnectivityResult result) {
    final wasOffline = !_isOnline;
    _isOnline = result != ConnectivityResult.none;

    print('📶 Connectivity changed: online=$_isOnline');

    if (wasOffline && _isOnline) {
      // Connectivity restored - trigger sync
      print('🔄 Connectivity restored, triggering sync...');
      onConnectivityRestored?.call();
    }
  }

  /// Check if currently online
  bool get isOnline => _isOnline;

  // ========================
  // Cache Cleanup Operations
  // ========================

  /// Clean up stale cache data
  Future<void> cleanupStaleCache() async {
    print('🧹 Starting cache cleanup...');

    try {
      // Clear old messages (older than 30 days)
      final messagesCleared = await _messageDao.clearOldMessages(
        const Duration(days: 30),
      );
      print('  - Cleared $messagesCleared old messages');

      // Clear expired user profiles (older than 24 hours for non-friends)
      final usersCleared = await _userDao.clearExpiredUsers();
      print('  - Cleared $usersCleared expired user profiles');

      print('✅ Cache cleanup completed');
    } catch (e) {
      print('❌ Cache cleanup failed: $e');
    }
  }

  /// Get cache statistics
  Map<String, dynamic> getCacheStats() {
    return {
      'chats': _chatDao.getChatCount(),
      'messages': AppDatabase.messages.length,
      'users': _userDao.getCachedUserCount(),
      'friends': _connectionDao.getFriendsCount(),
      'blocked': _connectionDao.getBlockedUsersCount(),
      'estimatedSizeBytes': AppDatabase.getCacheSize(),
    };
  }

  // ========================
  // Data Freshness Tracking
  // ========================

  /// Get last sync timestamp for a data type
  Future<DateTime?> getLastSyncTime(String dataType) async {
    try {
      final meta = AppDatabase.syncMeta.get(dataType);
      if (meta != null && meta['lastSync'] != null) {
        return DateTime.parse(meta['lastSync'] as String);
      }
    } catch (_) {}
    return null;
  }

  /// Update last sync timestamp
  Future<void> updateLastSyncTime(String dataType) async {
    await AppDatabase.syncMeta.put(dataType, {
      'lastSync': DateTime.now().toIso8601String(),
    });
  }

  /// Check if data needs refresh (older than threshold)
  Future<bool> needsRefresh(String dataType, Duration threshold) async {
    final lastSync = await getLastSyncTime(dataType);
    if (lastSync == null) return true;
    return DateTime.now().difference(lastSync) > threshold;
  }

  // ========================
  // Cache Clear Operations
  // ========================

  /// Clear all caches (for logout)
  Future<void> clearAllCaches() async {
    print('🗑️ Clearing all caches...');
    await AppDatabase.clearAll();
    print('✅ All caches cleared');
  }

  /// Clear user-specific caches but keep app settings
  Future<void> clearUserCaches() async {
    print('🗑️ Clearing user caches...');
    await AppDatabase.clearUserData();
    print('✅ User caches cleared');
  }

  // ========================
  // Offline Queue (Future)
  // ========================

  /// Get count of pending operations
  Future<int> getPendingOperationsCount() async {
    final pendingMessages = await _messageDao.getPendingMessages();
    return pendingMessages.length;
  }

  /// Check if there are pending operations
  Future<bool> hasPendingOperations() async {
    return (await getPendingOperationsCount()) > 0;
  }

  // ========================
  // Lifecycle
  // ========================

  /// Dispose the sync service
  void dispose() {
    _connectivitySubscription?.cancel();
    _cleanupTimer?.cancel();
    print('🔴 SyncService disposed');
  }
}

/// Data type constants for sync tracking
class SyncDataTypes {
  static const String chats = 'chats';
  static const String messages = 'messages';
  static const String connections = 'connections';
  static const String profile = 'profile';
}
