import 'package:flutter_bloc/flutter_bloc.dart';
import '../../../core/network/api_client.dart';
import '../../../data/models/poll_model.dart';
import '../../../domain/entities/poll.dart';
import 'poll_event.dart';
import 'poll_state.dart';

class PollBloc extends Bloc<PollEvent, PollState> {
  final ApiClient _apiClient;

  // Cache data
  List<Poll> _cachedPolls = [];
  String? _currentGroupId;
  int _currentOffset = 0;
  static const int _pageSize = 20;

  PollBloc({required ApiClient apiClient})
      : _apiClient = apiClient,
        super(PollInitial()) {
    on<LoadPolls>(_onLoadPolls);
    on<LoadMorePolls>(_onLoadMorePolls);
    on<CreatePoll>(_onCreatePoll);
    on<VoteOnPoll>(_onVoteOnPoll);
    on<ClosePoll>(_onClosePoll);
    on<RefreshPolls>(_onRefreshPolls);
  }

  List<Poll> get cachedPolls => _cachedPolls;

  Future<void> _onLoadPolls(
    LoadPolls event,
    Emitter<PollState> emit,
  ) async {
    try {
      emit(PollsLoading());

      _currentGroupId = event.groupId;
      _currentOffset = 0;

      final response = await _apiClient.getGroupPolls(
        event.groupId,
        limit: event.limit,
        offset: event.offset,
        status: event.status,
      );

      final pollsJson = response['polls'] as List<dynamic>? ?? [];
      final polls = pollsJson
          .map((json) => PollModel.fromJson(json as Map<String, dynamic>))
          .toList();

      _cachedPolls = polls;
      _currentOffset = polls.length;

      final total = response['total'] as int? ?? polls.length;
      final hasMore = polls.length >= event.limit;

      emit(PollsLoaded(
        polls: polls,
        total: total,
        groupId: event.groupId,
        hasMore: hasMore,
      ));
    } catch (e) {
      emit(PollError(e.toString()));
    }
  }

  Future<void> _onLoadMorePolls(
    LoadMorePolls event,
    Emitter<PollState> emit,
  ) async {
    if (state is! PollsLoaded) return;
    final currentState = state as PollsLoaded;

    if (!currentState.hasMore) return;

    try {
      final response = await _apiClient.getGroupPolls(
        event.groupId,
        limit: _pageSize,
        offset: _currentOffset,
      );

      final pollsJson = response['polls'] as List<dynamic>? ?? [];
      final newPolls = pollsJson
          .map((json) => PollModel.fromJson(json as Map<String, dynamic>))
          .toList();

      _cachedPolls = [..._cachedPolls, ...newPolls];
      _currentOffset += newPolls.length;

      final total = response['total'] as int? ?? _cachedPolls.length;
      final hasMore = newPolls.length >= _pageSize;

      emit(currentState.copyWith(
        polls: _cachedPolls,
        total: total,
        hasMore: hasMore,
      ));
    } catch (e) {
      emit(PollError(e.toString(), previousState: currentState));
    }
  }

  Future<void> _onCreatePoll(
    CreatePoll event,
    Emitter<PollState> emit,
  ) async {
    final previousState = state;

    try {
      emit(PollCreating());

      final response = await _apiClient.createPoll(
        event.groupId,
        question: event.question,
        options: event.options,
        allowMultipleAnswers: event.allowMultipleAnswers,
        isAnonymous: event.isAnonymous,
        closesAt: event.closesAt,
      );

      final pollJson = response['poll'] as Map<String, dynamic>? ?? response;
      final poll = PollModel.fromJson(pollJson);

      // Add to cache at the beginning
      _cachedPolls = [poll, ..._cachedPolls];

      emit(PollCreated(poll));

      // Restore to loaded state with updated polls
      if (previousState is PollsLoaded) {
        emit(previousState.copyWith(polls: _cachedPolls));
      } else if (_currentGroupId != null) {
        emit(PollsLoaded(
          polls: _cachedPolls,
          total: _cachedPolls.length,
          groupId: _currentGroupId!,
          hasMore: false,
        ));
      }
    } catch (e) {
      emit(PollError(e.toString(), previousState: previousState));
    }
  }

  Future<void> _onVoteOnPoll(
    VoteOnPoll event,
    Emitter<PollState> emit,
  ) async {
    final previousState = state;

    try {
      emit(PollVoting(event.pollId));

      final response = await _apiClient.votePoll(
        event.groupId,
        event.pollId,
        optionIndices: event.optionIndices,
      );

      final pollJson = response['poll'] as Map<String, dynamic>? ?? response;
      final updatedPoll = PollModel.fromJson(pollJson);

      // Update cache
      _cachedPolls = _cachedPolls.map((p) {
        if (p.id == event.pollId) {
          return updatedPoll;
        }
        return p;
      }).toList();

      emit(PollVoted(updatedPoll));

      // Restore to loaded state
      if (previousState is PollsLoaded) {
        emit(previousState.copyWith(polls: _cachedPolls));
      }
    } catch (e) {
      emit(PollError(e.toString(), previousState: previousState));
    }
  }

  Future<void> _onClosePoll(
    ClosePoll event,
    Emitter<PollState> emit,
  ) async {
    final previousState = state;

    try {
      emit(PollClosing(event.pollId));

      final response = await _apiClient.closePoll(
        event.groupId,
        event.pollId,
      );

      final pollJson = response['poll'] as Map<String, dynamic>? ?? response;
      final updatedPoll = PollModel.fromJson(pollJson);

      // Update cache
      _cachedPolls = _cachedPolls.map((p) {
        if (p.id == event.pollId) {
          return updatedPoll;
        }
        return p;
      }).toList();

      emit(PollClosed(updatedPoll));

      // Restore to loaded state
      if (previousState is PollsLoaded) {
        emit(previousState.copyWith(polls: _cachedPolls));
      }
    } catch (e) {
      emit(PollError(e.toString(), previousState: previousState));
    }
  }

  Future<void> _onRefreshPolls(
    RefreshPolls event,
    Emitter<PollState> emit,
  ) async {
    add(LoadPolls(groupId: event.groupId));
  }
}
