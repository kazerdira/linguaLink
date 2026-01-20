import 'package:dio/dio.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'api_exception.dart';
import 'api_endpoints.dart';
import '../../domain/entities/message.dart';
import '../../data/models/chat_model.dart';

class ApiClient {
  late final Dio _dio;
  final FlutterSecureStorage _storage = const FlutterSecureStorage();

  // Use your computer's LAN IP for physical device
  // Use 10.0.2.2 for Android emulator
  static const String _baseUrl = 'http://192.168.1.15:8080/api/v1';

  ApiClient() {
    _dio = Dio(BaseOptions(
      baseUrl: _baseUrl,
      connectTimeout: const Duration(seconds: 30),
      receiveTimeout: const Duration(seconds: 30),
      headers: {
        'Content-Type': 'application/json',
        'Accept': 'application/json',
      },
    ));

    _setupInterceptors();
  }

  bool _isRefreshing = false;

  void _setupInterceptors() {
    _dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (options, handler) async {
          // Add auth token if available (skip for refresh endpoint)
          if (!options.path.contains('/auth/refresh')) {
            final token = await _storage.read(key: 'access_token');
            if (token != null) {
              options.headers['Authorization'] = 'Bearer $token';
            }
          }
          return handler.next(options);
        },
        onError: (error, handler) async {
          // Handle 401 - Unauthorized (but not for refresh endpoint to avoid loop)
          if (error.response?.statusCode == 401 &&
              !error.requestOptions.path.contains('/auth/refresh') &&
              !_isRefreshing) {
            _isRefreshing = true;
            try {
              // Try to refresh token
              final refreshed = await _refreshToken();
              if (refreshed) {
                // Retry the original request
                final opts = error.requestOptions;
                final token = await _storage.read(key: 'access_token');
                opts.headers['Authorization'] = 'Bearer $token';

                try {
                  final response = await _dio.fetch(opts);
                  return handler.resolve(response);
                } catch (e) {
                  return handler.next(error);
                }
              } else {
                // Refresh failed - logout user
                await _clearTokens();
              }
            } finally {
              _isRefreshing = false;
            }
          }

          // Convert to ApiException
          final apiException = ApiException.fromDioError(error);
          return handler.reject(
            DioException(
              requestOptions: error.requestOptions,
              response: error.response, // IMPORTANT: Keep the original response
              error: apiException,
              type: error.type,
            ),
          );
        },
      ),
    );
  }

  Future<bool> _refreshToken() async {
    try {
      final refreshToken = await _storage.read(key: 'refresh_token');
      if (refreshToken == null) return false;

      final response = await _dio.post(
        ApiEndpoints.refreshToken,
        data: {'refresh_token': refreshToken},
      );

      // Backend returns: {"tokens": {"access_token": "...", "refresh_token": "..."}}
      final tokens = response.data['tokens'];
      if (tokens == null) return false;

      final accessToken = tokens['access_token'];
      final newRefreshToken = tokens['refresh_token'];

      await _storage.write(key: 'access_token', value: accessToken);
      if (newRefreshToken != null) {
        await _storage.write(key: 'refresh_token', value: newRefreshToken);
      }
      return true;
    } catch (e) {
      return false;
    }
  }

  /// Public method to manually refresh the token (used by WebSocket service)
  Future<void> refreshTokenManually(String refreshToken) async {
    final response = await _dio.post(
      ApiEndpoints.refreshToken,
      data: {'refresh_token': refreshToken},
    );

    // Backend returns: {"tokens": {"access_token": "...", "refresh_token": "..."}}
    final tokens = response.data['tokens'];
    final accessToken = tokens['access_token'];
    final newRefreshToken = tokens['refresh_token'];

    await _storage.write(key: 'access_token', value: accessToken);
    if (newRefreshToken != null) {
      await _storage.write(key: 'refresh_token', value: newRefreshToken);
    }
  }

  Future<void> _clearTokens() async {
    await _storage.delete(key: 'access_token');
    await _storage.delete(key: 'refresh_token');
  }

  // ============================================================================
  // AUTHENTICATION
  // ============================================================================

  Future<Map<String, dynamic>> register({
    required String username,
    required String email,
    required String password,
  }) async {
    try {
      print('🔵 Attempting registration for: $email');
      print('🔵 POST ${_dio.options.baseUrl}${ApiEndpoints.register}');

      final response = await _dio.post(
        ApiEndpoints.register,
        data: {
          'username': username,
          'email': email,
          'password': password,
        },
      );

      print('🟢 Registration successful: ${response.statusCode}');
      print('🟢 Response data: ${response.data}');
      print('🟢 Response data type: ${response.data.runtimeType}');
      return response.data;
    } on DioException catch (e) {
      print('🔴 Registration failed: ${e.type} - ${e.message}');
      print('🔴 Response: ${e.response?.data}');
      throw ApiException.fromDioError(e);
    } catch (e) {
      print('🔴 Unexpected error: $e');
      rethrow;
    }
  }

  Future<Map<String, dynamic>> login({
    required String email,
    required String password,
    required String deviceId,
    required String deviceType,
  }) async {
    try {
      print('🔵 Attempting login for: $email');
      print('🔵 Device type: $deviceType, Device ID: $deviceId');

      final response = await _dio.post(
        ApiEndpoints.login,
        data: {
          'email': email,
          'password': password,
          'device_id': deviceId,
          'device_type': deviceType,
        },
      );

      print('🟢 Login successful: ${response.statusCode}');

      // Store tokens
      final tokens = response.data['tokens'];
      await _storage.write(key: 'access_token', value: tokens['access_token']);
      await _storage.write(
          key: 'refresh_token', value: tokens['refresh_token']);

      return response.data;
    } on DioException catch (e) {
      print('🔴 Login failed: ${e.response?.statusCode}');
      print('🔴 Error data: ${e.response?.data}');
      print('🔴 Error type: ${e.type}');
      print('🔴 Error message: ${e.message}');
      print('🔴 Full response: ${e.response}');
      throw ApiException.fromDioError(e);
    }
  }

  Future<void> logout({required String deviceId}) async {
    try {
      await _dio.post(
        ApiEndpoints.logout,
        data: {'device_id': deviceId},
      );
      await _clearTokens();
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<Map<String, dynamic>> verifyEmail({
    required String email,
    required String code,
  }) async {
    try {
      print('🔵 Verifying email: $email with code: $code');
      final response = await _dio.post(
        ApiEndpoints.verifyEmail,
        data: {
          'email': email,
          'code': code,
        },
      );
      print('🟢 Email verified successfully');
      return response.data;
    } on DioException catch (e) {
      print('🔴 Verification failed: ${e.response?.data}');
      throw ApiException.fromDioError(e);
    }
  }

  Future<Map<String, dynamic>> resendVerificationCode({
    required String email,
  }) async {
    try {
      print('🔵 Resending verification code to: $email');
      final response = await _dio.post(
        ApiEndpoints.resendVerification,
        data: {'email': email},
      );
      print('🟢 Verification code sent: ${response.data}');
      return response.data;
    } on DioException catch (e) {
      print('🔴 Resend failed: ${e.response?.data}');
      throw ApiException.fromDioError(e);
    }
  }

  // ============================================================================
  // USER
  // ============================================================================

  Future<Map<String, dynamic>> searchUsers({
    required String query,
    int limit = 20,
    int offset = 0,
  }) async {
    try {
      final response = await _dio.get(
        ApiEndpoints.searchUsers,
        queryParameters: {
          'q': query,
          'limit': limit,
          'offset': offset,
        },
      );
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// Get current user's own profile (uses /profile endpoint)
  Future<Map<String, dynamic>> getMyProfile() async {
    try {
      final response = await _dio.get(ApiEndpoints.profile);
      print('📋 GET /profile response:');
      print(response.data);
      // Backend wraps response in 'user' object
      final userData = response.data['user'] ?? response.data;
      return userData;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// Get another user's profile by ID (uses /users/:id endpoint)
  Future<Map<String, dynamic>> getUserProfile(String userId) async {
    try {
      final response = await _dio.get(ApiEndpoints.userProfile(userId));
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// Get another user's connections list (respects privacy settings)
  Future<Map<String, dynamic>> getUserConnections(String userId,
      {int limit = 20, int offset = 0}) async {
    try {
      final response = await _dio.get(
        ApiEndpoints.userConnections(userId),
        queryParameters: {'limit': limit, 'offset': offset},
      );
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<Map<String, dynamic>> updateProfile({
    String? displayName,
    String? bio,
    String? nativeLanguage,
    List<String>? learningLanguages,
    Map<String, String>? fluencyLevels,
    List<String>? interests,
  }) async {
    try {
      final data = <String, dynamic>{};
      if (displayName != null) data['display_name'] = displayName;
      if (bio != null) data['bio'] = bio;
      if (nativeLanguage != null) data['native_language'] = nativeLanguage;
      if (learningLanguages != null)
        data['learning_languages'] = learningLanguages;
      if (fluencyLevels != null) data['fluency_levels'] = fluencyLevels;
      if (interests != null) data['interests'] = interests;

      final response = await _dio.put(ApiEndpoints.updateProfile, data: data);
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<Map<String, dynamic>> updateNotificationPrefs({
    bool? pushEnabled,
    bool? emailEnabled,
    bool? messageSound,
    bool? mentionSound,
    bool? connectionReqs,
    bool? groupInvites,
  }) async {
    try {
      final data = <String, dynamic>{};
      if (pushEnabled != null) data['push_enabled'] = pushEnabled;
      if (emailEnabled != null) data['email_enabled'] = emailEnabled;
      if (messageSound != null) data['message_sound'] = messageSound;
      if (mentionSound != null) data['mention_sound'] = mentionSound;
      if (connectionReqs != null) data['connection_reqs'] = connectionReqs;
      if (groupInvites != null) data['group_invites'] = groupInvites;

      final response =
          await _dio.put(ApiEndpoints.updateNotificationPrefs, data: data);
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<Map<String, dynamic>> updatePrivacySettings({
    String? profileVisibility,
    String? onlineStatusVisibility,
    String? lastSeenVisibility,
    String? availabilityVisibility,
    String? connectionsVisibility,
    bool? sendSeenReceipts,
    bool? sendTypingIndicator,
    bool? allowMessageForwarding,
  }) async {
    try {
      final data = <String, dynamic>{};
      if (profileVisibility != null)
        data['profile_visibility'] = profileVisibility;
      if (onlineStatusVisibility != null)
        data['online_status_visibility'] = onlineStatusVisibility;
      if (lastSeenVisibility != null)
        data['last_seen_visibility'] = lastSeenVisibility;
      if (availabilityVisibility != null)
        data['availability_visibility'] = availabilityVisibility;
      if (connectionsVisibility != null)
        data['connections_visibility'] = connectionsVisibility;
      if (sendSeenReceipts != null)
        data['send_seen_receipts'] = sendSeenReceipts;
      if (sendTypingIndicator != null)
        data['send_typing_indicator'] = sendTypingIndicator;
      if (allowMessageForwarding != null)
        data['allow_message_forwarding'] = allowMessageForwarding;

      final response =
          await _dio.put(ApiEndpoints.updatePrivacySettings, data: data);
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  // ============================================================================
  // CONNECTIONS
  // ============================================================================

  Future<Map<String, dynamic>> getConnectionRequests({
    int limit = 20,
    int offset = 0,
  }) async {
    try {
      final response = await _dio.get(
        ApiEndpoints.connectionRequests,
        queryParameters: {'limit': limit, 'offset': offset},
      );
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<Map<String, dynamic>> getSentConnectionRequests({
    int limit = 20,
    int offset = 0,
  }) async {
    try {
      final response = await _dio.get(
        ApiEndpoints.sentConnectionRequests,
        queryParameters: {'limit': limit, 'offset': offset},
      );
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<Map<String, dynamic>> sendConnectionRequest({
    required String targetUserId,
    String? message,
  }) async {
    try {
      final response = await _dio.post(
        ApiEndpoints.connectionRequests,
        data: {
          'target_user_id': targetUserId,
          if (message != null) 'message': message,
        },
      );
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<Map<String, dynamic>> acceptConnectionRequest(
      String connectionId) async {
    try {
      final response = await _dio.post(
        ApiEndpoints.acceptConnection(connectionId),
      );
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<Map<String, dynamic>> rejectConnectionRequest(
      String connectionId) async {
    try {
      final response = await _dio.post(
        ApiEndpoints.rejectConnection(connectionId),
      );
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<void> cancelConnectionRequest(String connectionId) async {
    try {
      await _dio.delete(
        ApiEndpoints.cancelConnectionRequest(connectionId),
      );
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<void> cancelConnectionRequestByTarget(String targetUserId) async {
    try {
      await _dio.delete(
        ApiEndpoints.cancelConnectionRequestByTarget(targetUserId),
      );
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<Map<String, dynamic>> getMyConnections({
    String? status,
    int limit = 20,
    int offset = 0,
  }) async {
    try {
      final queryParams = <String, dynamic>{
        'limit': limit,
        'offset': offset,
      };
      if (status != null) queryParams['status'] = status;

      final response = await _dio.get(
        ApiEndpoints.myConnections,
        queryParameters: queryParams,
      );
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<void> blockUser(String userId, {String? reason}) async {
    try {
      await _dio.post(
        ApiEndpoints.blockUser(userId),
        data: {if (reason != null) 'reason': reason},
      );
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<void> unblockUser(String userId) async {
    try {
      await _dio.delete(ApiEndpoints.unblockUser(userId));
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<List<Map<String, dynamic>>> getBlockedUsers({
    int limit = 50,
    int offset = 0,
  }) async {
    try {
      debugPrint('🚫 API: Calling GET ${ApiEndpoints.blockedUsers}');
      final response = await _dio.get(
        ApiEndpoints.blockedUsers,
        queryParameters: {'limit': limit, 'offset': offset},
      );
      debugPrint('🚫 API: Response data: ${response.data}');
      final blocked = response.data['blocked'] as List<dynamic>? ?? [];
      debugPrint('🚫 API: Found ${blocked.length} blocked users');
      return blocked.cast<Map<String, dynamic>>();
    } on DioException catch (e) {
      debugPrint('🚫 API: Error calling blocked users: $e');
      throw ApiException.fromDioError(e);
    }
  }

  Future<void> removeConnection(String connectionId) async {
    try {
      await _dio.delete(ApiEndpoints.removeConnection(connectionId));
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  // ============================================================================
  // GROUPS
  // ============================================================================

  /// Create a new group
  Future<Map<String, dynamic>> createGroup({
    required String name,
    required String handle,
    String? description,
    required String languageCode,
    required String category,
    String? proficiencyFrom,
    String? proficiencyTo,
    bool isPublic = true,
    String? joinApproval,
    int? maxMembers,
  }) async {
    try {
      final data = <String, dynamic>{
        'name': name,
        'handle': handle,
        'language_code': languageCode,
        'category': category,
        'is_public': isPublic,
      };
      if (description != null) data['description'] = description;
      if (proficiencyFrom != null) data['proficiency_from'] = proficiencyFrom;
      if (proficiencyTo != null) data['proficiency_to'] = proficiencyTo;
      if (joinApproval != null) data['join_approval'] = joinApproval;
      if (maxMembers != null) data['max_members'] = maxMembers;

      final response = await _dio.post(ApiEndpoints.createGroup, data: data);
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// Get user's groups
  Future<Map<String, dynamic>> getMyGroups({
    int limit = 20,
    int offset = 0,
  }) async {
    try {
      final response = await _dio.get(
        ApiEndpoints.myGroups,
        queryParameters: {'limit': limit, 'offset': offset},
      );
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// Discover public groups
  Future<Map<String, dynamic>> discoverGroups({
    String? language,
    int limit = 20,
    int offset = 0,
  }) async {
    try {
      final queryParams = <String, dynamic>{
        'limit': limit,
        'offset': offset,
      };
      if (language != null) queryParams['language'] = language;

      final response = await _dio.get(
        ApiEndpoints.discoverGroups,
        queryParameters: queryParams,
      );
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// Get group details
  Future<Map<String, dynamic>> getGroupDetails(String groupId) async {
    try {
      final response = await _dio.get(ApiEndpoints.groupDetails(groupId));
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// Update group
  Future<Map<String, dynamic>> updateGroup(
    String groupId, {
    String? name,
    String? description,
    bool? isPublic,
    String? joinApproval,
    int? maxMembers,
  }) async {
    try {
      final data = <String, dynamic>{};
      if (name != null) data['name'] = name;
      if (description != null) data['description'] = description;
      if (isPublic != null) data['is_public'] = isPublic;
      if (joinApproval != null) data['join_approval'] = joinApproval;
      if (maxMembers != null) data['max_members'] = maxMembers;

      final response = await _dio.put(
        ApiEndpoints.updateGroup(groupId),
        data: data,
      );
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// Delete group
  Future<void> deleteGroup(String groupId) async {
    try {
      await _dio.delete(ApiEndpoints.deleteGroup(groupId));
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// Join a group
  Future<Map<String, dynamic>> joinGroup(
    String groupId, {
    String? inviteCode,
  }) async {
    try {
      final data = <String, dynamic>{};
      if (inviteCode != null) data['invite_code'] = inviteCode;

      final response = await _dio.post(
        ApiEndpoints.joinGroup(groupId),
        data: data.isNotEmpty ? data : null,
      );
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// Join a group by invite code only
  Future<Map<String, dynamic>> joinGroupByCode(String inviteCode) async {
    try {
      final response = await _dio.post(
        ApiEndpoints.joinByCode,
        data: {'invite_code': inviteCode},
      );
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// Leave a group
  Future<void> leaveGroup(String groupId) async {
    try {
      await _dio.post(ApiEndpoints.leaveGroup(groupId));
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// Get group members
  Future<Map<String, dynamic>> getGroupMembers(
    String groupId, {
    int limit = 50,
    int offset = 0,
  }) async {
    try {
      final response = await _dio.get(
        ApiEndpoints.groupMembers(groupId),
        queryParameters: {'limit': limit, 'offset': offset},
      );
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// Remove member from group (admin only)
  Future<void> removeGroupMember(String groupId, String userId) async {
    try {
      await _dio.delete(ApiEndpoints.removeGroupMember(groupId, userId));
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// Update member role (admin only)
  Future<void> updateMemberRole(
    String groupId,
    String userId,
    String role,
  ) async {
    try {
      await _dio.put(
        ApiEndpoints.updateMemberRole(groupId, userId),
        data: {'role': role},
      );
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// @deprecated Use [discoverGroups] instead
  @Deprecated('Use discoverGroups instead')
  Future<Map<String, dynamic>> searchGroups({
    String? query,
    String? language,
    bool? isPublic,
    int limit = 20,
    int offset = 0,
  }) async {
    return discoverGroups(language: language, limit: limit, offset: offset);
  }

  // ============================================================================
  // GROUP POLLS
  // ============================================================================

  /// Create a poll in a group
  Future<Map<String, dynamic>> createPoll(
    String groupId, {
    required String question,
    required List<String> options,
    bool allowMultipleAnswers = false,
    bool isAnonymous = false,
    DateTime? closesAt,
  }) async {
    try {
      final data = <String, dynamic>{
        'question': question,
        'options': options,
        'allow_multiple_answers': allowMultipleAnswers,
        'is_anonymous': isAnonymous,
      };
      if (closesAt != null) {
        // Convert closesAt to duration_hours for backend
        final hoursUntilClose = closesAt.difference(DateTime.now()).inHours;
        if (hoursUntilClose > 0) {
          data['duration_hours'] = hoursUntilClose;
        }
      }

      debugPrint('🗳️ createPoll: groupId=$groupId, data=$data');

      final response = await _dio.post(
        ApiEndpoints.groupPolls(groupId),
        data: data,
      );
      return response.data;
    } on DioException catch (e) {
      debugPrint('❌ createPoll error: ${e.response?.data}');
      throw ApiException.fromDioError(e);
    }
  }

  /// Get polls in a group
  Future<Map<String, dynamic>> getGroupPolls(
    String groupId, {
    int limit = 20,
    int offset = 0,
    String? status, // 'active', 'closed', or null for all
  }) async {
    try {
      final queryParams = <String, dynamic>{
        'limit': limit,
        'offset': offset,
      };
      if (status != null) queryParams['status'] = status;

      final response = await _dio.get(
        ApiEndpoints.groupPolls(groupId),
        queryParameters: queryParams,
      );
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// Get a specific poll
  Future<Map<String, dynamic>> getPoll(String groupId, String pollId) async {
    try {
      final response = await _dio.get(
        ApiEndpoints.groupPoll(groupId, pollId),
      );
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// Vote on a poll
  Future<Map<String, dynamic>> votePoll(
    String groupId,
    String pollId, {
    required List<int> optionIndices,
  }) async {
    try {
      final response = await _dio.post(
        ApiEndpoints.votePoll(groupId, pollId),
        data: {'option_indices': optionIndices},
      );
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// Close a poll (creator/admin only)
  Future<Map<String, dynamic>> closePoll(
    String groupId,
    String pollId,
  ) async {
    try {
      final response = await _dio.post(
        ApiEndpoints.closePoll(groupId, pollId),
      );
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  // ============================================================================
  // GROUP EVENTS
  // ============================================================================

  /// Create an event in a group
  Future<Map<String, dynamic>> createEvent(
    String groupId, {
    required String title,
    String? description,
    required DateTime startsAt,
    DateTime? endsAt,
    String? location,
    int? maxAttendees,
  }) async {
    try {
      final data = <String, dynamic>{
        'title': title,
        'starts_at': startsAt.toIso8601String(),
      };
      if (description != null) data['description'] = description;
      if (endsAt != null) data['ends_at'] = endsAt.toIso8601String();
      if (location != null) data['location'] = location;
      if (maxAttendees != null) data['max_attendees'] = maxAttendees;

      final response = await _dio.post(
        ApiEndpoints.groupEvents(groupId),
        data: data,
      );
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// Get events in a group
  Future<Map<String, dynamic>> getGroupEvents(
    String groupId, {
    int limit = 20,
    int offset = 0,
    bool? upcoming, // true for future events only
  }) async {
    try {
      final queryParams = <String, dynamic>{
        'limit': limit,
        'offset': offset,
      };
      if (upcoming == true) queryParams['upcoming'] = 'true';

      final response = await _dio.get(
        ApiEndpoints.groupEvents(groupId),
        queryParameters: queryParams,
      );
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// Get a specific event
  Future<Map<String, dynamic>> getEvent(
    String groupId,
    String eventId,
  ) async {
    try {
      final response = await _dio.get(
        ApiEndpoints.groupEvent(groupId, eventId),
      );
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// RSVP to an event
  Future<Map<String, dynamic>> rsvpEvent(
    String groupId,
    String eventId, {
    required String status, // 'going', 'maybe', 'not_going'
  }) async {
    try {
      final response = await _dio.post(
        ApiEndpoints.rsvpEvent(groupId, eventId),
        data: {'status': status},
      );
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// Delete an event (creator/admin only)
  Future<void> deleteEvent(String groupId, String eventId) async {
    try {
      await _dio.delete(ApiEndpoints.groupEvent(groupId, eventId));
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  // ============================================================================
  // CHAT
  // ============================================================================

  Future<Map<String, dynamic>> getMyChats({
    String? type,
    int limit = 20,
    int offset = 0,
  }) async {
    try {
      final queryParams = <String, dynamic>{
        'limit': limit,
        'offset': offset,
      };
      if (type != null) queryParams['type'] = type;

      final response = await _dio.get(
        ApiEndpoints.myChats,
        queryParameters: queryParams,
      );
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<Map<String, dynamic>> getChat({required String chatId}) async {
    try {
      final response = await _dio.get(ApiEndpoints.chat(chatId));
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// Get or create a direct chat with a user
  Future<Map<String, dynamic>> getOrCreateDirectChat(
      {required String userId}) async {
    try {
      final response = await _dio.post(ApiEndpoints.directChat(userId));
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<Map<String, dynamic>> getChatMessages({
    required String chatId,
    int limit = 50,
    String? before,
  }) async {
    try {
      final queryParams = <String, dynamic>{
        'limit': limit,
      };
      if (before != null) queryParams['before'] = before;

      final response = await _dio.get(
        ApiEndpoints.chatMessages(chatId),
        queryParameters: queryParams,
      );
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<Map<String, dynamic>> sendMessage({
    required String chatId,
    required String content,
    String type = 'text',
    String? replyToId,
  }) async {
    try {
      final data = <String, dynamic>{
        'content': content,
        'type': type,
      };
      if (replyToId != null) data['reply_to_id'] = replyToId;

      final response = await _dio.post(
        ApiEndpoints.sendMessage(chatId),
        data: data,
      );
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<Map<String, dynamic>> editMessage({
    required String chatId,
    required String messageId,
    required String content,
  }) async {
    try {
      final response = await _dio.put(
        ApiEndpoints.editMessage(chatId, messageId),
        data: {'content': content},
      );
      return response.data;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<void> deleteMessage({
    required String chatId,
    required String messageId,
    bool forEveryone = false,
  }) async {
    try {
      await _dio.delete(
        ApiEndpoints.deleteMessage(chatId, messageId),
        data: {'for_everyone': forEveryone},
      );
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<void> addReaction({
    required String chatId,
    required String messageId,
    required String emoji,
  }) async {
    try {
      await _dio.post(
        ApiEndpoints.addReaction(chatId, messageId),
        data: {'emoji': emoji},
      );
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<void> removeReaction({
    required String chatId,
    required String messageId,
  }) async {
    try {
      await _dio.delete(ApiEndpoints.removeReaction(chatId, messageId));
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<void> markChatAsRead({required String chatId}) async {
    try {
      await _dio.put(ApiEndpoints.markChatAsRead(chatId));
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<void> muteChat({
    required String chatId,
    int durationHours = 0,
  }) async {
    try {
      await _dio.put(
        ApiEndpoints.muteChat(chatId),
        data: {'duration_hours': durationHours},
      );
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<void> unmuteChat({required String chatId}) async {
    try {
      await _dio.put(ApiEndpoints.unmuteChat(chatId));
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<void> pinChat({required String chatId}) async {
    try {
      await _dio.put(ApiEndpoints.pinChat(chatId));
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<void> unpinChat({required String chatId}) async {
    try {
      await _dio.put(ApiEndpoints.unpinChat(chatId));
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  // ============================================================================
  // PINNED MESSAGES
  // ============================================================================

  /// Get pinned messages in a chat
  Future<List<Message>> getPinnedMessages(String chatId) async {
    try {
      final response = await _dio.get(ApiEndpoints.pinnedMessages(chatId));
      final messagesData = response.data['messages'] as List? ?? [];
      return messagesData.map((m) => MessageModel.fromJson(m)).toList();
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// Pin a message in a chat
  Future<void> pinMessage({
    required String chatId,
    required String messageId,
  }) async {
    try {
      await _dio.post(ApiEndpoints.pinMessage(chatId, messageId));
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// Unpin a message in a chat
  Future<void> unpinMessage({
    required String chatId,
    required String messageId,
  }) async {
    try {
      await _dio.delete(ApiEndpoints.unpinMessage(chatId, messageId));
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<void> deleteChat({required String chatId}) async {
    try {
      await _dio.delete(ApiEndpoints.deleteChat(chatId));
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  // Legacy method for backward compatibility
  Future<Map<String, dynamic>> markAsRead({
    required String chatId,
    required String messageId,
  }) async {
    await markChatAsRead(chatId: chatId);
    return {'success': true};
  }
}
