import '../entities/user.dart';

abstract class IAuthRepository {
  Future<User> login(String email, String password);
  Future<User> register(String username, String email, String password);
  Future<void> logout();
  Future<User> getCurrentUser();
  Future<void> refreshToken();
  Future<void> requestPasswordReset(String email);
  Future<void> confirmPasswordReset(String token, String newPassword);
}
