import '../../domain/entities/event.dart';

/// Data model for GroupEvent with JSON serialization
class GroupEventModel extends GroupEvent {
  const GroupEventModel({
    required super.id,
    required super.groupId,
    required super.createdBy,
    required super.creatorName,
    required super.title,
    super.description,
    required super.startsAt,
    super.endsAt,
    super.location,
    super.maxAttendees,
    super.goingCount = 0,
    super.maybeCount = 0,
    super.notGoingCount = 0,
    super.userRsvpStatus,
    required super.createdAt,
  });

  factory GroupEventModel.fromJson(Map<String, dynamic> json) {
    return GroupEventModel(
      id: json['id'] as String? ?? json['_id'] as String,
      groupId: json['group_id'] as String,
      createdBy: json['created_by'] as String,
      creatorName: json['creator_name'] as String? ?? 'Unknown',
      title: json['title'] as String,
      description: json['description'] as String?,
      startsAt: DateTime.parse(json['starts_at'] as String),
      endsAt: json['ends_at'] != null
          ? DateTime.parse(json['ends_at'] as String)
          : null,
      location: json['location'] as String?,
      maxAttendees: json['max_attendees'] as int?,
      goingCount: json['going_count'] as int? ?? 0,
      maybeCount: json['maybe_count'] as int? ?? 0,
      notGoingCount: json['not_going_count'] as int? ?? 0,
      userRsvpStatus: json['user_rsvp_status'] as String?,
      createdAt: DateTime.parse(json['created_at'] as String),
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'id': id,
      'group_id': groupId,
      'created_by': createdBy,
      'creator_name': creatorName,
      'title': title,
      'description': description,
      'starts_at': startsAt.toIso8601String(),
      'ends_at': endsAt?.toIso8601String(),
      'location': location,
      'max_attendees': maxAttendees,
      'going_count': goingCount,
      'maybe_count': maybeCount,
      'not_going_count': notGoingCount,
      'user_rsvp_status': userRsvpStatus,
      'created_at': createdAt.toIso8601String(),
    };
  }

  /// Create a copy with updated fields
  GroupEventModel copyWith({
    String? id,
    String? groupId,
    String? createdBy,
    String? creatorName,
    String? title,
    String? description,
    DateTime? startsAt,
    DateTime? endsAt,
    String? location,
    int? maxAttendees,
    int? goingCount,
    int? maybeCount,
    int? notGoingCount,
    String? userRsvpStatus,
    DateTime? createdAt,
  }) {
    return GroupEventModel(
      id: id ?? this.id,
      groupId: groupId ?? this.groupId,
      createdBy: createdBy ?? this.createdBy,
      creatorName: creatorName ?? this.creatorName,
      title: title ?? this.title,
      description: description ?? this.description,
      startsAt: startsAt ?? this.startsAt,
      endsAt: endsAt ?? this.endsAt,
      location: location ?? this.location,
      maxAttendees: maxAttendees ?? this.maxAttendees,
      goingCount: goingCount ?? this.goingCount,
      maybeCount: maybeCount ?? this.maybeCount,
      notGoingCount: notGoingCount ?? this.notGoingCount,
      userRsvpStatus: userRsvpStatus ?? this.userRsvpStatus,
      createdAt: createdAt ?? this.createdAt,
    );
  }
}
