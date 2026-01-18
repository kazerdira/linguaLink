// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'cached_chat.dart';

// **************************************************************************
// TypeAdapterGenerator
// **************************************************************************

class CachedChatAdapter extends TypeAdapter<CachedChat> {
  @override
  final int typeId = 1;

  @override
  CachedChat read(BinaryReader reader) {
    final numOfFields = reader.readByte();
    final fields = <int, dynamic>{
      for (int i = 0; i < numOfFields; i++) reader.readByte(): reader.read(),
    };
    return CachedChat(
      id: fields[0] as String,
      type: fields[1] as String,
      name: fields[2] as String?,
      avatarUrl: fields[3] as String?,
      lastMessage: fields[4] as String?,
      lastMessageAt: fields[5] as DateTime?,
      lastMessageIsEdited: fields[14] as bool,
      unreadCount: fields[6] as int,
      isMuted: fields[7] as bool,
      isPinned: fields[8] as bool,
      otherUserId: fields[9] as String?,
      otherUserOnline: fields[10] as bool,
      createdAt: fields[11] as DateTime?,
      cachedAt: fields[12] as DateTime?,
      otherUserName: fields[13] as String?,
      isBlocked: fields[15] as bool,
      blockedByMe: fields[16] as bool,
    );
  }

  @override
  void write(BinaryWriter writer, CachedChat obj) {
    writer
      ..writeByte(17)
      ..writeByte(0)
      ..write(obj.id)
      ..writeByte(1)
      ..write(obj.type)
      ..writeByte(2)
      ..write(obj.name)
      ..writeByte(3)
      ..write(obj.avatarUrl)
      ..writeByte(4)
      ..write(obj.lastMessage)
      ..writeByte(5)
      ..write(obj.lastMessageAt)
      ..writeByte(6)
      ..write(obj.unreadCount)
      ..writeByte(7)
      ..write(obj.isMuted)
      ..writeByte(8)
      ..write(obj.isPinned)
      ..writeByte(9)
      ..write(obj.otherUserId)
      ..writeByte(10)
      ..write(obj.otherUserOnline)
      ..writeByte(11)
      ..write(obj.createdAt)
      ..writeByte(12)
      ..write(obj.cachedAt)
      ..writeByte(13)
      ..write(obj.otherUserName)
      ..writeByte(14)
      ..write(obj.lastMessageIsEdited)
      ..writeByte(15)
      ..write(obj.isBlocked)
      ..writeByte(16)
      ..write(obj.blockedByMe);
  }

  @override
  int get hashCode => typeId.hashCode;

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is CachedChatAdapter &&
          runtimeType == other.runtimeType &&
          typeId == other.typeId;
}
