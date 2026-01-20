import 'package:equatable/equatable.dart';

class Poll extends Equatable {
  final String id;
  final String groupId;
  final String createdBy;
  final String creatorName;
  final String question;
  final List<PollOption> options;
  final bool allowMultipleAnswers;
  final bool isAnonymous;
  final String status;
  final int totalVotes;
  final List<int> userVotes;
  final DateTime? closesAt;
  final DateTime createdAt;

  const Poll({
    required this.id,
    required this.groupId,
    required this.createdBy,
    required this.creatorName,
    required this.question,
    required this.options,
    required this.allowMultipleAnswers,
    required this.isAnonymous,
    required this.status,
    required this.totalVotes,
    required this.userVotes,
    this.closesAt,
    required this.createdAt,
  });

  bool get isActive => status == 'active';
  bool get isClosed => status == 'closed';
  bool get isExpired => closesAt != null && DateTime.now().isAfter(closesAt!);
  bool get hasVoted => userVotes.isNotEmpty;

  @override
  List<Object?> get props => [
        id,
        groupId,
        createdBy,
        question,
        options,
        status,
        totalVotes,
        userVotes,
      ];
}

class PollOption extends Equatable {
  final int index;
  final String text;
  final int votes;
  final double percentage;

  const PollOption({
    required this.index,
    required this.text,
    required this.votes,
    required this.percentage,
  });

  @override
  List<Object?> get props => [index, text, votes, percentage];
}
