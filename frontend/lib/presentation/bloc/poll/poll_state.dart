import 'package:equatable/equatable.dart';
import '../../../domain/entities/poll.dart';

abstract class PollState extends Equatable {
  const PollState();

  @override
  List<Object?> get props => [];
}

/// Initial state
class PollInitial extends PollState {}

/// Loading polls
class PollsLoading extends PollState {}

/// Polls loaded successfully
class PollsLoaded extends PollState {
  final List<Poll> polls;
  final int total;
  final bool hasMore;
  final String groupId;

  const PollsLoaded({
    required this.polls,
    required this.total,
    required this.groupId,
    this.hasMore = false,
  });

  @override
  List<Object?> get props => [polls, total, hasMore, groupId];

  PollsLoaded copyWith({
    List<Poll>? polls,
    int? total,
    bool? hasMore,
    String? groupId,
  }) {
    return PollsLoaded(
      polls: polls ?? this.polls,
      total: total ?? this.total,
      hasMore: hasMore ?? this.hasMore,
      groupId: groupId ?? this.groupId,
    );
  }
}

/// Creating a poll
class PollCreating extends PollState {}

/// Poll created successfully
class PollCreated extends PollState {
  final Poll poll;

  const PollCreated(this.poll);

  @override
  List<Object?> get props => [poll];
}

/// Voting on a poll
class PollVoting extends PollState {
  final String pollId;

  const PollVoting(this.pollId);

  @override
  List<Object?> get props => [pollId];
}

/// Vote submitted successfully
class PollVoted extends PollState {
  final Poll poll;

  const PollVoted(this.poll);

  @override
  List<Object?> get props => [poll];
}

/// Closing a poll
class PollClosing extends PollState {
  final String pollId;

  const PollClosing(this.pollId);

  @override
  List<Object?> get props => [pollId];
}

/// Poll closed successfully
class PollClosed extends PollState {
  final Poll poll;

  const PollClosed(this.poll);

  @override
  List<Object?> get props => [poll];
}

/// Error state
class PollError extends PollState {
  final String message;
  final PollState? previousState;

  const PollError(this.message, {this.previousState});

  @override
  List<Object?> get props => [message, previousState];
}
