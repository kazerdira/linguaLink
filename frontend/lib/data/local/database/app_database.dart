import 'package:hive_flutter/hive_flutter.dart';
import '../entities/cached_chat.dart';
import '../entities/cached_message.dart';
import '../entities/cached_user.dart';
import '../entities/cached_connection.dart';

/// Centralized Hive database initialization and management
class AppDatabase {
  static final AppDatabase _instance = AppDatabase._internal();
  factory AppDatabase() => _instance;
  AppDatabase._internal();

  static bool _isInitialized = false;

  // Box names
  static const String messagesBox = 'messages';
  static const String chatsBox = 'chats';
  static const String usersBox = 'users';
  static const String connectionsBox = 'connections';
  static const String syncMetaBox = 'sync_meta';
  static const String pendingOpsBox = 'pending_ops';

  /// Initialize Hive and register all type adapters
  /// Call this once in main.dart before runApp()
  static Future<void> initialize() async {
    if (_isInitialized) return;

    // Initialize Hive for Flutter
    await Hive.initFlutter();

    // Register type adapters
    _registerAdapters();

    // Open commonly used boxes
    await _openBoxes();

    _isInitialized = true;
  }

  /// Register all Hive type adapters
  static void _registerAdapters() {
    // Type IDs:
    // 0 - CachedMessage
    // 1 - CachedChat
    // 2 - CachedUser
    // 3 - CachedConnection
    // 4 - SyncMetadata (future)
    // 5 - PendingOperation (future)

    if (!Hive.isAdapterRegistered(0)) {
      Hive.registerAdapter(CachedMessageAdapter());
    }
    if (!Hive.isAdapterRegistered(1)) {
      Hive.registerAdapter(CachedChatAdapter());
    }
    if (!Hive.isAdapterRegistered(2)) {
      Hive.registerAdapter(CachedUserAdapter());
    }
    if (!Hive.isAdapterRegistered(3)) {
      Hive.registerAdapter(CachedConnectionAdapter());
    }
  }

  /// Open all required boxes
  static Future<void> _openBoxes() async {
    await Future.wait([
      Hive.openBox<CachedMessage>(messagesBox),
      Hive.openBox<CachedChat>(chatsBox),
      Hive.openBox<CachedUser>(usersBox),
      Hive.openBox<CachedConnection>(connectionsBox),
      Hive.openBox<Map>(syncMetaBox),
    ]);
  }

  /// Get messages box
  static Box<CachedMessage> get messages =>
      Hive.box<CachedMessage>(messagesBox);

  /// Get chats box
  static Box<CachedChat> get chats => Hive.box<CachedChat>(chatsBox);

  /// Get users box
  static Box<CachedUser> get users => Hive.box<CachedUser>(usersBox);

  /// Get connections box
  static Box<CachedConnection> get connections =>
      Hive.box<CachedConnection>(connectionsBox);

  /// Get sync metadata box
  static Box<Map> get syncMeta => Hive.box<Map>(syncMetaBox);

  /// Clear all cached data (for logout)
  static Future<void> clearAll() async {
    await Future.wait([
      messages.clear(),
      chats.clear(),
      users.clear(),
      connections.clear(),
      syncMeta.clear(),
    ]);
  }

  /// Clear user-specific data but keep app settings
  static Future<void> clearUserData() async {
    await clearAll();
  }

  /// Get total cache size in bytes (approximate)
  static int getCacheSize() {
    int size = 0;
    size += messages.length * 500; // ~500 bytes per message estimate
    size += chats.length * 200; // ~200 bytes per chat
    size += users.length * 300; // ~300 bytes per user
    size += connections.length * 200; // ~200 bytes per connection
    return size;
  }

  /// Close all boxes (call on app dispose)
  static Future<void> close() async {
    await Hive.close();
    _isInitialized = false;
  }
}
