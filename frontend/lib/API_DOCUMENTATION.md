# LinguaLink Backend API Documentation

**Base URL:** `http://localhost:8080/api/v1`

This document describes all API endpoints and WebSocket communication based on the actual backend implementation.

---

## 📋 Table of Contents

1. [Authentication APIs](#authentication-apis)
2. [User APIs](#user-apis)
3. [Connection APIs](#connection-apis)
4. [Group APIs](#group-apis)
5. [Chat APIs](#chat-apis)
6. [WebSocket Communication](#websocket-communication)
7. [Error Handling](#error-handling)
8. [Data Models](#data-models)

---

## 🔐 Authentication APIs

### Register User

**Endpoint:** `POST /auth/register`

**Request Body:**
```json
{
  "username": "john_doe",
  "email": "john@example.com",
  "password": "SecurePass123!"
}
```

**Response:** `201 Created`
```json
{
  "user": {
    "id": "695efce711f6a88b17f27f7b",
    "username": "john_doe",
    "email": "john@example.com",
    "profile_completion": 0,
    "display_name": "",
    "profile_picture_url": ""
  }
}
```

**Validation Rules:**
- Username: 3-30 characters, alphanumeric and underscores
- Email: Valid email format
- Password: Min 8 characters, at least 1 uppercase, 1 lowercase, 1 number

---

### Login

**Endpoint:** `POST /auth/login`

**Request Body:**
```json
{
  "email": "john@example.com",
  "password": "SecurePass123!",
  "device_id": "device-uuid-123",
  "device_type": "mobile"
}
```

**Device Types:** `mobile`, `web`, `desktop`, `tablet`

**Response:** `200 OK`
```json
{
  "tokens": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "XaqVxRutzPQ-6CDwm1ieUlDTNnxqJm8F4xQeGEmx1kE=",
    "token_type": "Bearer",
    "access_token_expires_at": "2026-01-08T01:55:07Z",
    "refresh_token_expires_at": "2026-02-07T01:40:07Z"
  },
  "user": {
    "id": "695efce711f6a88b17f27f7b",
    "username": "john_doe",
    "email": "john@example.com",
    "display_name": "",
    "profile_picture_url": "",
    "profile_completion": 0
  }
}
```

**Notes:**
- Email must be verified before login
- Access token expires in 15 minutes
- Refresh token expires in 30 days
- Use `device_id` to track sessions across app restarts

---

### Logout

**Endpoint:** `POST /auth/logout`

**Headers:**
```
Authorization: Bearer {access_token}
```

**Request Body:**
```json
{
  "device_id": "device-uuid-123"
}
```

**Response:** `200 OK`
```json
{
  "message": "Logged out successfully"
}
```

---

### Refresh Token

**Endpoint:** `POST /auth/refresh`

**Request Body:**
```json
{
  "refresh_token": "XaqVxRutzPQ-6CDwm1ieUlDTNnxqJm8F4xQeGEmx1kE="
}
```

**Response:** `200 OK`
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "access_token_expires_at": "2026-01-08T02:10:07Z"
}
```

---

## 👤 User APIs

### Search Users

**Endpoint:** `GET /users/search`

**Headers:**
```
Authorization: Bearer {access_token}
```

**Query Parameters:**
- `q` (required): Search query (min 2 characters)
- `limit` (optional): Results per page (default: 20, max: 100)
- `offset` (optional): Pagination offset (default: 0)

**Example:**
```
GET /users/search?q=john&limit=10&offset=0
```

**Response:** `200 OK`
```json
{
  "users": [
    {
      "id": "695efce711f6a88b17f27f7b",
      "username": "john_doe",
      "display_name": "John Doe",
      "profile_picture_url": "https://...",
      "native_language": "en",
      "learning_languages": ["es", "fr"]
    }
  ],
  "total": 1,
  "limit": 10,
  "offset": 0
}
```

---

### Get User Profile

**Endpoint:** `GET /users/{user_id}`

**Headers:**
```
Authorization: Bearer {access_token}
```

**Response:** `200 OK`
```json
{
  "id": "695efce711f6a88b17f27f7b",
  "username": "john_doe",
  "email": "john@example.com",
  "display_name": "John Doe",
  "bio": "Language enthusiast",
  "profile_picture_url": "https://...",
  "native_language": "en",
  "learning_languages": ["es", "fr"],
  "fluency_levels": {
    "es": "intermediate",
    "fr": "beginner"
  },
  "interests": ["travel", "music"],
  "profile_completion": 75,
  "created_at": "2026-01-01T00:00:00Z"
}
```

---

### Update Profile

**Endpoint:** `PUT /users/profile`

**Headers:**
```
Authorization: Bearer {access_token}
```

**Request Body:**
```json
{
  "display_name": "John Doe",
  "bio": "Language enthusiast from NYC",
  "native_language": "en",
  "learning_languages": ["es", "fr", "ja"],
  "fluency_levels": {
    "es": "intermediate",
    "fr": "beginner",
    "ja": "beginner"
  },
  "interests": ["travel", "music", "cooking"]
}
```

**Response:** `200 OK`
```json
{
  "message": "Profile updated successfully",
  "profile_completion": 80
}
```

---

### Update Profile Picture

**Endpoint:** `POST /users/profile/picture`

**Headers:**
```
Authorization: Bearer {access_token}
Content-Type: multipart/form-data
```

**Request Body:**
```
FormData: {
  "file": <image file>
}
```

**Response:** `200 OK`
```json
{
  "profile_picture_url": "https://storage.example.com/profiles/user_123.jpg"
}
```

---

## 🔗 Connection APIs

### Send Connection Request

**Endpoint:** `POST /connections/request`

**Headers:**
```
Authorization: Bearer {access_token}
```

**Request Body:**
```json
{
  "target_user_id": "695efce711f6a88b17f27f7b",
  "message": "Hi! I'd like to practice Spanish with you."
}
```

**Response:** `201 Created`
```json
{
  "connection": {
    "id": "conn_123",
    "user1_id": "current_user_id",
    "user2_id": "695efce711f6a88b17f27f7b",
    "status": "pending",
    "created_at": "2026-01-08T00:00:00Z"
  }
}
```

**Connection Status Values:**
- `pending` - Request sent, awaiting acceptance
- `accepted` - Connection established
- `rejected` - Request rejected
- `blocked` - User blocked

---

### Accept Connection Request

**Endpoint:** `POST /connections/{connection_id}/accept`

**Headers:**
```
Authorization: Bearer {access_token}
```

**Response:** `200 OK`
```json
{
  "connection": {
    "id": "conn_123",
    "user1_id": "user1_id",
    "user2_id": "user2_id",
    "status": "accepted",
    "accepted_at": "2026-01-08T00:00:00Z"
  }
}
```

---

### Get My Connections

**Endpoint:** `GET /connections`

**Headers:**
```
Authorization: Bearer {access_token}
```

**Query Parameters:**
- `status` (optional): Filter by status (`pending`, `accepted`)
- `limit` (optional): Results per page (default: 20)
- `offset` (optional): Pagination offset (default: 0)

**Response:** `200 OK`
```json
{
  "connections": [
    {
      "id": "conn_123",
      "user": {
        "id": "695efce711f6a88b17f27f7b",
        "username": "jane_doe",
        "display_name": "Jane Doe",
        "profile_picture_url": "https://...",
        "online": true
      },
      "status": "accepted",
      "created_at": "2026-01-08T00:00:00Z"
    }
  ],
  "total": 1
}
```

---

### Block User

**Endpoint:** `POST /users/{user_id}/block`

**Headers:**
```
Authorization: Bearer {access_token}
```

**Request Body:**
```json
{
  "reason": "spam"
}
```

**Block Reasons:** `spam`, `harassment`, `inappropriate`, `other`

**Response:** `200 OK`
```json
{
  "message": "User blocked successfully"
}
```

---

### Unblock User

**Endpoint:** `DELETE /users/{user_id}/block`

**Headers:**
```
Authorization: Bearer {access_token}
```

**Response:** `200 OK`
```json
{
  "message": "User unblocked successfully"
}
```

---

## 👥 Group APIs

### Create Group

**Endpoint:** `POST /groups`

**Headers:**
```
Authorization: Bearer {access_token}
```

**Request Body:**
```json
{
  "name": "Spanish Learners",
  "description": "A group for intermediate Spanish learners",
  "language_focus": "es",
  "is_public": true,
  "max_members": 50
}
```

**Response:** `201 Created`
```json
{
  "group": {
    "id": "group_123",
    "name": "Spanish Learners",
    "description": "A group for intermediate Spanish learners",
    "language_focus": "es",
    "is_public": true,
    "max_members": 50,
    "member_count": 1,
    "creator_id": "current_user_id",
    "created_at": "2026-01-08T00:00:00Z"
  }
}
```

---

### Get Group Details

**Endpoint:** `GET /groups/{group_id}`

**Headers:**
```
Authorization: Bearer {access_token}
```

**Response:** `200 OK`
```json
{
  "id": "group_123",
  "name": "Spanish Learners",
  "description": "A group for intermediate Spanish learners",
  "language_focus": "es",
  "is_public": true,
  "max_members": 50,
  "member_count": 15,
  "creator": {
    "id": "creator_id",
    "username": "john_doe",
    "display_name": "John Doe"
  },
  "created_at": "2026-01-08T00:00:00Z"
}
```

---

### Join Group

**Endpoint:** `POST /groups/{group_id}/join`

**Headers:**
```
Authorization: Bearer {access_token}
```

**Request Body:** (Optional for public groups)
```json
{
  "message": "I'd like to join to improve my Spanish"
}
```

**Response:** `200 OK`
```json
{
  "membership": {
    "group_id": "group_123",
    "user_id": "current_user_id",
    "role": "member",
    "joined_at": "2026-01-08T00:00:00Z"
  }
}
```

**Group Roles:**
- `creator` - Group creator (full permissions)
- `admin` - Can manage members and settings
- `moderator` - Can manage messages
- `member` - Regular member

---

### Leave Group

**Endpoint:** `POST /groups/{group_id}/leave`

**Headers:**
```
Authorization: Bearer {access_token}
```

**Response:** `200 OK`
```json
{
  "message": "Left group successfully"
}
```

---

### Search Groups

**Endpoint:** `GET /groups/search`

**Headers:**
```
Authorization: Bearer {access_token}
```

**Query Parameters:**
- `q` (optional): Search query
- `language` (optional): Filter by language (e.g., "es", "fr")
- `is_public` (optional): Filter by visibility (true/false)
- `limit` (optional): Results per page (default: 20)
- `offset` (optional): Pagination offset (default: 0)

**Response:** `200 OK`
```json
{
  "groups": [
    {
      "id": "group_123",
      "name": "Spanish Learners",
      "description": "A group for intermediate Spanish learners",
      "language_focus": "es",
      "is_public": true,
      "member_count": 15,
      "max_members": 50
    }
  ],
  "total": 1
}
```

---

## 💬 Chat APIs

### Get Chat History

**Endpoint:** `GET /chats/{chat_id}/messages`

**Headers:**
```
Authorization: Bearer {access_token}
```

**Query Parameters:**
- `limit` (optional): Number of messages (default: 50, max: 100)
- `before` (optional): Message ID to fetch messages before (for pagination)

**Response:** `200 OK`
```json
{
  "messages": [
    {
      "id": "msg_123",
      "chat_id": "chat_456",
      "sender": {
        "id": "user_123",
        "username": "john_doe",
        "display_name": "John Doe",
        "profile_picture_url": "https://..."
      },
      "content": "Hello! How are you?",
      "type": "text",
      "reactions": [
        {
          "user_id": "user_456",
          "emoji": "👍",
          "created_at": "2026-01-08T00:01:00Z"
        }
      ],
      "created_at": "2026-01-08T00:00:00Z"
    }
  ],
  "has_more": true
}
```

**Message Types:**
- `text` - Text message
- `image` - Image message
- `voice` - Voice message
- `file` - File attachment

---

### Send Message

**Endpoint:** `POST /chats/{chat_id}/messages`

**Headers:**
```
Authorization: Bearer {access_token}
```

**Request Body (Text):**
```json
{
  "content": "Hello! How are you?",
  "type": "text"
}
```

**Request Body (Image/File):**
```
Content-Type: multipart/form-data

FormData: {
  "type": "image",
  "file": <image file>
}
```

**Response:** `201 Created`
```json
{
  "message": {
    "id": "msg_123",
    "chat_id": "chat_456",
    "sender_id": "current_user_id",
    "content": "Hello! How are you?",
    "type": "text",
    "created_at": "2026-01-08T00:00:00Z"
  }
}
```

---

### Add Reaction

**Endpoint:** `POST /messages/{message_id}/reactions`

**Headers:**
```
Authorization: Bearer {access_token}
```

**Request Body:**
```json
{
  "emoji": "👍"
}
```

**Response:** `200 OK`
```json
{
  "reaction": {
    "message_id": "msg_123",
    "user_id": "current_user_id",
    "emoji": "👍",
    "created_at": "2026-01-08T00:00:00Z"
  }
}
```

---

### Remove Reaction

**Endpoint:** `DELETE /messages/{message_id}/reactions/{emoji}`

**Headers:**
```
Authorization: Bearer {access_token}
```

**Response:** `200 OK`
```json
{
  "message": "Reaction removed"
}
```

---

### Mark Messages as Read

**Endpoint:** `POST /chats/{chat_id}/read`

**Headers:**
```
Authorization: Bearer {access_token}
```

**Request Body:**
```json
{
  "message_id": "msg_123"
}
```

**Response:** `200 OK`
```json
{
  "unread_count": 0,
  "last_read_message_id": "msg_123"
}
```

---

### Get My Chats

**Endpoint:** `GET /chats`

**Headers:**
```
Authorization: Bearer {access_token}
```

**Query Parameters:**
- `type` (optional): Filter by type (`direct`, `group`)
- `limit` (optional): Results per page (default: 20)
- `offset` (optional): Pagination offset (default: 0)

**Response:** `200 OK`
```json
{
  "chats": [
    {
      "id": "chat_123",
      "type": "direct",
      "participants": [
        {
          "id": "user_123",
          "username": "jane_doe",
          "display_name": "Jane Doe",
          "profile_picture_url": "https://...",
          "online": true
        }
      ],
      "last_message": {
        "id": "msg_456",
        "content": "See you tomorrow!",
        "sender_id": "user_123",
        "created_at": "2026-01-08T00:00:00Z"
      },
      "unread_count": 2,
      "updated_at": "2026-01-08T00:00:00Z"
    }
  ],
  "total": 1
}
```

**Chat Types:**
- `direct` - One-on-one chat (requires connection)
- `group` - Group chat

---

## 🔌 WebSocket Communication

### Connection

**WebSocket URL:** `ws://localhost:8080/ws`

**Connection Headers:**
```
Authorization: Bearer {access_token}
```

**Connection Flow:**
1. Connect to WebSocket with access token
2. Server validates token and registers connection
3. Server sends presence update to user's connections
4. Client listens for incoming messages

**Example (Dart/Flutter):**
```dart
import 'package:web_socket_channel/web_socket_channel.dart';

final channel = WebSocketChannel.connect(
  Uri.parse('ws://localhost:8080/ws'),
  headers: {
    'Authorization': 'Bearer $accessToken',
  },
);

// Listen for messages
channel.stream.listen((message) {
  final data = jsonDecode(message);
  handleWebSocketMessage(data);
});

// Send message
channel.sink.add(jsonEncode({
  'type': 'message',
  'chat_id': 'chat_123',
  'content': 'Hello!',
}));
```

---

### Message Types

#### 1. Incoming Messages (`message`)

**Received when:** Someone sends a message in your chat

```json
{
  "type": "message",
  "data": {
    "id": "msg_123",
    "chat_id": "chat_456",
    "sender": {
      "id": "user_123",
      "username": "john_doe",
      "display_name": "John Doe"
    },
    "content": "Hello!",
    "created_at": "2026-01-08T00:00:00Z"
  },
  "timestamp": "2026-01-08T00:00:00Z"
}
```

**Flutter Handling:**
```dart
void handleMessage(Map<String, dynamic> data) {
  final message = Message.fromJson(data['data']);
  // Update UI with new message
  chatController.addMessage(message);
  
  // Show notification if chat not active
  if (!isChatActive(message.chatId)) {
    showNotification(message);
  }
  
  // Play sound
  playMessageSound();
}
```

---

#### 2. Typing Indicators (`typing`)

**Received when:** User starts/stops typing

```json
{
  "type": "typing",
  "data": {
    "chat_id": "chat_456",
    "user_id": "user_123",
    "username": "john_doe",
    "typing": true
  },
  "timestamp": "2026-01-08T00:00:00Z"
}
```

**Send typing indicator:**
```dart
void sendTypingIndicator(String chatId, bool isTyping) {
  channel.sink.add(jsonEncode({
    'type': 'typing',
    'chat_id': chatId,
    'typing': isTyping,
  }));
}
```

**Flutter Handling:**
```dart
void handleTyping(Map<String, dynamic> data) {
  final chatId = data['chat_id'];
  final userId = data['user_id'];
  final isTyping = data['typing'];
  
  if (isTyping) {
    // Show "John is typing..."
    chatController.setTyping(chatId, userId, true);
    
    // Auto-clear after 5 seconds
    Future.delayed(Duration(seconds: 5), () {
      chatController.setTyping(chatId, userId, false);
    });
  } else {
    chatController.setTyping(chatId, userId, false);
  }
}
```

---

#### 3. Presence Updates (`presence`)

**Received when:** User goes online/offline or status changes

```json
{
  "type": "presence",
  "data": {
    "user_id": "user_123",
    "status": "online",
    "last_seen": "2026-01-08T00:00:00Z"
  },
  "timestamp": "2026-01-08T00:00:00Z"
}
```

**Presence Status Values:**
- `online` - User is connected
- `offline` - User disconnected
- `away` - User inactive for 5+ minutes
- `busy` - User set status to busy

**Flutter Handling:**
```dart
void handlePresence(Map<String, dynamic> data) {
  final userId = data['user_id'];
  final status = data['status'];
  
  // Update user status in contacts list
  contactsController.updateUserStatus(userId, status);
  
  // Update chat list
  chatController.updateUserPresence(userId, status);
  
  // Show indicator if in active chat
  if (activeChatUserId == userId) {
    updateChatHeaderStatus(status);
  }
}
```

---

#### 4. Message Status (`message_status`)

**Received when:** Message is delivered/read

```json
{
  "type": "message_status",
  "data": {
    "message_id": "msg_123",
    "chat_id": "chat_456",
    "reader_id": "user_456",
    "status": "read",
    "read_at": "2026-01-08T00:01:00Z"
  },
  "timestamp": "2026-01-08T00:01:00Z"
}
```

**Status Values:**
- `sent` - Message sent to server
- `delivered` - Message delivered to recipient
- `read` - Message read by recipient

**Flutter Handling:**
```dart
void handleMessageStatus(Map<String, dynamic> data) {
  final messageId = data['message_id'];
  final status = data['status'];
  
  // Update message status indicator
  chatController.updateMessageStatus(messageId, status);
  
  // Update unread count if read
  if (status == 'read') {
    final chatId = data['chat_id'];
    chatController.decrementUnreadCount(chatId);
  }
}
```

---

#### 5. Reactions (`reaction`)

**Received when:** Someone reacts to a message

```json
{
  "type": "reaction",
  "data": {
    "message_id": "msg_123",
    "chat_id": "chat_456",
    "user_id": "user_456",
    "emoji": "👍",
    "removed": false
  },
  "timestamp": "2026-01-08T00:00:00Z"
}
```

**Flutter Handling:**
```dart
void handleReaction(Map<String, dynamic> data) {
  final messageId = data['message_id'];
  final userId = data['user_id'];
  final emoji = data['emoji'];
  final removed = data['removed'];
  
  if (removed) {
    chatController.removeReaction(messageId, userId, emoji);
  } else {
    chatController.addReaction(messageId, userId, emoji);
  }
}
```

---

### WebSocket Best Practices

#### 1. Connection Management

```dart
class WebSocketService {
  WebSocketChannel? _channel;
  Timer? _pingTimer;
  Timer? _reconnectTimer;
  int _reconnectAttempts = 0;
  
  void connect(String accessToken) {
    try {
      _channel = WebSocketChannel.connect(
        Uri.parse('ws://localhost:8080/ws'),
        headers: {'Authorization': 'Bearer $accessToken'},
      );
      
      _channel!.stream.listen(
        _onMessage,
        onError: _onError,
        onDone: _onDisconnect,
      );
      
      // Send ping every 30 seconds to keep connection alive
      _pingTimer = Timer.periodic(Duration(seconds: 30), (_) {
        _sendPing();
      });
      
      _reconnectAttempts = 0;
      
    } catch (e) {
      _handleConnectionError(e);
    }
  }
  
  void _onDisconnect() {
    print('WebSocket disconnected');
    _pingTimer?.cancel();
    _attemptReconnect();
  }
  
  void _attemptReconnect() {
    if (_reconnectAttempts >= 5) {
      print('Max reconnect attempts reached');
      return;
    }
    
    _reconnectAttempts++;
    final delay = Duration(seconds: min(30, pow(2, _reconnectAttempts).toInt()));
    
    _reconnectTimer = Timer(delay, () {
      print('Attempting to reconnect... (attempt $_reconnectAttempts)');
      connect(currentAccessToken);
    });
  }
  
  void disconnect() {
    _pingTimer?.cancel();
    _reconnectTimer?.cancel();
    _channel?.sink.close();
  }
}
```

#### 2. Message Handling

```dart
void _onMessage(dynamic message) {
  try {
    final data = jsonDecode(message);
    final type = data['type'];
    
    switch (type) {
      case 'message':
        handleMessage(data);
        break;
      case 'typing':
        handleTyping(data);
        break;
      case 'presence':
        handlePresence(data);
        break;
      case 'message_status':
        handleMessageStatus(data);
        break;
      case 'reaction':
        handleReaction(data);
        break;
      default:
        print('Unknown message type: $type');
    }
  } catch (e) {
    print('Error handling WebSocket message: $e');
  }
}
```

#### 3. Sending Messages

```dart
void sendMessage(String chatId, String content) {
  _channel?.sink.add(jsonEncode({
    'type': 'message',
    'chat_id': chatId,
    'content': content,
  }));
}

void sendTyping(String chatId, bool isTyping) {
  _channel?.sink.add(jsonEncode({
    'type': 'typing',
    'chat_id': chatId,
    'typing': isTyping,
  }));
}

void markAsRead(String chatId, String messageId) {
  _channel?.sink.add(jsonEncode({
    'type': 'read_receipt',
    'chat_id': chatId,
    'message_id': messageId,
  }));
}
```

---

## ⚠️ Error Handling

### Error Response Format

All errors return consistent JSON format:

```json
{
  "error": "ERROR_CODE",
  "message": "Human-readable error message",
  "details": {
    "field": "Additional error context"
  }
}
```

### Common HTTP Status Codes

- `200 OK` - Request successful
- `201 Created` - Resource created successfully
- `400 Bad Request` - Invalid request data
- `401 Unauthorized` - Missing or invalid token
- `403 Forbidden` - Action not permitted (e.g., email not verified)
- `404 Not Found` - Resource not found
- `409 Conflict` - Resource already exists (e.g., duplicate username)
- `429 Too Many Requests` - Rate limit exceeded
- `500 Internal Server Error` - Server error

### Common Error Codes

#### Authentication Errors
- `INVALID_CREDENTIALS` - Email/password incorrect
- `EMAIL_NOT_VERIFIED` - Email verification required
- `TOKEN_EXPIRED` - Access token expired, use refresh token
- `INVALID_TOKEN` - Token is invalid or malformed

#### Validation Errors
- `VALIDATION_ERROR` - Request validation failed
- `INVALID_EMAIL` - Email format invalid
- `WEAK_PASSWORD` - Password doesn't meet requirements
- `USERNAME_TAKEN` - Username already exists
- `EMAIL_TAKEN` - Email already registered

#### Permission Errors
- `FORBIDDEN` - Action not allowed
- `NOT_CONNECTED` - Cannot message user without connection
- `BLOCKED` - User is blocked
- `NOT_GROUP_MEMBER` - Not a member of the group

#### Rate Limiting
- `RATE_LIMIT_EXCEEDED` - Too many requests

**Example Error Response:**
```json
{
  "error": "VALIDATION_ERROR",
  "message": "Key: 'LoginRequest.DeviceID' Error:Field validation for 'DeviceID' failed on the 'required' tag\nKey: 'LoginRequest.DeviceType' Error:Field validation for 'DeviceType' failed on the 'required' tag"
}
```

### Flutter Error Handling

```dart
class ApiException implements Exception {
  final String errorCode;
  final String message;
  final Map<String, dynamic>? details;
  final int? statusCode;
  
  ApiException({
    required this.errorCode,
    required this.message,
    this.details,
    this.statusCode,
  });
  
  factory ApiException.fromResponse(http.Response response) {
    final data = jsonDecode(response.body);
    return ApiException(
      errorCode: data['error'] ?? 'UNKNOWN_ERROR',
      message: data['message'] ?? 'An error occurred',
      details: data['details'],
      statusCode: response.statusCode,
    );
  }
  
  bool get isUnauthorized => statusCode == 401;
  bool get isValidationError => errorCode == 'VALIDATION_ERROR';
  bool get isRateLimited => statusCode == 429;
}

// Usage
try {
  await apiService.login(email, password);
} on ApiException catch (e) {
  if (e.isUnauthorized) {
    // Clear tokens and navigate to login
    authService.logout();
  } else if (e.errorCode == 'EMAIL_NOT_VERIFIED') {
    // Show verification screen
    showEmailVerificationDialog();
  } else {
    // Show error message
    showErrorSnackbar(e.message);
  }
} catch (e) {
  showErrorSnackbar('Network error. Please try again.');
}
```

---

## 📦 Data Models

### User Model

```dart
class User {
  final String id;
  final String username;
  final String email;
  final String? displayName;
  final String? bio;
  final String? profilePictureUrl;
  final String? nativeLanguage;
  final List<String> learningLanguages;
  final Map<String, String>? fluencyLevels;
  final List<String> interests;
  final int profileCompletion;
  final bool emailVerified;
  final DateTime createdAt;
  
  User({
    required this.id,
    required this.username,
    required this.email,
    this.displayName,
    this.bio,
    this.profilePictureUrl,
    this.nativeLanguage,
    this.learningLanguages = const [],
    this.fluencyLevels,
    this.interests = const [],
    this.profileCompletion = 0,
    this.emailVerified = false,
    required this.createdAt,
  });
  
  factory User.fromJson(Map<String, dynamic> json) {
    return User(
      id: json['id'],
      username: json['username'],
      email: json['email'],
      displayName: json['display_name'],
      bio: json['bio'],
      profilePictureUrl: json['profile_picture_url'],
      nativeLanguage: json['native_language'],
      learningLanguages: List<String>.from(json['learning_languages'] ?? []),
      fluencyLevels: json['fluency_levels'] != null 
          ? Map<String, String>.from(json['fluency_levels']) 
          : null,
      interests: List<String>.from(json['interests'] ?? []),
      profileCompletion: json['profile_completion'] ?? 0,
      emailVerified: json['email_verified'] ?? false,
      createdAt: DateTime.parse(json['created_at']),
    );
  }
}
```

### Message Model

```dart
class Message {
  final String id;
  final String chatId;
  final String senderId;
  final String? senderUsername;
  final String? senderDisplayName;
  final String content;
  final MessageType type;
  final List<Reaction> reactions;
  final DateTime createdAt;
  
  Message({
    required this.id,
    required this.chatId,
    required this.senderId,
    this.senderUsername,
    this.senderDisplayName,
    required this.content,
    required this.type,
    this.reactions = const [],
    required this.createdAt,
  });
  
  factory Message.fromJson(Map<String, dynamic> json) {
    return Message(
      id: json['id'],
      chatId: json['chat_id'],
      senderId: json['sender_id'] ?? json['sender']?['id'],
      senderUsername: json['sender']?['username'],
      senderDisplayName: json['sender']?['display_name'],
      content: json['content'],
      type: MessageType.fromString(json['type']),
      reactions: (json['reactions'] as List?)
          ?.map((r) => Reaction.fromJson(r))
          .toList() ?? [],
      createdAt: DateTime.parse(json['created_at']),
    );
  }
}

enum MessageType {
  text,
  image,
  voice,
  file;
  
  static MessageType fromString(String type) {
    return MessageType.values.firstWhere(
      (e) => e.name == type,
      orElse: () => MessageType.text,
    );
  }
}

class Reaction {
  final String userId;
  final String emoji;
  final DateTime createdAt;
  
  Reaction({
    required this.userId,
    required this.emoji,
    required this.createdAt,
  });
  
  factory Reaction.fromJson(Map<String, dynamic> json) {
    return Reaction(
      userId: json['user_id'],
      emoji: json['emoji'],
      createdAt: DateTime.parse(json['created_at']),
    );
  }
}
```

### Chat Model

```dart
class Chat {
  final String id;
  final ChatType type;
  final List<User> participants;
  final Message? lastMessage;
  final int unreadCount;
  final DateTime updatedAt;
  
  // For group chats
  final String? groupId;
  final String? groupName;
  
  Chat({
    required this.id,
    required this.type,
    required this.participants,
    this.lastMessage,
    this.unreadCount = 0,
    required this.updatedAt,
    this.groupId,
    this.groupName,
  });
  
  factory Chat.fromJson(Map<String, dynamic> json) {
    return Chat(
      id: json['id'],
      type: ChatType.fromString(json['type']),
      participants: (json['participants'] as List)
          .map((p) => User.fromJson(p))
          .toList(),
      lastMessage: json['last_message'] != null 
          ? Message.fromJson(json['last_message']) 
          : null,
      unreadCount: json['unread_count'] ?? 0,
      updatedAt: DateTime.parse(json['updated_at']),
      groupId: json['group_id'],
      groupName: json['group_name'],
    );
  }
}

enum ChatType {
  direct,
  group;
  
  static ChatType fromString(String type) {
    return ChatType.values.firstWhere(
      (e) => e.name == type,
      orElse: () => ChatType.direct,
    );
  }
}
```

### Group Model

```dart
class Group {
  final String id;
  final String name;
  final String? description;
  final String languageFocus;
  final bool isPublic;
  final int maxMembers;
  final int memberCount;
  final String creatorId;
  final DateTime createdAt;
  
  Group({
    required this.id,
    required this.name,
    this.description,
    required this.languageFocus,
    required this.isPublic,
    required this.maxMembers,
    required this.memberCount,
    required this.creatorId,
    required this.createdAt,
  });
  
  factory Group.fromJson(Map<String, dynamic> json) {
    return Group(
      id: json['id'],
      name: json['name'],
      description: json['description'],
      languageFocus: json['language_focus'],
      isPublic: json['is_public'],
      maxMembers: json['max_members'],
      memberCount: json['member_count'],
      creatorId: json['creator_id'],
      createdAt: DateTime.parse(json['created_at']),
    );
  }
}
```

---

## 🔄 Rate Limiting

**Default Limits:**
- Authentication endpoints: 5 requests per minute
- API endpoints: 60 requests per minute per user
- WebSocket messages: No hard limit, but excessive spam may trigger disconnection

**Rate Limit Headers:**
```
X-RateLimit-Limit: 60
X-RateLimit-Remaining: 59
X-RateLimit-Reset: 1704672000
```

**Rate Limit Response:**
```json
{
  "error": "RATE_LIMIT_EXCEEDED",
  "message": "Too many requests. Please try again later.",
  "retry_after": 60
}
```

---

## 🔐 Security Best Practices

1. **Store tokens securely**
   ```dart
   import 'package:flutter_secure_storage/flutter_secure_storage.dart';
   
   final storage = FlutterSecureStorage();
   await storage.write(key: 'access_token', value: token);
   ```

2. **Refresh tokens before expiry**
   ```dart
   // Refresh 1 minute before expiry
   final expiresAt = DateTime.parse(tokenData['expires_at']);
   final shouldRefresh = DateTime.now().isAfter(
     expiresAt.subtract(Duration(minutes: 1))
   );
   ```

3. **Handle token expiration globally**
   ```dart
   // Use interceptor to auto-refresh tokens
   dio.interceptors.add(InterceptorsWrapper(
     onError: (error, handler) async {
       if (error.response?.statusCode == 401) {
         // Attempt token refresh
         final refreshed = await authService.refreshToken();
         if (refreshed) {
           // Retry original request
           return handler.resolve(await retry(error.requestOptions));
         }
       }
       return handler.next(error);
     },
   ));
   ```

4. **Clear sensitive data on logout**
   ```dart
   await storage.deleteAll();
   webSocketService.disconnect();
   ```

---

## 📝 Notes

- All timestamps are in UTC ISO 8601 format
- Object IDs are MongoDB ObjectIDs (24-character hex strings)
- Language codes follow ISO 639-1 standard (e.g., "en", "es", "fr")
- All API requests require `Content-Type: application/json` header
- WebSocket automatically reconnects on connection loss
- Unread counts are updated in real-time via WebSocket

---

**Last Updated:** January 8, 2026
**API Version:** v1
**Backend Test Coverage:** 376 tests passing
