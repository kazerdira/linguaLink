import 'package:flutter_local_notifications/flutter_local_notifications.dart';

/// Callback type for handling notification taps
typedef NotificationTapCallback = void Function(String? payload, String? type);

class NotificationService {
  static final NotificationService _instance = NotificationService._internal();
  factory NotificationService() => _instance;
  NotificationService._internal();

  final FlutterLocalNotificationsPlugin _notifications =
      FlutterLocalNotificationsPlugin();

  bool _isInitialized = false;

  /// Callback for when a notification is tapped
  NotificationTapCallback? onNotificationTap;

  Future<void> initialize({NotificationTapCallback? onTap}) async {
    if (_isInitialized) return;

    onNotificationTap = onTap;

    const androidSettings =
        AndroidInitializationSettings('@mipmap/ic_launcher');

    const iosSettings = DarwinInitializationSettings(
      requestAlertPermission: true,
      requestBadgePermission: true,
      requestSoundPermission: true,
    );

    const initSettings = InitializationSettings(
      android: androidSettings,
      iOS: iosSettings,
    );

    await _notifications.initialize(
      initSettings,
      onDidReceiveNotificationResponse: _onNotificationTapped,
    );

    _isInitialized = true;
  }

  /// Set the notification tap callback (can be called after initialization)
  void setOnNotificationTap(NotificationTapCallback callback) {
    onNotificationTap = callback;
  }

  void _onNotificationTapped(NotificationResponse response) {
    // Handle notification tap - navigate to appropriate screen
    final payload = response.payload;
    if (payload != null) {
      print('🔔 Notification tapped with payload: $payload');
      // Parse payload format: "type:data" e.g., "connection_request:request_id"
      final parts = payload.split(':');
      final type = parts.isNotEmpty ? parts[0] : null;
      final data = parts.length > 1 ? parts.sublist(1).join(':') : null;
      onNotificationTap?.call(data, type);
    }
  }

  Future<void> showConnectionRequestNotification({
    required String senderName,
    String? message,
    String? requestId,
  }) async {
    const androidDetails = AndroidNotificationDetails(
      'connection_requests',
      'Connection Requests',
      channelDescription: 'Notifications for new connection requests',
      importance: Importance.high,
      priority: Priority.high,
      showWhen: true,
      icon: '@mipmap/ic_launcher',
    );

    const iosDetails = DarwinNotificationDetails(
      presentAlert: true,
      presentBadge: true,
      presentSound: true,
    );

    const notificationDetails = NotificationDetails(
      android: androidDetails,
      iOS: iosDetails,
    );

    final body = message?.isNotEmpty == true
        ? message!
        : '$senderName wants to connect with you';

    await _notifications.show(
      DateTime.now().millisecondsSinceEpoch ~/ 1000,
      'New Connection Request',
      body,
      notificationDetails,
      payload: 'connection_request:${requestId ?? ''}',
    );
  }

  Future<void> showMessageNotification({
    required String senderName,
    required String message,
    String? chatId,
  }) async {
    const androidDetails = AndroidNotificationDetails(
      'messages',
      'Messages',
      channelDescription: 'Notifications for new messages',
      importance: Importance.high,
      priority: Priority.high,
      showWhen: true,
      icon: '@mipmap/ic_launcher',
    );

    const iosDetails = DarwinNotificationDetails(
      presentAlert: true,
      presentBadge: true,
      presentSound: true,
    );

    const notificationDetails = NotificationDetails(
      android: androidDetails,
      iOS: iosDetails,
    );

    await _notifications.show(
      DateTime.now().millisecondsSinceEpoch ~/ 1000,
      senderName,
      message,
      notificationDetails,
      payload: 'message:${chatId ?? ''}',
    );
  }

  Future<void> showConnectionAcceptedNotification({
    String? userId,
  }) async {
    const androidDetails = AndroidNotificationDetails(
      'connections',
      'Connections',
      channelDescription: 'Notifications for connection updates',
      importance: Importance.high,
      priority: Priority.high,
      showWhen: true,
      icon: '@mipmap/ic_launcher',
    );

    const iosDetails = DarwinNotificationDetails(
      presentAlert: true,
      presentBadge: true,
      presentSound: true,
    );

    const notificationDetails = NotificationDetails(
      android: androidDetails,
      iOS: iosDetails,
    );

    await _notifications.show(
      DateTime.now().millisecondsSinceEpoch ~/ 1000,
      'Connection Accepted! 🎉',
      'You are now connected! Start chatting now.',
      notificationDetails,
      payload: 'connection_accepted:${userId ?? ''}',
    );
  }

  Future<void> cancelAll() async {
    await _notifications.cancelAll();
  }
}
