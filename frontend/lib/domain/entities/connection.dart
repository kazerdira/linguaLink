import 'package:equatable/equatable.dart';
import 'user.dart';

enum ConnectionStatus {
  pending,
  accepted,
  rejected,
  blocked;

  static ConnectionStatus fromString(String status) {
    switch (status) {
      case 'pending':
        return ConnectionStatus.pending;
      case 'accepted':
        return ConnectionStatus.accepted;
      case 'rejected':
        return ConnectionStatus.rejected;
      case 'blocked':
        return ConnectionStatus.blocked;
      default:
        return ConnectionStatus.pending;
    }
  }

  String toJson() => name;
}

/// Connection entity
class Connection extends Equatable {
  final String id;
  final String user1Id;
  final String user2Id;
  final ConnectionStatus status;
  final String? message; // Optional connection request message
  final DateTime createdAt;
  final DateTime? acceptedAt;
  final DateTime? rejectedAt;

  // The other user in the connection (populated from API)
  final User? otherUser;

  const Connection({
    required this.id,
    required this.user1Id,
    required this.user2Id,
    required this.status,
    this.message,
    required this.createdAt,
    this.acceptedAt,
    this.rejectedAt,
    this.otherUser,
  });

  Connection copyWith({
    String? id,
    String? user1Id,
    String? user2Id,
    ConnectionStatus? status,
    String? message,
    DateTime? createdAt,
    DateTime? acceptedAt,
    DateTime? rejectedAt,
    User? otherUser,
  }) {
    return Connection(
      id: id ?? this.id,
      user1Id: user1Id ?? this.user1Id,
      user2Id: user2Id ?? this.user2Id,
      status: status ?? this.status,
      message: message ?? this.message,
      createdAt: createdAt ?? this.createdAt,
      acceptedAt: acceptedAt ?? this.acceptedAt,
      rejectedAt: rejectedAt ?? this.rejectedAt,
      otherUser: otherUser ?? this.otherUser,
    );
  }

  bool get isPending => status == ConnectionStatus.pending;
  bool get isAccepted => status == ConnectionStatus.accepted;
  bool get isRejected => status == ConnectionStatus.rejected;
  bool get isBlocked => status == ConnectionStatus.blocked;

  @override
  List<Object?> get props => [
        id,
        user1Id,
        user2Id,
        status,
        message,
        createdAt,
        acceptedAt,
        rejectedAt,
      ];
}
