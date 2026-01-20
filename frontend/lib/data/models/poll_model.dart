import '../../domain/entities/poll.dart';

class PollModel extends Poll {
  const PollModel({
    required super.id,
    required super.groupId,
    required super.createdBy,
    required super.creatorName,
    required super.question,
    required super.options,
    required super.allowMultipleAnswers,
    required super.isAnonymous,
    required super.status,
    required super.totalVotes,
    required super.userVotes,
    super.closesAt,
    required super.createdAt,
  });

  factory PollModel.fromJson(Map<String, dynamic> json) {
    final optionsList = (json['options'] as List? ?? [])
        .map((o) => PollOptionModel.fromJson(o))
        .toList();

    final userVotesList =
        (json['user_votes'] as List? ?? []).map((v) => v as int).toList();

    return PollModel(
      id: json['id'] as String,
      groupId: json['group_id'] as String,
      createdBy: json['created_by'] as String,
      creatorName: json['creator_name'] as String? ?? '',
      question: json['question'] as String,
      options: optionsList,
      allowMultipleAnswers: json['allow_multiple_answers'] as bool? ?? false,
      isAnonymous: json['is_anonymous'] as bool? ?? false,
      status: json['status'] as String? ?? 'active',
      totalVotes: json['total_votes'] as int? ?? 0,
      userVotes: userVotesList,
      closesAt: json['closes_at'] != null
          ? DateTime.parse(json['closes_at'] as String)
          : null,
      createdAt: json['created_at'] != null
          ? DateTime.parse(json['created_at'] as String)
          : DateTime.now(),
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'id': id,
      'group_id': groupId,
      'created_by': createdBy,
      'creator_name': creatorName,
      'question': question,
      'options': options.map((o) => (o as PollOptionModel).toJson()).toList(),
      'allow_multiple_answers': allowMultipleAnswers,
      'is_anonymous': isAnonymous,
      'status': status,
      'total_votes': totalVotes,
      'user_votes': userVotes,
      'closes_at': closesAt?.toIso8601String(),
      'created_at': createdAt.toIso8601String(),
    };
  }
}

class PollOptionModel extends PollOption {
  const PollOptionModel({
    required super.index,
    required super.text,
    required super.votes,
    required super.percentage,
  });

  factory PollOptionModel.fromJson(Map<String, dynamic> json) {
    return PollOptionModel(
      index: json['index'] as int,
      text: json['text'] as String,
      votes: json['votes'] as int? ?? 0,
      percentage: (json['percentage'] as num?)?.toDouble() ?? 0.0,
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'index': index,
      'text': text,
      'votes': votes,
      'percentage': percentage,
    };
  }
}
