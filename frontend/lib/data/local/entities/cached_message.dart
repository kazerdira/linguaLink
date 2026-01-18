import 'package:hive/hive.dart';

part 'cached_message.g.dart';

/// Cached message entity for local storage
/// Mirrors the Message domain entity with additional cache metadata
@HiveType(typeId: 0)
class CachedMessage extends HiveObject {
  @HiveField(0)
  String id;

  @HiveField(1)
  String chatId;

  @HiveField(2)
  String senderId;

  /// MessageType as string: text, image, audio, video, file, system
  @HiveField(3)
  String type;

  @HiveField(4)
  String content;

  /// MessageStatus as string: pending, sent, delivered, read, failed
  @HiveField(5)
  String status;

  @HiveField(6)
  DateTime createdAt;

  @HiveField(7)
  DateTime? editedAt;

  @HiveField(8)
  int editCount;

  @HiveField(9)
  bool isForwarded;

  /// Serialized JSON string for reply_to preview
  @HiveField(10)
  String? replyToJson;

  /// Serialized JSON string for reactions list
  @HiveField(11)
  String? reactionsJson;

  /// Serialized JSON string for media metadata
  @HiveField(12)
  String? metadataJson;

  /// Timestamp when this was cached (for cache invalidation)
  @HiveField(13)
  DateTime cachedAt;

  /// Flag for messages in offline send queue
  @HiveField(14)
  bool isPendingSend;

  /// Temporary local ID for pending messages (before server assigns real ID)
  @HiveField(15)
  String? localId;

  CachedMessage({
    required this.id,
    required this.chatId,
    required this.senderId,
    required this.type,
    required this.content,
    required this.status,
    required this.createdAt,
    this.editedAt,
    this.editCount = 0,
    this.isForwarded = false,
    this.replyToJson,
    this.reactionsJson,
    this.metadataJson,
    DateTime? cachedAt,
    this.isPendingSend = false,
    this.localId,
  }) : cachedAt = cachedAt ?? DateTime.now();

  /// Unique key for Hive storage (chatId_messageId for efficient querying)
  String get hiveKey => '${chatId}_$id';

  /// Check if cache is stale (older than maxAge)
  bool isStale(Duration maxAge) {
    return DateTime.now().difference(cachedAt) > maxAge;
  }

  @override
  String toString() =>
      'CachedMessage(id: $id, chatId: $chatId, type: $type, status: $status)';
}
