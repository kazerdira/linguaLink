class ConnectionRequest {
  final String id;
  final String senderId;
  final String receiverId;
  final String? message;
  final String? languageFocus;
  final String status;
  final DateTime createdAt;
  final DateTime? expiresAt;
  final String? senderName;
  final String? senderAvatar;

  const ConnectionRequest({
    required this.id,
    required this.senderId,
    required this.receiverId,
    this.message,
    this.languageFocus,
    required this.status,
    required this.createdAt,
    this.expiresAt,
    this.senderName,
    this.senderAvatar,
  });

  bool get isPending => status == 'pending';
}
