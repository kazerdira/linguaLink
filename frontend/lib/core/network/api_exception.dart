import 'package:dio/dio.dart';

class ApiException implements Exception {
  final String errorCode;
  final String message;
  final Map<String, dynamic>? details;
  final int? statusCode;

  ApiException({
    required this.errorCode,
    required this.message,
    this.details,
    this.statusCode,
  });

  factory ApiException.fromDioError(DioException error) {
    if (error.response != null) {
      final data = error.response!.data;
      if (data is Map<String, dynamic>) {
        return ApiException(
          errorCode: data['error'] ?? 'UNKNOWN_ERROR',
          message: data['message'] ?? 'An error occurred',
          details: data['details'],
          statusCode: error.response!.statusCode,
        );
      }
    }

    // Network errors
    switch (error.type) {
      case DioExceptionType.connectionTimeout:
      case DioExceptionType.sendTimeout:
      case DioExceptionType.receiveTimeout:
        return ApiException(
          errorCode: 'NETWORK_TIMEOUT',
          message:
              'Connection timed out. Please check your internet connection.',
        );
      case DioExceptionType.connectionError:
        return ApiException(
          errorCode: 'NETWORK_ERROR',
          message: 'Network error. Please check your internet connection.',
        );
      case DioExceptionType.cancel:
        return ApiException(
          errorCode: 'REQUEST_CANCELLED',
          message: 'Request was cancelled',
        );
      default:
        return ApiException(
          errorCode: 'UNKNOWN_ERROR',
          message: error.message ?? 'An unknown error occurred',
        );
    }
  }

  bool get isUnauthorized => statusCode == 401;
  bool get isForbidden => statusCode == 403;
  bool get isNotFound => statusCode == 404;
  bool get isConflict => statusCode == 409;
  bool get isRateLimited => statusCode == 429;
  bool get isServerError => statusCode != null && statusCode! >= 500;
  bool get isValidationError => errorCode == 'VALIDATION_ERROR';
  bool get isEmailNotVerified => errorCode == 'EMAIL_NOT_VERIFIED';
  bool get isNetworkError =>
      errorCode == 'NETWORK_ERROR' || errorCode == 'NETWORK_TIMEOUT';

  @override
  String toString() => message;

  String get userFriendlyMessage {
    switch (errorCode) {
      case 'INVALID_CREDENTIALS':
        return 'Invalid email or password';
      case 'EMAIL_NOT_VERIFIED':
        return 'Please verify your email before logging in';
      case 'EMAIL_TAKEN':
        return 'This email is already registered';
      case 'USERNAME_TAKEN':
        return 'This username is already taken';
      case 'WEAK_PASSWORD':
        return 'Password must be at least 8 characters with uppercase, lowercase, and number';
      case 'NOT_CONNECTED':
        return 'You need to connect with this user first';
      case 'BLOCKED':
        return 'This user is blocked';
      case 'RATE_LIMIT_EXCEEDED':
        return 'Too many requests. Please try again later';
      case 'NETWORK_ERROR':
      case 'NETWORK_TIMEOUT':
        return 'Network error. Please check your connection';
      default:
        return message;
    }
  }
}
