import '../../domain/entities/chat.dart';
import '../../domain/entities/message.dart';

/// ChatModel matching backend ChatOutput
class ChatModel extends Chat {
  const ChatModel({
    required super.id,
    required super.type,
    super.name,
    super.avatarUrl,
    super.lastMessage,
    super.lastMessageAt,
    super.lastMessageIsEdited,
    super.unreadCount,
    super.isMuted,
    super.isPinned,
    super.otherUserId,
    super.otherUserOnline,
    super.createdAt,
    super.isBlocked,
    super.blockedByMe,
  });

  factory ChatModel.fromJson(Map<String, dynamic> json) {
    DateTime? lastMessageAt;
    if (json['last_message_at'] != null) {
      try {
        lastMessageAt = DateTime.parse(json['last_message_at']);
      } catch (_) {}
    }

    final name = json['name'];
    final id = json['id'] ?? '';

    // Debug: Track when name is null
    if (name == null) {
      print(
          '⚠️ ChatModel.fromJson: name is null for chat $id, json keys: ${json.keys.toList()}');
    }

    return ChatModel(
      id: id,
      type: ChatType.fromString(json['type'] ?? 'one_on_one'),
      name: name,
      avatarUrl: json['avatar_url'],
      lastMessage: json['last_message'],
      lastMessageAt: lastMessageAt,
      lastMessageIsEdited: json['last_message_is_edited'] ?? false,
      unreadCount: json['unread_count'] ?? 0,
      isMuted: json['is_muted'] ?? false,
      isPinned: json['is_pinned'] ?? false,
      otherUserId: json['other_user_id'],
      otherUserOnline: json['other_user_online'] ?? false,
      createdAt: json['created_at'] != null
          ? DateTime.parse(json['created_at'])
          : null,
      isBlocked: json['is_blocked'] ?? false,
      blockedByMe: json['blocked_by_me'] ?? false,
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'id': id,
      'type': type.toJson(),
      'name': name,
      'avatar_url': avatarUrl,
      'last_message': lastMessage,
      'last_message_at': lastMessageAt?.toIso8601String(),
      'last_message_is_edited': lastMessageIsEdited,
      'unread_count': unreadCount,
      'is_muted': isMuted,
      'is_pinned': isPinned,
      'other_user_id': otherUserId,
      'other_user_online': otherUserOnline,
      'created_at': createdAt?.toIso8601String(),
      'is_blocked': isBlocked,
      'blocked_by_me': blockedByMe,
    };
  }
}

/// MessageModel matching backend MessageOutput
class MessageModel extends Message {
  const MessageModel({
    required super.id,
    required super.chatId,
    required super.senderId,
    required super.type,
    required super.content,
    super.status,
    super.reactions,
    super.replyTo,
    super.editedAt,
    super.editCount,
    super.isForwarded,
    required super.createdAt,
    super.metadata,
  });

  factory MessageModel.fromJson(Map<String, dynamic> json) {
    // Parse reply_to if present
    MessagePreview? replyTo;
    if (json['reply_to'] != null) {
      replyTo = MessagePreviewModel.fromJson(json['reply_to']);
    }

    // Parse metadata if present
    MessageMetadata? metadata;
    if (json['metadata'] != null) {
      metadata = MessageMetadataModel.fromJson(json['metadata']);
    }

    return MessageModel(
      id: json['id'] ?? '',
      chatId: json['chat_id'] ?? '',
      senderId: json['sender_id'] ?? '',
      type: MessageType.fromString(json['type'] ?? 'text'),
      content: json['content'] ?? '',
      status: MessageStatus.fromString(json['status'] ?? 'sent'),
      reactions: (json['reactions'] as List?)
              ?.map((r) => ReactionModel.fromJson(r))
              .toList() ??
          [],
      replyTo: replyTo,
      editedAt:
          json['edited_at'] != null ? DateTime.parse(json['edited_at']) : null,
      editCount: json['edit_count'] ?? 0,
      isForwarded: json['is_forwarded'] ?? false,
      createdAt: json['created_at'] != null
          ? DateTime.parse(json['created_at'])
          : DateTime.now(),
      metadata: metadata,
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'id': id,
      'chat_id': chatId,
      'sender_id': senderId,
      'type': type.toJson(),
      'content': content,
      'status': status.toJson(),
      'reactions': reactions.map((r) => (r as ReactionModel).toJson()).toList(),
      'reply_to':
          replyTo != null ? (replyTo as MessagePreviewModel).toJson() : null,
      'edited_at': editedAt?.toIso8601String(),
      'is_forwarded': isForwarded,
      'created_at': createdAt.toIso8601String(),
      'metadata':
          metadata != null ? (metadata as MessageMetadataModel).toJson() : null,
    };
  }
}

/// ReactionModel matching backend
class ReactionModel extends Reaction {
  const ReactionModel({
    required super.userId,
    required super.emoji,
    super.createdAt,
  });

  factory ReactionModel.fromJson(Map<String, dynamic> json) {
    return ReactionModel(
      userId: json['user_id'] ?? '',
      emoji: json['emoji'] ?? '',
      createdAt: json['created_at'] != null
          ? DateTime.parse(json['created_at'])
          : null,
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'user_id': userId,
      'emoji': emoji,
      if (createdAt != null) 'created_at': createdAt!.toIso8601String(),
    };
  }
}

/// MessagePreviewModel for replies
class MessagePreviewModel extends MessagePreview {
  const MessagePreviewModel({
    required super.id,
    required super.senderId,
    required super.type,
    required super.content,
  });

  factory MessagePreviewModel.fromJson(Map<String, dynamic> json) {
    return MessagePreviewModel(
      id: json['id'] ?? '',
      senderId: json['sender_id'] ?? '',
      type: MessageType.fromString(json['type'] ?? 'text'),
      content: json['content'] ?? '',
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'id': id,
      'sender_id': senderId,
      'type': type.toJson(),
      'content': content,
    };
  }
}

/// MessageMetadataModel for media
class MessageMetadataModel extends MessageMetadata {
  const MessageMetadataModel({
    super.url,
    super.thumbnailUrl,
    super.fileName,
    super.fileSize,
    super.duration,
    super.width,
    super.height,
  });

  factory MessageMetadataModel.fromJson(Map<String, dynamic> json) {
    return MessageMetadataModel(
      url: json['url'],
      thumbnailUrl: json['thumbnail_url'],
      fileName: json['file_name'],
      fileSize: json['file_size'],
      duration: json['duration'],
      width: json['width'],
      height: json['height'],
    );
  }

  Map<String, dynamic> toJson() {
    return {
      if (url != null) 'url': url,
      if (thumbnailUrl != null) 'thumbnail_url': thumbnailUrl,
      if (fileName != null) 'file_name': fileName,
      if (fileSize != null) 'file_size': fileSize,
      if (duration != null) 'duration': duration,
      if (width != null) 'width': width,
      if (height != null) 'height': height,
    };
  }
}
