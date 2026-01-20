import 'package:equatable/equatable.dart';
import 'user.dart';

enum GroupRole {
  creator,
  admin,
  moderator,
  member;

  static GroupRole fromString(String role) {
    switch (role.toLowerCase()) {
      case 'creator':
        return GroupRole.creator;
      case 'admin':
        return GroupRole.admin;
      case 'moderator':
        return GroupRole.moderator;
      case 'member':
        return GroupRole.member;
      default:
        return GroupRole.member;
    }
  }

  String toJson() => name;

  bool get canManageMembers =>
      this == creator || this == admin || this == moderator;
  bool get canEditGroup => this == creator || this == admin;
  bool get canDeleteGroup => this == creator;
}

class Group extends Equatable {
  final String id;
  final String name;
  final String? handle; // Unique identifier like @mySpanishGrammar
  final String? description;
  final String languageCode;
  final String category;
  final String? proficiencyFrom;
  final String? proficiencyTo;
  final bool isPublic;
  final String? joinApproval; // 'auto', 'approval', 'invite_only'
  final int? maxMembers;
  final int memberCount;
  final String creatorId;
  final String? imageUrl;
  final String? chatId; // Associated group chat
  final String? inviteCode; // Invite code for private groups
  final DateTime createdAt;
  final DateTime? updatedAt;

  // User-specific fields (populated when fetching for current user)
  final GroupRole? userRole;
  final bool? isMember;

  const Group({
    required this.id,
    required this.name,
    this.handle,
    this.description,
    required this.languageCode,
    required this.category,
    this.proficiencyFrom,
    this.proficiencyTo,
    required this.isPublic,
    this.joinApproval,
    this.maxMembers,
    required this.memberCount,
    required this.creatorId,
    this.imageUrl,
    this.chatId,
    this.inviteCode,
    required this.createdAt,
    this.updatedAt,
    this.userRole,
    this.isMember,
  });

  Group copyWith({
    String? id,
    String? name,
    String? handle,
    String? description,
    String? languageCode,
    String? category,
    String? proficiencyFrom,
    String? proficiencyTo,
    bool? isPublic,
    String? joinApproval,
    int? maxMembers,
    int? memberCount,
    String? creatorId,
    String? imageUrl,
    String? chatId,
    String? inviteCode,
    DateTime? createdAt,
    DateTime? updatedAt,
    GroupRole? userRole,
    bool? isMember,
  }) {
    return Group(
      id: id ?? this.id,
      name: name ?? this.name,
      handle: handle ?? this.handle,
      description: description ?? this.description,
      languageCode: languageCode ?? this.languageCode,
      category: category ?? this.category,
      proficiencyFrom: proficiencyFrom ?? this.proficiencyFrom,
      proficiencyTo: proficiencyTo ?? this.proficiencyTo,
      isPublic: isPublic ?? this.isPublic,
      joinApproval: joinApproval ?? this.joinApproval,
      maxMembers: maxMembers ?? this.maxMembers,
      memberCount: memberCount ?? this.memberCount,
      creatorId: creatorId ?? this.creatorId,
      imageUrl: imageUrl ?? this.imageUrl,
      chatId: chatId ?? this.chatId,
      inviteCode: inviteCode ?? this.inviteCode,
      createdAt: createdAt ?? this.createdAt,
      updatedAt: updatedAt ?? this.updatedAt,
      userRole: userRole ?? this.userRole,
      isMember: isMember ?? this.isMember,
    );
  }

  bool get isFull => maxMembers != null && memberCount >= maxMembers!;

  /// Check if user can join directly (without approval)
  bool get canJoinDirectly => isPublic && joinApproval == 'auto' && !isFull;

  /// Get proficiency range display string
  String get proficiencyRange {
    if (proficiencyFrom == null && proficiencyTo == null) return 'All levels';
    if (proficiencyFrom == null) return 'Up to $proficiencyTo';
    if (proficiencyTo == null) return 'From $proficiencyFrom';
    if (proficiencyFrom == proficiencyTo) return proficiencyFrom!;
    return '$proficiencyFrom - $proficiencyTo';
  }

  @override
  List<Object?> get props => [
        id,
        name,
        handle,
        description,
        languageCode,
        category,
        proficiencyFrom,
        proficiencyTo,
        isPublic,
        joinApproval,
        maxMembers,
        memberCount,
        creatorId,
        imageUrl,
        chatId,
        inviteCode,
        createdAt,
        updatedAt,
        userRole,
        isMember,
      ];
}

class GroupMember extends Equatable {
  final String groupId;
  final User user;
  final GroupRole role;
  final DateTime joinedAt;

  const GroupMember({
    required this.groupId,
    required this.user,
    required this.role,
    required this.joinedAt,
  });

  @override
  List<Object?> get props => [groupId, user.id, role, joinedAt];
}
