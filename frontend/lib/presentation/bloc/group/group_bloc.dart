import 'package:flutter_bloc/flutter_bloc.dart';
import '../../../data/repositories/group_repository.dart';
import '../../../domain/entities/group.dart';
import 'group_event.dart';
import 'group_state.dart';

class GroupBloc extends Bloc<GroupEvent, GroupState> {
  final GroupRepository _repository;

  // Cache data to persist across state changes
  List<Group> _cachedMyGroups = [];
  List<Group> _cachedDiscoveredGroups = [];
  Map<String, List<GroupMember>> _cachedMembers = {};
  Map<String, Group> _cachedGroupDetails = {};

  GroupBloc({required GroupRepository repository})
      : _repository = repository,
        super(GroupInitial()) {
    on<LoadMyGroups>(_onLoadMyGroups);
    on<DiscoverGroups>(_onDiscoverGroups);
    on<CreateGroup>(_onCreateGroup);
    on<LoadGroupDetails>(_onLoadGroupDetails);
    on<UpdateGroup>(_onUpdateGroup);
    on<DeleteGroup>(_onDeleteGroup);
    on<JoinGroup>(_onJoinGroup);
    on<JoinGroupByCode>(_onJoinGroupByCode);
    on<LeaveGroup>(_onLeaveGroup);
    on<LoadGroupMembers>(_onLoadGroupMembers);
    on<RemoveGroupMember>(_onRemoveGroupMember);
    on<UpdateMemberRole>(_onUpdateMemberRole);
    on<RestoreMyGroups>(_onRestoreMyGroups);
  }

  // Getters for cached data
  List<Group> get cachedMyGroups => _cachedMyGroups;
  List<Group> get cachedDiscoveredGroups => _cachedDiscoveredGroups;
  List<GroupMember>? getCachedMembers(String groupId) =>
      _cachedMembers[groupId];
  Group? getCachedGroupDetails(String groupId) => _cachedGroupDetails[groupId];

  Future<void> _onRestoreMyGroups(
    RestoreMyGroups event,
    Emitter<GroupState> emit,
  ) async {
    if (_cachedMyGroups.isNotEmpty) {
      emit(MyGroupsLoaded(
        groups: _cachedMyGroups,
        total: _cachedMyGroups.length,
        hasMore: false,
      ));
    } else {
      add(const LoadMyGroups());
    }
  }

  Future<void> _onLoadMyGroups(
    LoadMyGroups event,
    Emitter<GroupState> emit,
  ) async {
    try {
      emit(GroupLoading());

      final groups = await _repository.getMyGroups(
        limit: event.limit,
        offset: event.offset,
      );

      // Cache the groups
      _cachedMyGroups = groups;

      final total = groups.length;
      final hasMore = groups.length >= event.limit;

      emit(MyGroupsLoaded(
        groups: groups,
        total: total,
        hasMore: hasMore,
      ));
    } catch (e) {
      emit(GroupError(e.toString()));
    }
  }

  Future<void> _onDiscoverGroups(
    DiscoverGroups event,
    Emitter<GroupState> emit,
  ) async {
    try {
      emit(GroupLoading());

      final groups = await _repository.discoverGroups(
        language: event.language,
        limit: event.limit,
        offset: event.offset,
      );

      // Cache discovered groups
      _cachedDiscoveredGroups = groups;

      final total = groups.length;
      final hasMore = groups.length >= event.limit;

      emit(DiscoveredGroupsLoaded(
        groups: groups,
        total: total,
        hasMore: hasMore,
      ));
    } catch (e) {
      emit(GroupError(e.toString()));
    }
  }

  Future<void> _onCreateGroup(
    CreateGroup event,
    Emitter<GroupState> emit,
  ) async {
    try {
      emit(GroupLoading());

      final group = await _repository.createGroup(
        name: event.name,
        handle: event.handle,
        languageCode: event.languageCode,
        category: event.category,
        description: event.description,
        proficiencyFrom: event.proficiencyFrom,
        proficiencyTo: event.proficiencyTo,
        isPublic: event.isPublic,
        joinApproval: event.joinApproval,
        maxMembers: event.maxMembers,
      );

      emit(GroupCreated(group));
    } catch (e) {
      emit(GroupError(e.toString()));
    }
  }

  Future<void> _onLoadGroupDetails(
    LoadGroupDetails event,
    Emitter<GroupState> emit,
  ) async {
    try {
      emit(GroupLoading());

      final group = await _repository.getGroup(event.groupId);

      // Cache group details
      _cachedGroupDetails[event.groupId] = group;

      emit(GroupDetailsLoaded(group));
    } catch (e) {
      emit(GroupError(e.toString()));
    }
  }

  Future<void> _onUpdateGroup(
    UpdateGroup event,
    Emitter<GroupState> emit,
  ) async {
    try {
      emit(GroupLoading());

      final group = await _repository.updateGroup(
        event.groupId,
        name: event.name,
        description: event.description,
        isPublic: event.isPublic,
        joinApproval: event.joinApproval,
        maxMembers: event.maxMembers,
      );

      emit(GroupUpdated(group));
    } catch (e) {
      emit(GroupError(e.toString()));
    }
  }

  Future<void> _onDeleteGroup(
    DeleteGroup event,
    Emitter<GroupState> emit,
  ) async {
    try {
      emit(GroupLoading());
      await _repository.deleteGroup(event.groupId);
      emit(GroupDeleted(event.groupId));
    } catch (e) {
      emit(GroupError(e.toString()));
    }
  }

  Future<void> _onJoinGroup(
    JoinGroup event,
    Emitter<GroupState> emit,
  ) async {
    try {
      await _repository.joinGroup(event.groupId, inviteCode: event.inviteCode);
      emit(GroupJoined(event.groupId));
    } catch (e) {
      emit(GroupError(e.toString()));
    }
  }

  Future<void> _onJoinGroupByCode(
    JoinGroupByCode event,
    Emitter<GroupState> emit,
  ) async {
    try {
      emit(GroupLoading());
      final result = await _repository.joinGroupByCode(event.inviteCode);
      emit(GroupJoinedByCode(
        groupId: result['group_id'] as String,
        groupName: result['name'] as String,
      ));
    } catch (e) {
      emit(GroupError(e.toString()));
    }
  }

  Future<void> _onLeaveGroup(
    LeaveGroup event,
    Emitter<GroupState> emit,
  ) async {
    try {
      await _repository.leaveGroup(event.groupId);
      emit(GroupLeft(event.groupId));
    } catch (e) {
      emit(GroupError(e.toString()));
    }
  }

  Future<void> _onLoadGroupMembers(
    LoadGroupMembers event,
    Emitter<GroupState> emit,
  ) async {
    try {
      // Check if we have cached members for quick display
      final cached = _cachedMembers[event.groupId];
      if (cached != null && cached.isNotEmpty) {
        emit(GroupMembersLoaded(
          groupId: event.groupId,
          members: cached,
          total: cached.length,
          hasMore: false,
        ));
      } else {
        emit(GroupMembersLoading(groupId: event.groupId));
      }

      final members = await _repository.getGroupMembers(
        event.groupId,
        limit: event.limit,
        offset: event.offset,
      );

      // Cache members
      _cachedMembers[event.groupId] = members;

      final total = members.length;
      final hasMore = members.length >= event.limit;

      emit(GroupMembersLoaded(
        groupId: event.groupId,
        members: members,
        total: total,
        hasMore: hasMore,
      ));
    } catch (e) {
      emit(GroupError(e.toString()));
    }
  }

  Future<void> _onRemoveGroupMember(
    RemoveGroupMember event,
    Emitter<GroupState> emit,
  ) async {
    try {
      await _repository.removeGroupMember(event.groupId, event.userId);
      emit(MemberRemoved(groupId: event.groupId, userId: event.userId));
    } catch (e) {
      emit(GroupError(e.toString()));
    }
  }

  Future<void> _onUpdateMemberRole(
    UpdateMemberRole event,
    Emitter<GroupState> emit,
  ) async {
    try {
      await _repository.updateMemberRole(
        event.groupId,
        event.userId,
        event.role,
      );
      emit(MemberRoleUpdated(
        groupId: event.groupId,
        userId: event.userId,
        role: event.role,
      ));
    } catch (e) {
      emit(GroupError(e.toString()));
    }
  }
}
