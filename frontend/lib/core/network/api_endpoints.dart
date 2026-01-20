class ApiEndpoints {
  ApiEndpoints._();

  // Auth
  static const String register = '/auth/register';
  static const String login = '/auth/login';
  static const String logout = '/auth/logout';
  static const String refreshToken = '/auth/refresh';
  static const String verifyEmail = '/auth/verify-email';
  static const String resendVerification = '/auth/resend-verification';

  // User
  static const String searchUsers = '/users/search';
  static String userProfile(String userId) => '/users/$userId';
  static String userConnections(String userId) => '/users/$userId/connections';
  static const String profile = '/profile';
  static const String updateProfile = '/profile';
  static const String updateProfilePicture = '/profile/picture';
  static const String updateNotificationPrefs = '/profile/notifications';
  static const String updatePrivacySettings = '/profile/privacy';

  // Connections
  static const String connectionRequests = '/connections/requests';
  static const String sentConnectionRequests = '/connections/requests/sent';
  static String acceptConnection(String id) =>
      '/connections/requests/$id/accept';
  static String rejectConnection(String id) =>
      '/connections/requests/$id/decline';
  static String cancelConnectionRequest(String id) =>
      '/connections/requests/$id';
  static String cancelConnectionRequestByTarget(String userId) =>
      '/connections/requests/to/$userId';
  static const String myConnections = '/connections';
  static String removeConnection(String connectionId) =>
      '/connections/$connectionId';

  // Blocking
  static const String blockedUsers = '/blocked';
  static String blockUser(String userId) => '/blocked/$userId';
  static String unblockUser(String userId) => '/blocked/$userId';

  // Groups
  static const String myGroups = '/groups';
  static const String discoverGroups = '/groups/discover';
  static const String createGroup = '/groups';
  static const String joinByCode = '/groups/join-by-code';
  static String groupDetails(String groupId) => '/groups/$groupId';
  static String updateGroup(String groupId) => '/groups/$groupId';
  static String deleteGroup(String groupId) => '/groups/$groupId';
  static String joinGroup(String groupId) => '/groups/$groupId/join';
  static String leaveGroup(String groupId) => '/groups/$groupId/leave';
  static String groupMembers(String groupId) => '/groups/$groupId/members';
  static String removeGroupMember(String groupId, String userId) =>
      '/groups/$groupId/members/$userId';
  static String updateMemberRole(String groupId, String userId) =>
      '/groups/$groupId/members/$userId/role';
  @Deprecated('Use discoverGroups instead')
  static const String searchGroups = '/groups/discover';

  // Group Polls
  static String groupPolls(String groupId) => '/groups/$groupId/polls';
  static String groupPoll(String groupId, String pollId) =>
      '/groups/$groupId/polls/$pollId';
  static String votePoll(String groupId, String pollId) =>
      '/groups/$groupId/polls/$pollId/vote';
  static String closePoll(String groupId, String pollId) =>
      '/groups/$groupId/polls/$pollId/close';

  // Group Events
  static String groupEvents(String groupId) => '/groups/$groupId/events';
  static String groupEvent(String groupId, String eventId) =>
      '/groups/$groupId/events/$eventId';
  static String rsvpEvent(String groupId, String eventId) =>
      '/groups/$groupId/events/$eventId/rsvp';

  // Chat
  static const String myChats = '/chats';
  static String chat(String chatId) => '/chats/$chatId';
  static String directChat(String userId) => '/chats/direct/$userId';
  static String chatMessages(String chatId) => '/chats/$chatId/messages';
  static String sendMessage(String chatId) => '/chats/$chatId/messages';
  static String markChatAsRead(String chatId) => '/chats/$chatId/read';
  static String muteChat(String chatId) => '/chats/$chatId/mute';
  static String unmuteChat(String chatId) => '/chats/$chatId/unmute';
  static String pinChat(String chatId) => '/chats/$chatId/pin';
  static String unpinChat(String chatId) => '/chats/$chatId/unpin';
  static String deleteChat(String chatId) => '/chats/$chatId';

  // Messages
  static String editMessage(String chatId, String messageId) =>
      '/chats/$chatId/messages/$messageId';
  static String deleteMessage(String chatId, String messageId) =>
      '/chats/$chatId/messages/$messageId';
  static String addReaction(String chatId, String messageId) =>
      '/chats/$chatId/messages/$messageId/react';
  static String removeReaction(String chatId, String messageId) =>
      '/chats/$chatId/messages/$messageId/react';

  // Pinned Messages
  static String pinnedMessages(String chatId) => '/chats/$chatId/pinned';
  static String pinMessage(String chatId, String messageId) =>
      '/chats/$chatId/messages/$messageId/pin';
  static String unpinMessage(String chatId, String messageId) =>
      '/chats/$chatId/messages/$messageId/pin';

  // Legacy endpoints (for backward compatibility)
  static String markAsRead(String chatId) => '/chats/$chatId/read';

  // WebSocket
  static const String webSocket = '/ws';
}
