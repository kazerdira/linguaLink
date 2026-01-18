import 'package:flutter_bloc/flutter_bloc.dart';
import '../../../data/repositories/user_repository.dart';
import 'user_event.dart';
import 'user_state.dart';

class UserBloc extends Bloc<UserEvent, UserState> {
  final UserRepository _repository;

  UserBloc({required UserRepository repository})
      : _repository = repository,
        super(UserInitial()) {
    on<SearchUsers>(_onSearchUsers);
    on<LoadUserProfile>(_onLoadUserProfile);
    on<UpdateProfile>(_onUpdateProfile);
    on<ResetUserSearch>(_onResetUserSearch);
  }

  void _onResetUserSearch(
    ResetUserSearch event,
    Emitter<UserState> emit,
  ) {
    emit(UserInitial());
  }

  Future<void> _onSearchUsers(
    SearchUsers event,
    Emitter<UserState> emit,
  ) async {
    try {
      emit(UserLoading());

      final users = await _repository.searchUsers(
        event.query,
        limit: event.limit,
        offset: event.offset,
      );

      final total = users.length;
      final hasMore = users.length >= event.limit;

      emit(UsersSearchLoaded(
        users: users,
        total: total,
        hasMore: hasMore,
      ));
    } catch (e) {
      emit(UserError(e.toString()));
    }
  }

  Future<void> _onLoadUserProfile(
    LoadUserProfile event,
    Emitter<UserState> emit,
  ) async {
    try {
      emit(UserLoading());

      final user = await _repository.getProfile(event.userId);

      emit(UserProfileLoaded(user));
    } catch (e) {
      emit(UserError(e.toString()));
    }
  }

  Future<void> _onUpdateProfile(
    UpdateProfile event,
    Emitter<UserState> emit,
  ) async {
    try {
      emit(UserLoading());

      final updatedUser = await _repository.updateProfile(
        displayName: event.displayName,
        bio: event.bio,
        nativeLanguage: event.nativeLanguage,
        learningLanguages: event.learningLanguages,
        fluencyLevels: event.fluencyLevels,
        interests: event.interests,
      );

      emit(UserProfileUpdated(updatedUser));
    } catch (e) {
      emit(UserError(e.toString()));
    }
  }
}
