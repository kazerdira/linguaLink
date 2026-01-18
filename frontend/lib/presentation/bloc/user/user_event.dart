import 'package:equatable/equatable.dart';

abstract class UserEvent extends Equatable {
  const UserEvent();

  @override
  List<Object?> get props => [];
}

class SearchUsers extends UserEvent {
  final String query;
  final int limit;
  final int offset;

  const SearchUsers({
    required this.query,
    this.limit = 20,
    this.offset = 0,
  });

  @override
  List<Object> get props => [query, limit, offset];
}

class LoadUserProfile extends UserEvent {
  final String userId;

  const LoadUserProfile(this.userId);

  @override
  List<Object> get props => [userId];
}

class UpdateProfile extends UserEvent {
  final String? displayName;
  final String? bio;
  final String? nativeLanguage;
  final List<String>? learningLanguages;
  final Map<String, String>? fluencyLevels;
  final List<String>? interests;

  const UpdateProfile({
    this.displayName,
    this.bio,
    this.nativeLanguage,
    this.learningLanguages,
    this.fluencyLevels,
    this.interests,
  });

  @override
  List<Object?> get props => [
        displayName,
        bio,
        nativeLanguage,
        learningLanguages,
        fluencyLevels,
        interests,
      ];
}

class ResetUserSearch extends UserEvent {
  const ResetUserSearch();
}
