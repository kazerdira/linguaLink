import 'package:equatable/equatable.dart';
import '../../../domain/entities/group.dart';

abstract class GroupState extends Equatable {
  const GroupState();

  @override
  List<Object?> get props => [];
}

class GroupInitial extends GroupState {}

class GroupLoading extends GroupState {}

/// User's groups loaded
class MyGroupsLoaded extends GroupState {
  final List<Group> groups;
  final int total;
  final bool hasMore;

  const MyGroupsLoaded({
    required this.groups,
    required this.total,
    this.hasMore = false,
  });

  @override
  List<Object> get props => [groups, total, hasMore];
}

/// Discovered groups loaded
class DiscoveredGroupsLoaded extends GroupState {
  final List<Group> groups;
  final int total;
  final bool hasMore;

  const DiscoveredGroupsLoaded({
    required this.groups,
    required this.total,
    this.hasMore = false,
  });

  @override
  List<Object> get props => [groups, total, hasMore];
}

/// Group created successfully
class GroupCreated extends GroupState {
  final Group group;

  const GroupCreated(this.group);

  @override
  List<Object> get props => [group];
}

/// Group details loaded
class GroupDetailsLoaded extends GroupState {
  final Group group;

  const GroupDetailsLoaded(this.group);

  @override
  List<Object> get props => [group];
}

/// Group updated successfully
class GroupUpdated extends GroupState {
  final Group group;

  const GroupUpdated(this.group);

  @override
  List<Object> get props => [group];
}

/// Group deleted successfully
class GroupDeleted extends GroupState {
  final String groupId;

  const GroupDeleted(this.groupId);

  @override
  List<Object> get props => [groupId];
}

/// Joined group successfully
class GroupJoined extends GroupState {
  final String groupId;

  const GroupJoined(this.groupId);

  @override
  List<Object> get props => [groupId];
}

/// Joined group by invite code successfully
class GroupJoinedByCode extends GroupState {
  final String groupId;
  final String groupName;

  const GroupJoinedByCode({
    required this.groupId,
    required this.groupName,
  });

  @override
  List<Object> get props => [groupId, groupName];
}

/// Left group successfully
class GroupLeft extends GroupState {
  final String groupId;

  const GroupLeft(this.groupId);

  @override
  List<Object> get props => [groupId];
}

/// Loading group members
class GroupMembersLoading extends GroupState {
  final String groupId;

  const GroupMembersLoading({required this.groupId});

  @override
  List<Object> get props => [groupId];
}

/// Group members loaded
class GroupMembersLoaded extends GroupState {
  final String groupId;
  final List<GroupMember> members;
  final int total;
  final bool hasMore;

  const GroupMembersLoaded({
    required this.groupId,
    required this.members,
    required this.total,
    this.hasMore = false,
  });

  @override
  List<Object> get props => [groupId, members, total, hasMore];
}

/// Member removed successfully
class MemberRemoved extends GroupState {
  final String groupId;
  final String userId;

  const MemberRemoved({
    required this.groupId,
    required this.userId,
  });

  @override
  List<Object> get props => [groupId, userId];
}

/// Member role updated successfully
class MemberRoleUpdated extends GroupState {
  final String groupId;
  final String userId;
  final String role;

  const MemberRoleUpdated({
    required this.groupId,
    required this.userId,
    required this.role,
  });

  @override
  List<Object> get props => [groupId, userId, role];
}

/// Group operation error
class GroupError extends GroupState {
  final String message;

  const GroupError(this.message);

  @override
  List<Object> get props => [message];
}
