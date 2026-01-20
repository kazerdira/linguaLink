import '../../domain/entities/group.dart';
import 'user_model.dart';

class GroupModel extends Group {
  GroupModel({
    required super.id,
    required super.name,
    super.handle,
    required super.languageCode,
    required super.category,
    super.description,
    super.proficiencyFrom,
    super.proficiencyTo,
    required super.isPublic,
    super.joinApproval,
    super.maxMembers,
    required super.memberCount,
    required super.creatorId,
    super.imageUrl,
    super.chatId,
    super.inviteCode,
    required super.createdAt,
    super.updatedAt,
    super.userRole,
    super.isMember,
  });

  factory GroupModel.fromJson(Map<String, dynamic> json) {
    return GroupModel(
      id: json['id'] as String,
      name: json['name'] as String,
      handle: json['handle'] as String?,
      languageCode: json['language_code'] as String? ?? 'en',
      category: json['category'] as String? ?? 'general',
      description: json['description'] as String?,
      proficiencyFrom: json['proficiency_from'] as String?,
      proficiencyTo: json['proficiency_to'] as String?,
      isPublic: json['is_public'] as bool? ?? true,
      joinApproval: json['join_approval'] as String?,
      maxMembers: json['max_members'] as int?,
      memberCount: json['member_count'] as int? ?? 0,
      creatorId: json['creator_id'] as String,
      imageUrl: (json['image_url'] ?? json['avatar_url']) as String?,
      chatId: json['chat_id'] as String?,
      inviteCode: json['invite_code'] as String?,
      createdAt: json['created_at'] != null
          ? DateTime.parse(json['created_at'] as String)
          : DateTime.now(),
      updatedAt: json['updated_at'] != null
          ? DateTime.parse(json['updated_at'] as String)
          : null,
      userRole: json['user_role'] != null
          ? GroupRole.fromString(json['user_role'] as String)
          : null,
      isMember: json['is_member'] as bool?,
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'id': id,
      'name': name,
      'handle': handle,
      'language_code': languageCode,
      'category': category,
      'description': description,
      'proficiency_from': proficiencyFrom,
      'proficiency_to': proficiencyTo,
      'is_public': isPublic,
      'join_approval': joinApproval,
      'max_members': maxMembers,
      'member_count': memberCount,
      'creator_id': creatorId,
      'image_url': imageUrl,
      'chat_id': chatId,
      'invite_code': inviteCode,
      'created_at': createdAt.toIso8601String(),
      'updated_at': updatedAt?.toIso8601String(),
      'user_role': userRole?.toJson(),
      'is_member': isMember,
    };
  }
}

class GroupMemberModel extends GroupMember {
  GroupMemberModel({
    required super.groupId,
    required super.user,
    required super.role,
    required super.joinedAt,
  });

  factory GroupMemberModel.fromJson(Map<String, dynamic> json) {
    // API returns flat structure with user_id, username, avatar_url
    // Build a UserModel from these flat fields
    final user = UserModel(
      id: json['user_id'] as String? ?? '',
      username: json['username'] as String? ?? '',
      email: '', // Not provided in member list
      profilePictureUrl: json['avatar_url'] as String? ?? '',
      createdAt: DateTime.now(),
    );

    return GroupMemberModel(
      groupId: json['group_id'] as String? ?? '',
      user: user,
      role: GroupRole.fromString(json['role'] as String? ?? 'member'),
      joinedAt: json['joined_at'] != null
          ? DateTime.parse(json['joined_at'] as String)
          : DateTime.now(),
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'group_id': groupId,
      'user': (user as UserModel).toJson(),
      'role': role.toJson(),
      'joined_at': joinedAt.toIso8601String(),
    };
  }
}
