import '../../domain/entities/connection_request.dart';

class ConnectionRequestModel extends ConnectionRequest {
  const ConnectionRequestModel({
    required super.id,
    required super.senderId,
    required super.receiverId,
    super.message,
    super.languageFocus,
    required super.status,
    required super.createdAt,
    super.expiresAt,
    super.senderName,
    super.senderAvatar,
  });

  factory ConnectionRequestModel.fromJson(Map<String, dynamic> json) {
    // Handle nested user info if present
    final user = json['user'] as Map<String, dynamic>?;

    return ConnectionRequestModel(
      id: json['id'] ?? '',
      senderId: json['sender_id'] ?? '',
      receiverId: json['receiver_id'] ?? '',
      message: json['message'],
      languageFocus: json['language_focus'],
      status: json['status'] ?? 'pending',
      createdAt: json['created_at'] != null
          ? DateTime.parse(json['created_at'])
          : DateTime.now(),
      expiresAt: json['expires_at'] != null
          ? DateTime.parse(json['expires_at'])
          : null,
      senderName: user?['display_name'] ?? json['sender_name'],
      senderAvatar: user?['profile_picture_url'] ?? json['sender_avatar'],
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'id': id,
      'sender_id': senderId,
      'receiver_id': receiverId,
      'message': message,
      'language_focus': languageFocus,
      'status': status,
      'created_at': createdAt.toIso8601String(),
      'expires_at': expiresAt?.toIso8601String(),
      'sender_name': senderName,
      'sender_avatar': senderAvatar,
    };
  }
}
