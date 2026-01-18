import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:math';
import 'package:web_socket_channel/web_socket_channel.dart';
import 'package:web_socket_channel/io.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import '../../core/network/api_client.dart';
import 'notification_service.dart';

enum WebSocketMessageType {
  message,
  typing,
  presence,
  messageStatus,
  reaction,
  pong,
  connectionRequest,
  blockStatus,
  connectionChange,
  unknown;

  static WebSocketMessageType fromString(String type) {
    switch (type) {
      case 'message':
        return WebSocketMessageType.message;
      case 'typing':
        return WebSocketMessageType.typing;
      case 'presence':
        return WebSocketMessageType.presence;
      case 'message_status':
        return WebSocketMessageType.messageStatus;
      case 'reaction':
        return WebSocketMessageType.reaction;
      case 'pong':
        return WebSocketMessageType.pong;
      case 'connection_request':
        return WebSocketMessageType.connectionRequest;
      case 'block_status':
        return WebSocketMessageType.blockStatus;
      case 'connection_change':
        return WebSocketMessageType.connectionChange;
      default:
        return WebSocketMessageType.unknown;
    }
  }
}

class WebSocketMessage {
  final WebSocketMessageType type;
  final Map<String, dynamic> data;
  final DateTime timestamp;

  WebSocketMessage({
    required this.type,
    required this.data,
    required this.timestamp,
  });

  factory WebSocketMessage.fromJson(Map<String, dynamic> json) {
    return WebSocketMessage(
      type: WebSocketMessageType.fromString(json['type'] ?? ''),
      data: json['data'] ?? {},
      timestamp:
          DateTime.parse(json['timestamp'] ?? DateTime.now().toIso8601String()),
    );
  }
}

class WebSocketService {
  WebSocketChannel? _channel;
  Timer? _pingTimer;
  Timer? _reconnectTimer;
  int _reconnectAttempts = 0;
  static const int _maxReconnectAttempts = 5;
  final FlutterSecureStorage _storage = const FlutterSecureStorage();
  final ApiClient _apiClient;

  // Use your computer's LAN IP for physical device
  // Use 10.0.2.2 for Android emulator
  final String _baseUrl = 'ws://192.168.1.15:8080/api/v1/ws';

  // Track current chat to avoid showing notifications for active chat
  String? _currentChatId;

  // Track muted chat IDs to avoid showing notifications
  final Set<String> _mutedChatIds = {};

  // Current user ID for filtering own messages
  String? _currentUserId;

  WebSocketService({required ApiClient apiClient}) : _apiClient = apiClient;

  /// Set the current chat ID when user enters a chat (to suppress notifications)
  void setCurrentChatId(String? chatId) {
    _currentChatId = chatId;
  }

  /// Set the current user ID (to avoid notifying for own messages)
  void setCurrentUserId(String? userId) {
    _currentUserId = userId;
  }

  /// Add a chat ID to the muted set
  void muteChat(String chatId) {
    _mutedChatIds.add(chatId);
  }

  /// Remove a chat ID from the muted set
  void unmuteChat(String chatId) {
    _mutedChatIds.remove(chatId);
  }

  /// Update muted chats list (call after fetching chats)
  void updateMutedChats(Set<String> mutedIds) {
    _mutedChatIds.clear();
    _mutedChatIds.addAll(mutedIds);
  }

  // Streams for different message types
  final StreamController<WebSocketMessage> _messageController =
      StreamController<WebSocketMessage>.broadcast();
  final StreamController<Map<String, dynamic>> _typingController =
      StreamController<Map<String, dynamic>>.broadcast();
  final StreamController<Map<String, dynamic>> _presenceController =
      StreamController<Map<String, dynamic>>.broadcast();
  final StreamController<Map<String, dynamic>> _messageStatusController =
      StreamController<Map<String, dynamic>>.broadcast();
  final StreamController<Map<String, dynamic>> _reactionController =
      StreamController<Map<String, dynamic>>.broadcast();
  final StreamController<Map<String, dynamic>> _connectionRequestController =
      StreamController<Map<String, dynamic>>.broadcast();
  final StreamController<Map<String, dynamic>> _blockStatusController =
      StreamController<Map<String, dynamic>>.broadcast();
  final StreamController<Map<String, dynamic>> _connectionChangeController =
      StreamController<Map<String, dynamic>>.broadcast();
  final StreamController<bool> _connectionStateController =
      StreamController<bool>.broadcast();

  // Public streams
  Stream<WebSocketMessage> get messageStream => _messageController.stream;
  Stream<Map<String, dynamic>> get typingStream => _typingController.stream;
  Stream<Map<String, dynamic>> get presenceStream => _presenceController.stream;
  Stream<Map<String, dynamic>> get messageStatusStream =>
      _messageStatusController.stream;
  Stream<Map<String, dynamic>> get reactionStream => _reactionController.stream;
  Stream<Map<String, dynamic>> get connectionRequestStream =>
      _connectionRequestController.stream;
  Stream<Map<String, dynamic>> get blockStatusStream =>
      _blockStatusController.stream;
  Stream<Map<String, dynamic>> get connectionChangeStream =>
      _connectionChangeController.stream;
  Stream<bool> get connectionStateStream => _connectionStateController.stream;

  bool get isConnected => _channel != null;

  Future<void> connect({bool isRetryAfterRefresh = false}) async {
    try {
      final token = await _storage.read(key: 'access_token');
      if (token == null) {
        print('⚠️ WebSocket: No access token available, skipping connection');
        return;
      }

      // Use IOWebSocketChannel to set custom headers for authentication
      final uri = Uri.parse(_baseUrl);
      final webSocket = await WebSocket.connect(
        uri.toString(),
        headers: {
          'Authorization': 'Bearer $token',
        },
      );
      _channel = IOWebSocketChannel(webSocket);

      _channel!.stream.listen(
        _handleIncomingMessage,
        onError: _onError,
        onDone: _onDisconnect,
      );

      // Send ping every 30 seconds to keep connection alive
      _pingTimer?.cancel();
      _pingTimer = Timer.periodic(const Duration(seconds: 30), (_) {
        _sendPing();
      });

      _reconnectAttempts = 0;
      _connectionStateController.add(true);

      print('✅ WebSocket connected successfully');
    } catch (e) {
      print('❌ WebSocket connection failed: $e');
      _connectionStateController.add(false);

      // Check if it's a 401 error and try to refresh token
      final errorString = e.toString();
      if (errorString.contains('401') && !isRetryAfterRefresh) {
        print('🔄 WebSocket got 401, attempting to refresh token...');
        final refreshed = await _tryRefreshToken();
        if (refreshed) {
          print('✅ Token refreshed, retrying WebSocket connection...');
          await connect(isRetryAfterRefresh: true);
          return;
        }
      }

      _attemptReconnect();
    }
  }

  Future<bool> _tryRefreshToken() async {
    try {
      final refreshToken = await _storage.read(key: 'refresh_token');
      if (refreshToken == null) {
        print('⚠️ No refresh token available');
        return false;
      }

      // Use ApiClient to refresh (it handles the token storage)
      await _apiClient.refreshTokenManually(refreshToken);
      return true;
    } catch (e) {
      print('❌ Failed to refresh token: $e');
      return false;
    }
  }

  void _handleIncomingMessage(dynamic data) {
    try {
      final jsonData = jsonDecode(data);
      final wsMessage = WebSocketMessage.fromJson(jsonData);

      // Route to specific streams
      switch (wsMessage.type) {
        case WebSocketMessageType.message:
          // Add to main stream for messages
          _messageController.add(wsMessage);
          // Show notification if not viewing this chat and not muted
          _handleMessageNotification(wsMessage.data);
          break;
        case WebSocketMessageType.typing:
          _typingController.add(wsMessage.data);
          break;
        case WebSocketMessageType.presence:
          _presenceController.add(wsMessage.data);
          break;
        case WebSocketMessageType.messageStatus:
          _messageStatusController.add(wsMessage.data);
          break;
        case WebSocketMessageType.reaction:
          _reactionController.add(wsMessage.data);
          break;
        case WebSocketMessageType.connectionRequest:
          print('📬 Connection request received: ${wsMessage.data}');
          _connectionRequestController.add(wsMessage.data);
          // Show local notification
          NotificationService().showConnectionRequestNotification(
            senderName: wsMessage.data['sender_name'] ?? 'Someone',
            message: wsMessage.data['message'],
            requestId: wsMessage.data['request_id'],
          );
          break;
        case WebSocketMessageType.blockStatus:
          print('🚫 Block status change received: ${wsMessage.data}');
          _blockStatusController.add(wsMessage.data);
          break;
        case WebSocketMessageType.connectionChange:
          print('🔗 Connection change received: ${wsMessage.data}');
          _connectionChangeController.add(wsMessage.data);
          // Show notification when connection is accepted
          _handleConnectionChangeNotification(wsMessage.data);
          break;
        case WebSocketMessageType.pong:
          // Pong received - connection is alive, no action needed
          break;
        case WebSocketMessageType.unknown:
          print('⚠️ Unknown WebSocket message type: ${jsonData['type']}');
          break;
      }
    } catch (e) {
      print('❌ Error parsing WebSocket message: $e');
    }
  }

  void _onError(error) {
    print('❌ WebSocket error: $error');
    _connectionStateController.add(false);
  }

  void _onDisconnect() {
    print('🔌 WebSocket disconnected');
    _connectionStateController.add(false);
    _pingTimer?.cancel();
    _attemptReconnect();
  }

  void _attemptReconnect() {
    if (_reconnectAttempts >= _maxReconnectAttempts) {
      print('❌ Max reconnect attempts reached. Giving up.');
      return;
    }

    _reconnectAttempts++;
    final delay = Duration(
      seconds: min(30, pow(2, _reconnectAttempts).toInt()),
    );

    print(
        '🔄 Attempting to reconnect... (attempt $_reconnectAttempts/$_maxReconnectAttempts)');
    print('⏱️ Waiting ${delay.inSeconds}s before reconnecting');

    _reconnectTimer?.cancel();
    _reconnectTimer = Timer(delay, () {
      connect();
    });
  }

  void _sendPing() {
    if (_channel != null) {
      try {
        _channel!.sink.add(jsonEncode({'type': 'ping'}));
      } catch (e) {
        print('❌ Failed to send ping: $e');
      }
    }
  }

  // ============================================================================
  // OUTGOING MESSAGES
  // ============================================================================

  void sendMessage({
    required String chatId,
    required String content,
    String type = 'text',
  }) {
    _send({
      'type': 'message',
      'chat_id': chatId,
      'content': content,
    });
  }

  void sendTyping({
    required String chatId,
    required bool isTyping,
    required List<String> recipientIds,
  }) {
    _send({
      'type': 'typing',
      'data': {
        'chat_id': chatId,
        'is_typing': isTyping,
        'recipient_ids': recipientIds,
      },
    });
  }

  void sendReadReceipt({
    required String chatId,
    required String messageId,
  }) {
    _send({
      'type': 'read_receipt',
      'chat_id': chatId,
      'message_id': messageId,
    });
  }

  void sendReaction({
    required String chatId,
    required String messageId,
    required String emoji,
    bool remove = false,
  }) {
    _send({
      'type': 'reaction',
      'chat_id': chatId,
      'message_id': messageId,
      'emoji': emoji,
      'action': remove ? 'remove' : 'add',
    });
  }

  void _send(Map<String, dynamic> data) {
    if (_channel != null) {
      try {
        _channel!.sink.add(jsonEncode(data));
      } catch (e) {
        print('❌ Failed to send WebSocket message: $e');
      }
    } else {
      print('⚠️ Cannot send message: WebSocket not connected');
    }
  }

  // ============================================================================
  // NOTIFICATION HANDLERS
  // ============================================================================

  /// Handle message notification - show if not in that chat and not muted
  void _handleMessageNotification(Map<String, dynamic> data) {
    final chatId = data['chat_id'] as String?;
    final senderId = data['sender_id'] as String?;

    // Don't notify for own messages
    if (senderId == _currentUserId) return;

    // Don't notify if currently viewing this chat
    if (chatId == _currentChatId) return;

    // Don't notify if chat is muted
    if (chatId != null && _mutedChatIds.contains(chatId)) return;

    // Extract message info
    final senderName = data['sender_name'] as String? ?? 'New message';
    final content = data['content'] as String? ?? '';
    final messageType = data['type'] as String? ?? 'text';

    // Format notification body based on message type
    String notificationBody;
    switch (messageType) {
      case 'image':
        notificationBody = '📷 Photo';
        break;
      case 'voice':
        notificationBody = '🎤 Voice message';
        break;
      case 'video':
        notificationBody = '🎬 Video';
        break;
      case 'file':
        notificationBody = '📎 File';
        break;
      default:
        notificationBody =
            content.length > 100 ? '${content.substring(0, 100)}...' : content;
    }

    NotificationService().showMessageNotification(
      senderName: senderName,
      message: notificationBody,
      chatId: chatId,
    );
  }

  /// Handle connection change notification - show when connection is accepted
  void _handleConnectionChangeNotification(Map<String, dynamic> data) {
    final changeType = data['type'] as String?;

    if (changeType == 'accepted') {
      final userId = data['user_id'] as String?;
      // Show notification that connection was accepted
      NotificationService().showConnectionAcceptedNotification(
        userId: userId,
      );
    }
  }

  // ============================================================================
  // LIFECYCLE
  // ============================================================================

  void disconnect() {
    print('🔌 Closing WebSocket connection');
    _pingTimer?.cancel();
    _reconnectTimer?.cancel();
    _channel?.sink.close();
    _channel = null;
    _currentChatId = null;
    _connectionStateController.add(false);
  }

  void dispose() {
    disconnect();
    _messageController.close();
    _typingController.close();
    _presenceController.close();
    _messageStatusController.close();
    _reactionController.close();
    _connectionRequestController.close();
    _connectionStateController.close();
  }
}
