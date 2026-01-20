import 'package:equatable/equatable.dart';

/// Message type enum matching backend
enum MessageType {
  text,
  image,
  audio,
  video,
  voice,
  file,
  location,
  sticker,
  poll,
  event;

  static MessageType fromString(String type) {
    switch (type) {
      case 'text':
        return MessageType.text;
      case 'image':
        return MessageType.image;
      case 'audio':
        return MessageType.audio;
      case 'video':
        return MessageType.video;
      case 'voice':
        return MessageType.voice;
      case 'file':
        return MessageType.file;
      case 'location':
        return MessageType.location;
      case 'sticker':
        return MessageType.sticker;
      case 'poll':
        return MessageType.poll;
      case 'event':
        return MessageType.event;
      default:
        return MessageType.text;
    }
  }

  String toJson() => name;
}

/// Message status enum matching backend
enum MessageStatus {
  sending,
  sent,
  delivered,
  read,
  failed;

  static MessageStatus fromString(String status) {
    switch (status) {
      case 'sending':
        return MessageStatus.sending;
      case 'sent':
        return MessageStatus.sent;
      case 'delivered':
        return MessageStatus.delivered;
      case 'read':
      case 'seen':
        return MessageStatus.read;
      case 'failed':
        return MessageStatus.failed;
      default:
        return MessageStatus.sent;
    }
  }

  String toJson() => name;
}

/// Message entity matching backend MessageOutput
class Message extends Equatable {
  final String id;
  final String chatId;
  final String senderId;
  final String? senderName; // For group chats
  final String? senderAvatar; // For group chats
  final MessageType type;
  final String content;
  final MessageStatus status;
  final List<Reaction> reactions;
  final MessagePreview? replyTo;
  final DateTime? editedAt;
  final int editCount;
  final bool isForwarded;
  final bool isPinned;
  final DateTime? pinnedAt;
  final DateTime createdAt;
  final MessageMetadata? metadata;

  const Message({
    required this.id,
    required this.chatId,
    required this.senderId,
    this.senderName,
    this.senderAvatar,
    required this.type,
    required this.content,
    this.status = MessageStatus.sent,
    this.reactions = const [],
    this.replyTo,
    this.editedAt,
    this.editCount = 0,
    this.isForwarded = false,
    this.isPinned = false,
    this.pinnedAt,
    required this.createdAt,
    this.metadata,
  });

  Message copyWith({
    String? id,
    String? chatId,
    String? senderId,
    String? senderName,
    String? senderAvatar,
    MessageType? type,
    String? content,
    MessageStatus? status,
    List<Reaction>? reactions,
    MessagePreview? replyTo,
    DateTime? editedAt,
    int? editCount,
    bool? isForwarded,
    bool? isPinned,
    DateTime? pinnedAt,
    DateTime? createdAt,
    MessageMetadata? metadata,
  }) {
    return Message(
      id: id ?? this.id,
      chatId: chatId ?? this.chatId,
      senderId: senderId ?? this.senderId,
      senderName: senderName ?? this.senderName,
      senderAvatar: senderAvatar ?? this.senderAvatar,
      type: type ?? this.type,
      content: content ?? this.content,
      status: status ?? this.status,
      reactions: reactions ?? this.reactions,
      replyTo: replyTo ?? this.replyTo,
      editedAt: editedAt ?? this.editedAt,
      editCount: editCount ?? this.editCount,
      isForwarded: isForwarded ?? this.isForwarded,
      isPinned: isPinned ?? this.isPinned,
      pinnedAt: pinnedAt ?? this.pinnedAt,
      createdAt: createdAt ?? this.createdAt,
      metadata: metadata ?? this.metadata,
    );
  }

  bool get isEdited => editedAt != null;

  /// Check if message can be edited (within 15 min window and < 5 edits)
  bool get canEdit {
    final editWindow = const Duration(minutes: 15);
    final timeSinceCreated = DateTime.now().difference(createdAt);
    return timeSinceCreated < editWindow && editCount < 5;
  }

  /// Check if message can be deleted for everyone (within 24 hour window)
  bool get canDeleteForEveryone {
    final deleteWindow = const Duration(hours: 24);
    final timeSinceCreated = DateTime.now().difference(createdAt);
    return timeSinceCreated < deleteWindow;
  }

  @override
  List<Object?> get props => [
        id,
        chatId,
        senderId,
        senderName,
        senderAvatar,
        type,
        content,
        status,
        reactions,
        replyTo,
        editedAt,
        editCount,
        isForwarded,
        isPinned,
        pinnedAt,
        createdAt,
        metadata,
      ];
}

/// Reaction on a message
class Reaction extends Equatable {
  final String userId;
  final String emoji;
  final DateTime? createdAt;

  const Reaction({
    required this.userId,
    required this.emoji,
    this.createdAt,
  });

  @override
  List<Object?> get props => [userId, emoji, createdAt];
}

/// Message preview for replies
class MessagePreview extends Equatable {
  final String id;
  final String senderId;
  final MessageType type;
  final String content;

  const MessagePreview({
    required this.id,
    required this.senderId,
    required this.type,
    required this.content,
  });

  @override
  List<Object?> get props => [id, senderId, type, content];
}

/// Message metadata for media and special message types
class MessageMetadata extends Equatable {
  final String? url;
  final String? thumbnailUrl;
  final String? fileName;
  final int? fileSize;
  final int? duration;
  final int? width;
  final int? height;
  final String? pollId;
  final String? eventId;

  const MessageMetadata({
    this.url,
    this.thumbnailUrl,
    this.fileName,
    this.fileSize,
    this.duration,
    this.width,
    this.height,
    this.pollId,
    this.eventId,
  });

  @override
  List<Object?> get props => [
        url,
        thumbnailUrl,
        fileName,
        fileSize,
        duration,
        width,
        height,
        pollId,
        eventId,
      ];
}
