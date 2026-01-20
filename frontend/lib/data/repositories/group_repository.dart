import 'package:flutter/foundation.dart';
import '../../core/network/api_client.dart';
import '../../domain/entities/group.dart';
import '../../domain/repositories/i_group_repository.dart';
import '../models/group_model.dart';

class GroupRepository implements IGroupRepository {
  final ApiClient _apiClient;

  GroupRepository({ApiClient? apiClient})
      : _apiClient = apiClient ?? ApiClient();

  @override
  Future<Group> createGroup({
    required String name,
    required String handle,
    required String languageCode,
    required String category,
    String? description,
    String? proficiencyFrom,
    String? proficiencyTo,
    bool isPublic = true,
    String? joinApproval,
    int? maxMembers,
  }) async {
    final data = await _apiClient.createGroup(
      name: name,
      handle: handle,
      languageCode: languageCode,
      category: category,
      description: description,
      proficiencyFrom: proficiencyFrom,
      proficiencyTo: proficiencyTo,
      isPublic: isPublic,
      joinApproval: joinApproval,
      maxMembers: maxMembers,
    );
    debugPrint('🔵 createGroup response: $data');
    final groupData = data['group'] as Map<String, dynamic>?;
    if (groupData == null) {
      debugPrint('🔴 group data is null! Full response: $data');
      throw Exception('Invalid response: missing group data');
    }
    debugPrint('🟢 groupData: $groupData');
    return GroupModel.fromJson(groupData);
  }

  @override
  Future<List<Group>> getMyGroups({int limit = 20, int offset = 0}) async {
    final data = await _apiClient.getMyGroups(limit: limit, offset: offset);
    final groups = data['groups'] as List? ?? [];
    return groups.map((json) => GroupModel.fromJson(json)).toList();
  }

  @override
  Future<List<Group>> discoverGroups({
    String? language,
    int limit = 20,
    int offset = 0,
  }) async {
    final data = await _apiClient.discoverGroups(
      language: language,
      limit: limit,
      offset: offset,
    );
    final groups = data['groups'] as List? ?? [];
    return groups.map((json) => GroupModel.fromJson(json)).toList();
  }

  @override
  Future<Group> getGroup(String groupId) async {
    final data = await _apiClient.getGroupDetails(groupId);
    return GroupModel.fromJson(data['group']);
  }

  @override
  Future<Group> updateGroup(
    String groupId, {
    String? name,
    String? description,
    bool? isPublic,
    String? joinApproval,
    int? maxMembers,
  }) async {
    final data = await _apiClient.updateGroup(
      groupId,
      name: name,
      description: description,
      isPublic: isPublic,
      joinApproval: joinApproval,
      maxMembers: maxMembers,
    );
    return GroupModel.fromJson(data['group']);
  }

  @override
  Future<void> deleteGroup(String groupId) async {
    await _apiClient.deleteGroup(groupId);
  }

  @override
  Future<void> joinGroup(String groupId, {String? inviteCode}) async {
    await _apiClient.joinGroup(groupId, inviteCode: inviteCode);
  }

  @override
  Future<Map<String, dynamic>> joinGroupByCode(String inviteCode) async {
    return await _apiClient.joinGroupByCode(inviteCode);
  }

  @override
  Future<void> leaveGroup(String groupId) async {
    await _apiClient.leaveGroup(groupId);
  }

  @override
  Future<List<GroupMember>> getGroupMembers(
    String groupId, {
    int limit = 50,
    int offset = 0,
  }) async {
    final data = await _apiClient.getGroupMembers(
      groupId,
      limit: limit,
      offset: offset,
    );
    final members = data['members'] as List? ?? [];
    return members.map((json) => GroupMemberModel.fromJson(json)).toList();
  }

  @override
  Future<void> removeGroupMember(String groupId, String userId) async {
    await _apiClient.removeGroupMember(groupId, userId);
  }

  @override
  Future<void> updateMemberRole(
    String groupId,
    String userId,
    String role,
  ) async {
    await _apiClient.updateMemberRole(groupId, userId, role);
  }
}
