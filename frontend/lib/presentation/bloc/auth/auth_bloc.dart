import 'package:flutter_bloc/flutter_bloc.dart';
import '../../../core/network/api_exception.dart';
import '../../../data/services/sync_service.dart';
import '../../../domain/repositories/i_auth_repository.dart';
import 'auth_event.dart';
import 'auth_state.dart';

class AuthBloc extends Bloc<AuthEvent, AuthState> {
  final IAuthRepository _authRepository;
  final SyncService? _syncService;

  AuthBloc({
    required IAuthRepository authRepository,
    SyncService? syncService,
  })  : _authRepository = authRepository,
        _syncService = syncService,
        super(const AuthState.unknown()) {
    on<AuthCheckRequested>(_onAuthCheckRequested);
    on<AuthRefreshProfile>(_onAuthRefreshProfile);
    on<AuthUpdateUser>(_onAuthUpdateUser);
    on<AuthLoginRequested>(_onAuthLoginRequested);
    on<AuthRegisterRequested>(_onAuthRegisterRequested);
    on<AuthLogoutRequested>(_onAuthLogoutRequested);
  }

  Future<void> _onAuthCheckRequested(
    AuthCheckRequested event,
    Emitter<AuthState> emit,
  ) async {
    try {
      final user = await _authRepository.getCurrentUser();
      emit(AuthState.authenticated(user));
    } catch (_) {
      emit(const AuthState.unauthenticated());
    }
  }

  Future<void> _onAuthRefreshProfile(
    AuthRefreshProfile event,
    Emitter<AuthState> emit,
  ) async {
    try {
      final user = await _authRepository.getCurrentUser();
      emit(AuthState.authenticated(user));
    } catch (e) {
      // Keep existing state on refresh failure
      print('❌ Failed to refresh profile: $e');
    }
  }

  void _onAuthUpdateUser(
    AuthUpdateUser event,
    Emitter<AuthState> emit,
  ) {
    emit(AuthState.authenticated(event.user));
  }

  Future<void> _onAuthLoginRequested(
    AuthLoginRequested event,
    Emitter<AuthState> emit,
  ) async {
    emit(const AuthState.loading());
    try {
      final user = await _authRepository.login(event.email, event.password);
      emit(AuthState.authenticated(user));
    } catch (e) {
      print('🔥 Login error in BLoC: $e');
      if (e is ApiException) {
        print('🔥 Error code: ${e.errorCode}');
        print('🔥 Error message: ${e.message}');
        print('🔥 Status code: ${e.statusCode}');
        // Pass the ApiException directly so we can check error code in UI
        emit(AuthState.error('${e.errorCode}|${e.message}'));
      } else {
        emit(AuthState.error(e.toString()));
      }
    }
  }

  Future<void> _onAuthRegisterRequested(
    AuthRegisterRequested event,
    Emitter<AuthState> emit,
  ) async {
    emit(const AuthState.loading());
    try {
      final user = await _authRepository.register(
        event.username,
        event.email,
        event.password,
      );
      emit(AuthState.registrationComplete(user));
    } catch (e) {
      emit(AuthState.error(e.toString()));
    }
  }

  Future<void> _onAuthLogoutRequested(
    AuthLogoutRequested event,
    Emitter<AuthState> emit,
  ) async {
    await _authRepository.logout();
    // Clear all cached data to prevent next user from seeing previous user's data
    await _syncService?.clearAllCaches();
    emit(const AuthState.unauthenticated());
  }
}
