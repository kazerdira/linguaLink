import 'package:equatable/equatable.dart';

abstract class PollEvent extends Equatable {
  const PollEvent();

  @override
  List<Object?> get props => [];
}

/// Load polls for a group
class LoadPolls extends PollEvent {
  final String groupId;
  final int limit;
  final int offset;
  final String? status; // 'active', 'closed', or null for all

  const LoadPolls({
    required this.groupId,
    this.limit = 20,
    this.offset = 0,
    this.status,
  });

  @override
  List<Object?> get props => [groupId, limit, offset, status];
}

/// Load more polls (pagination)
class LoadMorePolls extends PollEvent {
  final String groupId;

  const LoadMorePolls({required this.groupId});

  @override
  List<Object?> get props => [groupId];
}

/// Create a new poll
class CreatePoll extends PollEvent {
  final String groupId;
  final String question;
  final List<String> options;
  final bool allowMultipleAnswers;
  final bool isAnonymous;
  final DateTime? closesAt;

  const CreatePoll({
    required this.groupId,
    required this.question,
    required this.options,
    this.allowMultipleAnswers = false,
    this.isAnonymous = false,
    this.closesAt,
  });

  @override
  List<Object?> get props => [
        groupId,
        question,
        options,
        allowMultipleAnswers,
        isAnonymous,
        closesAt,
      ];
}

/// Vote on a poll
class VoteOnPoll extends PollEvent {
  final String groupId;
  final String pollId;
  final List<int> optionIndices;

  const VoteOnPoll({
    required this.groupId,
    required this.pollId,
    required this.optionIndices,
  });

  @override
  List<Object?> get props => [groupId, pollId, optionIndices];
}

/// Close a poll
class ClosePoll extends PollEvent {
  final String groupId;
  final String pollId;

  const ClosePoll({
    required this.groupId,
    required this.pollId,
  });

  @override
  List<Object?> get props => [groupId, pollId];
}

/// Refresh polls
class RefreshPolls extends PollEvent {
  final String groupId;

  const RefreshPolls({required this.groupId});

  @override
  List<Object?> get props => [groupId];
}
