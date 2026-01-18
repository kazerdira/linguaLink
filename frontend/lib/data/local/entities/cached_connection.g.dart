// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'cached_connection.dart';

// **************************************************************************
// TypeAdapterGenerator
// **************************************************************************

class CachedConnectionAdapter extends TypeAdapter<CachedConnection> {
  @override
  final int typeId = 3;

  @override
  CachedConnection read(BinaryReader reader) {
    final numOfFields = reader.readByte();
    final fields = <int, dynamic>{
      for (int i = 0; i < numOfFields; i++) reader.readByte(): reader.read(),
    };
    return CachedConnection(
      id: fields[0] as String,
      user1Id: fields[1] as String,
      user2Id: fields[2] as String,
      status: fields[3] as String,
      message: fields[4] as String?,
      createdAt: fields[5] as DateTime,
      acceptedAt: fields[6] as DateTime?,
      rejectedAt: fields[7] as DateTime?,
      otherUserId: fields[8] as String,
      otherUserJson: fields[9] as String?,
      cachedAt: fields[10] as DateTime?,
    );
  }

  @override
  void write(BinaryWriter writer, CachedConnection obj) {
    writer
      ..writeByte(11)
      ..writeByte(0)
      ..write(obj.id)
      ..writeByte(1)
      ..write(obj.user1Id)
      ..writeByte(2)
      ..write(obj.user2Id)
      ..writeByte(3)
      ..write(obj.status)
      ..writeByte(4)
      ..write(obj.message)
      ..writeByte(5)
      ..write(obj.createdAt)
      ..writeByte(6)
      ..write(obj.acceptedAt)
      ..writeByte(7)
      ..write(obj.rejectedAt)
      ..writeByte(8)
      ..write(obj.otherUserId)
      ..writeByte(9)
      ..write(obj.otherUserJson)
      ..writeByte(10)
      ..write(obj.cachedAt);
  }

  @override
  int get hashCode => typeId.hashCode;

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is CachedConnectionAdapter &&
          runtimeType == other.runtimeType &&
          typeId == other.typeId;
}
