import 'package:dio/dio.dart';
import 'package:riverpod_annotation/riverpod_annotation.dart';
import 'api_client.dart';

part 'providers.g.dart';

const apiBase = String.fromEnvironment('API_BASE', defaultValue: 'http://10.0.2.2:8080');

// Very basic token storage for MVP. In production, use flutter_secure_storage.
String? _cachedAccessToken;

void setAccessToken(String token) {
  _cachedAccessToken = token;
}

@riverpod
Dio dio(Ref ref) {
  final dio = Dio(BaseOptions(baseUrl: '$apiBase/v1'));
  // Add interceptor to append Bearer token if available
  dio.interceptors.add(InterceptorsWrapper(
    onRequest: (options, handler) {
      if (_cachedAccessToken != null) {
        options.headers['Authorization'] = 'Bearer $_cachedAccessToken';
      }
      return handler.next(options);
    },
  ));
  return dio;
}

@riverpod
ApiClient apiClient(Ref ref) {
  return ApiClient(ref.watch(dioProvider));
}

@riverpod
Future<dynamic> customer(Ref ref) async {
  if (_cachedAccessToken == null) return null;
  return ref.watch(apiClientProvider).getMe('');
}

@riverpod
Future<List<dynamic>> tiers(Ref ref) async {
  final res = await ref.watch(apiClientProvider).getTiers();
  return res as List<dynamic>;
}

@riverpod
Future<dynamic> qrToken(Ref ref) async {
  if (_cachedAccessToken == null) return null;
  return ref.watch(apiClientProvider).getQr('');
}

@riverpod
Future<List<dynamic>> coupons(Ref ref) async {
  if (_cachedAccessToken == null) return [];
  final res = await ref.watch(apiClientProvider).getCoupons('');
  return res as List<dynamic>;
}
