// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'cached_user.dart';

// **************************************************************************
// TypeAdapterGenerator
// **************************************************************************

class CachedUserAdapter extends TypeAdapter<CachedUser> {
  @override
  final int typeId = 2;

  @override
  CachedUser read(BinaryReader reader) {
    final numOfFields = reader.readByte();
    final fields = <int, dynamic>{
      for (int i = 0; i < numOfFields; i++) reader.readByte(): reader.read(),
    };
    return CachedUser(
      id: fields[0] as String,
      username: fields[1] as String,
      email: fields[2] as String,
      displayName: fields[3] as String,
      bio: fields[4] as String?,
      profilePictureUrl: fields[5] as String?,
      nativeLanguage: fields[6] as String?,
      learningLanguagesJson: fields[7] as String?,
      fluencyLevelsJson: fields[8] as String?,
      interestsJson: fields[9] as String?,
      emailVerified: fields[10] as bool,
      ageVerified: fields[11] as bool,
      phoneVerified: fields[12] as bool,
      profileCompletion: fields[13] as int,
      createdAt: fields[14] as DateTime,
      isOnline: fields[15] as bool,
      notificationPrefsJson: fields[16] as String?,
      privacySettingsJson: fields[17] as String?,
      connectionStatus: fields[18] as String?,
      chatId: fields[19] as String?,
      cachedAt: fields[20] as DateTime?,
      isCurrentUser: fields[21] as bool,
    );
  }

  @override
  void write(BinaryWriter writer, CachedUser obj) {
    writer
      ..writeByte(22)
      ..writeByte(0)
      ..write(obj.id)
      ..writeByte(1)
      ..write(obj.username)
      ..writeByte(2)
      ..write(obj.email)
      ..writeByte(3)
      ..write(obj.displayName)
      ..writeByte(4)
      ..write(obj.bio)
      ..writeByte(5)
      ..write(obj.profilePictureUrl)
      ..writeByte(6)
      ..write(obj.nativeLanguage)
      ..writeByte(7)
      ..write(obj.learningLanguagesJson)
      ..writeByte(8)
      ..write(obj.fluencyLevelsJson)
      ..writeByte(9)
      ..write(obj.interestsJson)
      ..writeByte(10)
      ..write(obj.emailVerified)
      ..writeByte(11)
      ..write(obj.ageVerified)
      ..writeByte(12)
      ..write(obj.phoneVerified)
      ..writeByte(13)
      ..write(obj.profileCompletion)
      ..writeByte(14)
      ..write(obj.createdAt)
      ..writeByte(15)
      ..write(obj.isOnline)
      ..writeByte(16)
      ..write(obj.notificationPrefsJson)
      ..writeByte(17)
      ..write(obj.privacySettingsJson)
      ..writeByte(18)
      ..write(obj.connectionStatus)
      ..writeByte(19)
      ..write(obj.chatId)
      ..writeByte(20)
      ..write(obj.cachedAt)
      ..writeByte(21)
      ..write(obj.isCurrentUser);
  }

  @override
  int get hashCode => typeId.hashCode;

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is CachedUserAdapter &&
          runtimeType == other.runtimeType &&
          typeId == other.typeId;
}
