import 'package:hive/hive.dart';

part 'cached_connection.g.dart';

/// Cached connection entity for local storage
/// Represents friend connections and blocked users
@HiveType(typeId: 3)
class CachedConnection extends HiveObject {
  @HiveField(0)
  String id;

  @HiveField(1)
  String user1Id;

  @HiveField(2)
  String user2Id;

  /// Status: pending, accepted, rejected, blocked
  @HiveField(3)
  String status;

  /// Optional connection request message
  @HiveField(4)
  String? message;

  @HiveField(5)
  DateTime createdAt;

  @HiveField(6)
  DateTime? acceptedAt;

  @HiveField(7)
  DateTime? rejectedAt;

  /// The other user's ID (not the current user)
  @HiveField(8)
  String otherUserId;

  /// JSON serialized other user data for quick display
  @HiveField(9)
  String? otherUserJson;

  /// Timestamp when this was cached
  @HiveField(10)
  DateTime cachedAt;

  CachedConnection({
    required this.id,
    required this.user1Id,
    required this.user2Id,
    required this.status,
    this.message,
    required this.createdAt,
    this.acceptedAt,
    this.rejectedAt,
    required this.otherUserId,
    this.otherUserJson,
    DateTime? cachedAt,
  }) : cachedAt = cachedAt ?? DateTime.now();

  /// Check if this is an accepted friend connection
  bool get isFriend => status == 'accepted';

  /// Check if this user is blocked
  bool get isBlocked => status == 'blocked';

  /// Check if cache is stale
  bool isStale(Duration maxAge) {
    return DateTime.now().difference(cachedAt) > maxAge;
  }

  @override
  String toString() =>
      'CachedConnection(id: $id, status: $status, otherUserId: $otherUserId)';
}
