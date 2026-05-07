import 'package:flutter_test/flutter_test.dart';
import 'package:dio/dio.dart';
import 'package:http_mock_adapter/http_mock_adapter.dart';
import 'package:mobile/core/network/api_client.dart';

void main() {
  group('ApiClient - updateProfile', () {
    late Dio dio;
    late DioAdapter dioAdapter;
    late ApiClient apiClient;

    setUp(() {
      dio = Dio(BaseOptions(baseUrl: 'http://test-api.com/v1'));
      dioAdapter = DioAdapter(dio: dio);
      apiClient = ApiClient(dio, baseUrl: 'http://test-api.com/v1');
    });

    test('should send PATCH with correct body for profile update', () async {
      final requestBody = {
        'first_name': 'Juan',
        'email': 'juan@test.com',
      };

      final responseBody = {
        'id': 'test-uuid',
        'phone': '+5491155550001',
        'first_name': 'Juan',
        'last_name': null,
        'email': 'juan@test.com',
        'birthday': null,
        'created_at': '2026-01-01T00:00:00Z',
        'updated_at': '2026-05-07T00:00:00Z',
      };

      dioAdapter.onPatch(
        '/auth/me',
        (server) => server.reply(200, responseBody),
        data: requestBody,
      );

      final result = await apiClient.updateProfile('Bearer test-token', requestBody);

      expect(result, isA<Map<String, dynamic>>());
      expect(result['first_name'], equals('Juan'));
      expect(result['email'], equals('juan@test.com'));
    });

    test('should send PATCH with birthday in ISO format', () async {
      final requestBody = {
        'birthday': '1995-06-15',
      };

      final responseBody = {
        'id': 'test-uuid',
        'phone': '+5491155550001',
        'first_name': 'Test',
        'birthday': '1995-06-15T00:00:00Z',
      };

      dioAdapter.onPatch(
        '/auth/me',
        (server) => server.reply(200, responseBody),
        data: requestBody,
      );

      final result = await apiClient.updateProfile('Bearer test-token', requestBody);

      expect(result['birthday'], contains('1995-06-15'));
    });

    test('should throw DioException on 400 validation error', () async {
      final requestBody = {
        'email': 'not-an-email',
      };

      dioAdapter.onPatch(
        '/auth/me',
        (server) => server.reply(400, {
          'error': 'VALIDATION_ERROR',
          'message': 'Email no tiene un formato válido',
        }),
        data: requestBody,
      );

      expect(
        () => apiClient.updateProfile('Bearer test-token', requestBody),
        throwsA(isA<DioException>()),
      );
    });
  });
}
