import 'dart:convert';
import 'package:hive/hive.dart';
import '../../../domain/entities/message.dart';
import '../database/app_database.dart';
import '../entities/cached_message.dart';

/// Data Access Object for cached messages
class MessageDao {
  Box<CachedMessage> get _box => AppDatabase.messages;

  /// Get messages for a specific chat, sorted by creation date (newest first)
  Future<List<CachedMessage>> getMessagesForChat(
    String chatId, {
    int limit = 50,
    String? beforeId,
  }) async {
    // Get all messages for this chat
    final allMessages = _box.values.where((m) => m.chatId == chatId).toList()
      ..sort((a, b) => b.createdAt.compareTo(a.createdAt));

    // If beforeId is provided, filter messages older than that
    if (beforeId != null) {
      final beforeIndex = allMessages.indexWhere((m) => m.id == beforeId);
      if (beforeIndex != -1 && beforeIndex < allMessages.length - 1) {
        return allMessages.skip(beforeIndex + 1).take(limit).toList();
      }
    }

    return allMessages.take(limit).toList();
  }

  /// Get a single message by ID
  Future<CachedMessage?> getMessage(String messageId) async {
    try {
      return _box.values.firstWhere((m) => m.id == messageId);
    } catch (_) {
      return null;
    }
  }

  /// Get the most recent message for a chat (for updating chat preview after deletion)
  Future<CachedMessage?> getLastMessageForChat(String chatId) async {
    final messages = _box.values
        .where((m) => m.chatId == chatId && !m.isPendingSend)
        .toList();

    if (messages.isEmpty) return null;

    // Sort by createdAt descending (newest first)
    messages.sort((a, b) => b.createdAt.compareTo(a.createdAt));

    return messages.first;
  }

  /// Save multiple messages (bulk upsert)
  Future<void> saveMessages(List<CachedMessage> messages) async {
    final entries = <String, CachedMessage>{};
    for (final msg in messages) {
      entries[msg.hiveKey] = msg;
    }
    await _box.putAll(entries);
  }

  /// Save a single message
  Future<void> saveMessage(CachedMessage message) async {
    await _box.put(message.hiveKey, message);
  }

  /// Update a message (edit content, status change, reactions)
  Future<void> updateMessage(CachedMessage message) async {
    message.cachedAt = DateTime.now();
    await _box.put(message.hiveKey, message);
  }

  /// Delete a message by ID
  Future<void> deleteMessage(String chatId, String messageId) async {
    final key = '${chatId}_$messageId';
    await _box.delete(key);
  }

  /// Delete all messages for a chat
  Future<void> deleteMessagesForChat(String chatId) async {
    final keysToDelete = _box.keys
        .where((key) => key.toString().startsWith('${chatId}_'))
        .toList();
    await _box.deleteAll(keysToDelete);
  }

  /// Get pending messages (waiting to be sent)
  Future<List<CachedMessage>> getPendingMessages() async {
    return _box.values.where((m) => m.isPendingSend).toList();
  }

  /// Get pending messages for a specific chat
  Future<List<CachedMessage>> getPendingMessagesForChat(String chatId) async {
    return _box.values
        .where((m) => m.chatId == chatId && m.isPendingSend)
        .toList();
  }

  /// Mark a pending message as sent (update with server ID)
  Future<void> markMessageSent(
    String localId,
    String serverId,
    String chatId,
  ) async {
    // Find the pending message by localId
    final pending = _box.values.firstWhere(
      (m) => m.localId == localId && m.chatId == chatId,
      orElse: () => throw Exception('Pending message not found'),
    );

    // Delete old entry with localId key
    await _box.delete(pending.hiveKey);

    // Update and save with new server ID
    pending
      ..id = serverId
      ..localId = null
      ..isPendingSend = false
      ..status = 'sent'
      ..cachedAt = DateTime.now();

    await _box.put(pending.hiveKey, pending);
  }

  /// Clear old messages (older than maxAge)
  Future<int> clearOldMessages(Duration maxAge) async {
    final cutoff = DateTime.now().subtract(maxAge);
    final keysToDelete = <dynamic>[];

    for (final entry in _box.toMap().entries) {
      if (entry.value.createdAt.isBefore(cutoff) &&
          !entry.value.isPendingSend) {
        keysToDelete.add(entry.key);
      }
    }

    await _box.deleteAll(keysToDelete);
    return keysToDelete.length;
  }

  /// Get message count for a chat
  int getMessageCount(String chatId) {
    return _box.values.where((m) => m.chatId == chatId).length;
  }

  /// Check if we have cached messages for a chat
  bool hasCachedMessages(String chatId) {
    return _box.values.any((m) => m.chatId == chatId);
  }

  /// Update reactions for a message
  Future<void> updateReactions(
    String chatId,
    String messageId,
    String reactionsJson,
  ) async {
    final key = '${chatId}_$messageId';
    final message = _box.get(key);
    if (message != null) {
      message.reactionsJson = reactionsJson;
      message.cachedAt = DateTime.now();
      await message.save();
    }
  }

  /// Add a reaction to a cached message
  Future<void> addReactionToMessage(
    String chatId,
    String messageId,
    String userId,
    String emoji,
  ) async {
    final key = '${chatId}_$messageId';
    final message = _box.get(key);
    if (message != null) {
      // Parse existing reactions
      List<Map<String, dynamic>> reactions = [];
      if (message.reactionsJson != null && message.reactionsJson!.isNotEmpty) {
        try {
          reactions = List<Map<String, dynamic>>.from(
            jsonDecode(message.reactionsJson!) as List,
          );
        } catch (_) {}
      }

      // Remove any existing reaction from this user
      reactions.removeWhere((r) => r['user_id'] == userId);

      // Add new reaction
      reactions.add({
        'user_id': userId,
        'emoji': emoji,
        'created_at': DateTime.now().toIso8601String(),
      });

      message.reactionsJson = jsonEncode(reactions);
      message.cachedAt = DateTime.now();
      await message.save();
      print('💾 Cached reaction: $emoji by $userId on message $messageId');
    } else {
      print('⚠️ Cannot cache reaction - message $messageId not found in cache');
    }
  }

  /// Remove a reaction from a cached message
  Future<void> removeReactionFromMessage(
    String chatId,
    String messageId,
    String userId,
  ) async {
    final key = '${chatId}_$messageId';
    final message = _box.get(key);
    if (message != null && message.reactionsJson != null) {
      try {
        final reactions = List<Map<String, dynamic>>.from(
          jsonDecode(message.reactionsJson!) as List,
        );
        reactions.removeWhere((r) => r['user_id'] == userId);
        message.reactionsJson =
            reactions.isEmpty ? null : jsonEncode(reactions);
        message.cachedAt = DateTime.now();
        await message.save();
        print('💾 Removed cached reaction by $userId from message $messageId');
      } catch (e) {
        print('⚠️ Error removing cached reaction: $e');
      }
    }
  }

  /// Clear all cached messages
  Future<void> clearAll() async {
    await _box.clear();
  }
}

// Extension methods to convert between CachedMessage and Message entity
extension CachedMessageMapper on CachedMessage {
  /// Convert CachedMessage to domain Message entity
  Message toEntity() {
    return Message(
      id: id,
      chatId: chatId,
      senderId: senderId,
      type: MessageType.fromString(type),
      content: content,
      status: MessageStatus.fromString(status),
      createdAt: createdAt,
      editedAt: editedAt,
      editCount: editCount,
      isForwarded: isForwarded,
      reactions: _parseReactions(),
      replyTo: _parseReplyTo(),
      metadata: _parseMetadata(),
    );
  }

  List<Reaction> _parseReactions() {
    if (reactionsJson == null || reactionsJson!.isEmpty) return [];
    try {
      final list = jsonDecode(reactionsJson!) as List;
      return list
          .map((r) => Reaction(
                userId: r['user_id'] ?? '',
                emoji: r['emoji'] ?? '',
                createdAt: r['created_at'] != null
                    ? DateTime.parse(r['created_at'])
                    : null,
              ))
          .toList();
    } catch (_) {
      return [];
    }
  }

  MessagePreview? _parseReplyTo() {
    if (replyToJson == null || replyToJson!.isEmpty) return null;
    try {
      final map = jsonDecode(replyToJson!) as Map<String, dynamic>;
      return MessagePreview(
        id: map['id'] ?? '',
        senderId: map['sender_id'] ?? '',
        type: MessageType.fromString(map['type'] ?? 'text'),
        content: map['content'] ?? '',
      );
    } catch (_) {
      return null;
    }
  }

  MessageMetadata? _parseMetadata() {
    if (metadataJson == null || metadataJson!.isEmpty) return null;
    try {
      final map = jsonDecode(metadataJson!) as Map<String, dynamic>;
      return MessageMetadata(
        url: map['url'],
        thumbnailUrl: map['thumbnail_url'],
        fileName: map['file_name'],
        fileSize: map['file_size'],
        duration: map['duration'],
        width: map['width'],
        height: map['height'],
      );
    } catch (_) {
      return null;
    }
  }
}

extension MessageToCached on Message {
  /// Convert domain Message entity to CachedMessage
  CachedMessage toCached({bool isPendingSend = false, String? localId}) {
    return CachedMessage(
      id: id,
      chatId: chatId,
      senderId: senderId,
      type: type.toJson(),
      content: content,
      status: status.toJson(),
      createdAt: createdAt,
      editedAt: editedAt,
      editCount: editCount,
      isForwarded: isForwarded,
      reactionsJson: _serializeReactions(),
      replyToJson: _serializeReplyTo(),
      metadataJson: _serializeMetadata(),
      isPendingSend: isPendingSend,
      localId: localId,
    );
  }

  String? _serializeReactions() {
    if (reactions.isEmpty) return null;
    return jsonEncode(reactions
        .map((r) => {
              'user_id': r.userId,
              'emoji': r.emoji,
              if (r.createdAt != null)
                'created_at': r.createdAt!.toIso8601String(),
            })
        .toList());
  }

  String? _serializeReplyTo() {
    if (replyTo == null) return null;
    return jsonEncode({
      'id': replyTo!.id,
      'sender_id': replyTo!.senderId,
      'type': replyTo!.type.toJson(),
      'content': replyTo!.content,
    });
  }

  String? _serializeMetadata() {
    if (metadata == null) return null;
    return jsonEncode({
      if (metadata!.url != null) 'url': metadata!.url,
      if (metadata!.thumbnailUrl != null)
        'thumbnail_url': metadata!.thumbnailUrl,
      if (metadata!.fileName != null) 'file_name': metadata!.fileName,
      if (metadata!.fileSize != null) 'file_size': metadata!.fileSize,
      if (metadata!.duration != null) 'duration': metadata!.duration,
      if (metadata!.width != null) 'width': metadata!.width,
      if (metadata!.height != null) 'height': metadata!.height,
    });
  }
}
