// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'cached_message.dart';

// **************************************************************************
// TypeAdapterGenerator
// **************************************************************************

class CachedMessageAdapter extends TypeAdapter<CachedMessage> {
  @override
  final int typeId = 0;

  @override
  CachedMessage read(BinaryReader reader) {
    final numOfFields = reader.readByte();
    final fields = <int, dynamic>{
      for (int i = 0; i < numOfFields; i++) reader.readByte(): reader.read(),
    };
    return CachedMessage(
      id: fields[0] as String,
      chatId: fields[1] as String,
      senderId: fields[2] as String,
      type: fields[3] as String,
      content: fields[4] as String,
      status: fields[5] as String,
      createdAt: fields[6] as DateTime,
      editedAt: fields[7] as DateTime?,
      editCount: fields[8] as int,
      isForwarded: fields[9] as bool,
      replyToJson: fields[10] as String?,
      reactionsJson: fields[11] as String?,
      metadataJson: fields[12] as String?,
      cachedAt: fields[13] as DateTime?,
      isPendingSend: fields[14] as bool,
      localId: fields[15] as String?,
    );
  }

  @override
  void write(BinaryWriter writer, CachedMessage obj) {
    writer
      ..writeByte(16)
      ..writeByte(0)
      ..write(obj.id)
      ..writeByte(1)
      ..write(obj.chatId)
      ..writeByte(2)
      ..write(obj.senderId)
      ..writeByte(3)
      ..write(obj.type)
      ..writeByte(4)
      ..write(obj.content)
      ..writeByte(5)
      ..write(obj.status)
      ..writeByte(6)
      ..write(obj.createdAt)
      ..writeByte(7)
      ..write(obj.editedAt)
      ..writeByte(8)
      ..write(obj.editCount)
      ..writeByte(9)
      ..write(obj.isForwarded)
      ..writeByte(10)
      ..write(obj.replyToJson)
      ..writeByte(11)
      ..write(obj.reactionsJson)
      ..writeByte(12)
      ..write(obj.metadataJson)
      ..writeByte(13)
      ..write(obj.cachedAt)
      ..writeByte(14)
      ..write(obj.isPendingSend)
      ..writeByte(15)
      ..write(obj.localId);
  }

  @override
  int get hashCode => typeId.hashCode;

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is CachedMessageAdapter &&
          runtimeType == other.runtimeType &&
          typeId == other.typeId;
}
