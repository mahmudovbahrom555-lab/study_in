import '../../domain/entities/user.dart';

class UserDto {
  const UserDto({
    required this.id,
    required this.phone,
    this.email = '',
    required this.name,
    this.role,
    this.avatarUrl,
    this.avatarPreset,
    this.username,
    this.isChild = false,
    required this.language,
    required this.isActive,
  });

  factory UserDto.fromJson(Map<String, dynamic> json) {
    return UserDto(
      id: json['id'] as String,
      phone: (json['phone'] as String?) ?? '',
      email: (json['email'] as String?) ?? '',
      name: (json['name'] as String?) ?? '',
      role: json['role'] as String?,
      avatarUrl: json['avatar_url'] as String?,
      avatarPreset: json['avatar_preset'] as String?,
      username: json['username'] as String?,
      isChild: (json['is_child'] as bool?) ?? false,
      language: (json['language'] as String?) ?? 'uz',
      isActive: (json['is_active'] as bool?) ?? true,
    );
  }

  factory UserDto.fromEntity(User u) => UserDto(
    id: u.id,
    phone: u.phone,
    email: u.email,
    name: u.name,
    role: u.role,
    avatarUrl: u.avatarUrl,
    avatarPreset: u.avatarPreset,
    username: u.username,
    isChild: u.isChild,
    language: u.language,
    isActive: u.isActive,
  );

  final String id;
  final String phone;
  final String email;
  final String name;
  final String? role;
  final String? avatarUrl;
  final String? avatarPreset;
  final String? username;
  final bool isChild;
  final String language;
  final bool isActive;

  Map<String, dynamic> toJson() => {
    'id': id,
    'phone': phone,
    'email': email,
    'name': name,
    'role': role,
    'avatar_url': avatarUrl,
    'avatar_preset': avatarPreset,
    'username': username,
    'is_child': isChild,
    'language': language,
    'is_active': isActive,
  };

  User toEntity() => User(
    id: id,
    phone: phone,
    email: email,
    name: name,
    role: role,
    avatarUrl: avatarUrl,
    avatarPreset: avatarPreset,
    username: username,
    isChild: isChild,
    language: language,
    isActive: isActive,
  );
}

class AuthResponseDto {
  const AuthResponseDto({
    required this.accessToken,
    required this.refreshToken,
    required this.user,
    required this.isNewUser,
  });

  factory AuthResponseDto.fromJson(Map<String, dynamic> json) {
    return AuthResponseDto(
      accessToken: json['access_token'] as String,
      refreshToken: json['refresh_token'] as String,
      user: UserDto.fromJson(json['user'] as Map<String, dynamic>),
      isNewUser: (json['is_new_user'] as bool?) ?? false,
    );
  }

  final String accessToken;
  final String refreshToken;
  final UserDto user;
  final bool isNewUser;
}
