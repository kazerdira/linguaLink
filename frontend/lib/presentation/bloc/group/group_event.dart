import 'package:equatable/equatable.dart';

abstract class GroupEvent extends Equatable {
  const GroupEvent();

  @override
  List<Object?> get props => [];
}

/// Load user's groups
class LoadMyGroups extends GroupEvent {
  final int limit;
  final int offset;

  const LoadMyGroups({this.limit = 20, this.offset = 0});

  @override
  List<Object?> get props => [limit, offset];
}

/// Restore cached user's groups
class RestoreMyGroups extends GroupEvent {
  const RestoreMyGroups();
}

/// Discover public groups
class DiscoverGroups extends GroupEvent {
  final String? language;
  final int limit;
  final int offset;

  const DiscoverGroups({
    this.language,
    this.limit = 20,
    this.offset = 0,
  });

  @override
  List<Object?> get props => [language, limit, offset];
}

/// Create a new group
class CreateGroup extends GroupEvent {
  final String name;
  final String handle; // Unique identifier like @mySpanishGrammar
  final String languageCode;
  final String category;
  final String? description;
  final String? proficiencyFrom;
  final String? proficiencyTo;
  final bool isPublic;
  final String? joinApproval;
  final int? maxMembers;

  const CreateGroup({
    required this.name,
    required this.handle,
    required this.languageCode,
    required this.category,
    this.description,
    this.proficiencyFrom,
    this.proficiencyTo,
    this.isPublic = true,
    this.joinApproval,
    this.maxMembers,
  });

  @override
  List<Object?> get props => [
        name,
        handle,
        languageCode,
        category,
        description,
        proficiencyFrom,
        proficiencyTo,
        isPublic,
        joinApproval,
        maxMembers,
      ];
}

/// Load group details
class LoadGroupDetails extends GroupEvent {
  final String groupId;

  const LoadGroupDetails(this.groupId);

  @override
  List<Object> get props => [groupId];
}

/// Update group settings
class UpdateGroup extends GroupEvent {
  final String groupId;
  final String? name;
  final String? description;
  final bool? isPublic;
  final String? joinApproval;
  final int? maxMembers;

  const UpdateGroup({
    required this.groupId,
    this.name,
    this.description,
    this.isPublic,
    this.joinApproval,
    this.maxMembers,
  });

  @override
  List<Object?> get props => [
        groupId,
        name,
        description,
        isPublic,
        joinApproval,
        maxMembers,
      ];
}

/// Delete a group
class DeleteGroup extends GroupEvent {
  final String groupId;

  const DeleteGroup(this.groupId);

  @override
  List<Object> get props => [groupId];
}

/// Join a group
class JoinGroup extends GroupEvent {
  final String groupId;
  final String? inviteCode;

  const JoinGroup({
    required this.groupId,
    this.inviteCode,
  });

  @override
  List<Object?> get props => [groupId, inviteCode];
}

/// Join a group by invite code only
class JoinGroupByCode extends GroupEvent {
  final String inviteCode;

  const JoinGroupByCode(this.inviteCode);

  @override
  List<Object> get props => [inviteCode];
}

/// Leave a group
class LeaveGroup extends GroupEvent {
  final String groupId;

  const LeaveGroup(this.groupId);

  @override
  List<Object> get props => [groupId];
}

/// Load group members
class LoadGroupMembers extends GroupEvent {
  final String groupId;
  final int limit;
  final int offset;

  const LoadGroupMembers({
    required this.groupId,
    this.limit = 50,
    this.offset = 0,
  });

  @override
  List<Object?> get props => [groupId, limit, offset];
}

/// Remove member from group
class RemoveGroupMember extends GroupEvent {
  final String groupId;
  final String userId;

  const RemoveGroupMember({
    required this.groupId,
    required this.userId,
  });

  @override
  List<Object> get props => [groupId, userId];
}

/// Update member role
class UpdateMemberRole extends GroupEvent {
  final String groupId;
  final String userId;
  final String role;

  const UpdateMemberRole({
    required this.groupId,
    required this.userId,
    required this.role,
  });

  @override
  List<Object> get props => [groupId, userId, role];
}
