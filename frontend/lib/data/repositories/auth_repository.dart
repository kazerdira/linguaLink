import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:uuid/uuid.dart';
import '../../core/network/api_client.dart';
import '../../domain/entities/user.dart';
import '../../domain/repositories/i_auth_repository.dart';
import '../models/user_model.dart';

class AuthRepository implements IAuthRepository {
  final ApiClient _apiClient;
  final FlutterSecureStorage _storage = const FlutterSecureStorage();
  final Uuid _uuid = const Uuid();

  AuthRepository({ApiClient? apiClient})
      : _apiClient = apiClient ?? ApiClient();

  @override
  Future<User> login(String email, String password) async {
    final deviceId = await _getOrCreateDeviceId();
    try {
      final data = await _apiClient.login(
        email: email,
        password: password,
        deviceId: deviceId,
        deviceType: 'android', // Backend expects: android, ios, or web
      );

      // Backend returns: {user: {...}, tokens: {access_token, refresh_token}}
      final tokens = data['tokens'] as Map<String, dynamic>;
      await _saveTokens(tokens['access_token'], tokens['refresh_token']);
      return UserModel.fromJson(data['user']);
    } catch (e) {
      print('📛 Login error in repository: $e');
      print('📛 Error type: ${e.runtimeType}');
      rethrow;
    }
  }

  @override
  Future<User> register(String username, String email, String password) async {
    final data = await _apiClient.register(
      username: username,
      email: email,
      password: password,
    );
    print('📦 Register response data: $data');

    // Backend returns user_id, not full user object
    // Create a minimal user object for the unverified state
    return UserModel(
      id: data['user_id'] ?? '',
      username: username,
      email: email,
      displayName: username,
      bio: '',
      profilePictureUrl: '',
      emailVerified: false,
      ageVerified: false,
      phoneVerified: false,
      profileCompletion: 0,
      createdAt: DateTime.now(),
      learningLanguages: const [],
      fluencyLevels: const {},
      interests: const [],
      isOnline: false,
    );
  }

  @override
  Future<void> logout() async {
    try {
      final deviceId = await _storage.read(key: 'device_id');
      await _apiClient.logout(deviceId: deviceId ?? '');
    } catch (_) {
      // API call failed, but continue with local cleanup
    }
    // Only clear auth-related tokens, not all storage
    await _storage.delete(key: 'access_token');
    await _storage.delete(key: 'refresh_token');
    await _storage.delete(key: 'device_id');
  }

  @override
  Future<User> getCurrentUser() async {
    final token = await _storage.read(key: 'access_token');
    if (token == null) throw Exception('Not authenticated');

    final data = await _apiClient.getMyProfile();
    return UserModel.fromJson(data);
  }

  @override
  Future<void> refreshToken() async {
    // Token refresh is handled automatically by ApiClient interceptor
  }

  @override
  Future<void> requestPasswordReset(String email) async {
    // Not implemented in backend yet
    throw UnimplementedError('Password reset not implemented');
  }

  @override
  Future<void> confirmPasswordReset(String token, String newPassword) async {
    // Not implemented in backend yet
    throw UnimplementedError('Password reset not implemented');
  }

  Future<String> _getOrCreateDeviceId() async {
    String? deviceId = await _storage.read(key: 'device_id');
    if (deviceId == null) {
      deviceId = _uuid.v4();
      await _storage.write(key: 'device_id', value: deviceId);
    }
    return deviceId;
  }

  Future<void> _saveTokens(String accessToken, String refreshToken) async {
    await _storage.write(key: 'access_token', value: accessToken);
    await _storage.write(key: 'refresh_token', value: refreshToken);
  }
}
