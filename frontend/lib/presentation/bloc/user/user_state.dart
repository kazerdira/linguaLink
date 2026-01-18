import 'package:equatable/equatable.dart';
import '../../../domain/entities/user.dart';

abstract class UserState extends Equatable {
  const UserState();

  @override
  List<Object?> get props => [];
}

class UserInitial extends UserState {}

class UserLoading extends UserState {}

class UsersSearchLoaded extends UserState {
  final List<User> users;
  final int total;
  final bool hasMore;

  const UsersSearchLoaded({
    required this.users,
    required this.total,
    this.hasMore = false,
  });

  @override
  List<Object> get props => [users, total, hasMore];
}

class UserProfileLoaded extends UserState {
  final User user;

  const UserProfileLoaded(this.user);

  @override
  List<Object> get props => [user];
}

class UserProfileUpdated extends UserState {
  final User updatedUser;

  const UserProfileUpdated(this.updatedUser);

  @override
  List<Object> get props => [updatedUser];
}

class UserError extends UserState {
  final String message;

  const UserError(this.message);

  @override
  List<Object> get props => [message];
}
