import '../entities/group.dart';

abstract class IGroupRepository {
  /// Create a new group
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
  });

  /// Get user's groups
  Future<List<Group>> getMyGroups({int limit = 20, int offset = 0});

  /// Discover public groups
  Future<List<Group>> discoverGroups(
      {String? language, int limit = 20, int offset = 0});

  /// Get group details
  Future<Group> getGroup(String groupId);

  /// Update group settings (admin only)
  Future<Group> updateGroup(
    String groupId, {
    String? name,
    String? description,
    bool? isPublic,
    String? joinApproval,
    int? maxMembers,
  });

  /// Delete group (creator only)
  Future<void> deleteGroup(String groupId);

  /// Join a group
  Future<void> joinGroup(String groupId, {String? inviteCode});

  /// Join a group by invite code only
  Future<Map<String, dynamic>> joinGroupByCode(String inviteCode);

  /// Leave a group
  Future<void> leaveGroup(String groupId);

  /// Get group members
  Future<List<GroupMember>> getGroupMembers(String groupId,
      {int limit = 50, int offset = 0});

  /// Remove member from group (admin only)
  Future<void> removeGroupMember(String groupId, String userId);

  /// Update member role (admin only)
  Future<void> updateMemberRole(String groupId, String userId, String role);
}
