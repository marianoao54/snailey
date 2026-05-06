import 'package:flutter_test/flutter_test.dart';
import 'package:dio/dio.dart';
import 'package:http_mock_adapter/http_mock_adapter.dart';
import 'package:mobile/core/network/api_client.dart';

void main() {
  group('FCM Registration Test', () {
    late Dio dio;
    late DioAdapter dioAdapter;
    late ApiClient apiClient;

    setUp(() {
      dio = Dio(BaseOptions(baseUrl: 'http://test-api.com/v1'));
      dioAdapter = DioAdapter(dio: dio);
      apiClient = ApiClient(dio, baseUrl: 'http://test-api.com/v1');
    });

    test('should register FCM token successfully via API', () async {
      const mockToken = 'mock-fcm-token-123';
      
      dioAdapter.onPut(
        '/auth/me/fcm',
        (server) => server.reply(200, {'message': 'FCM token updated successfully'}),
        data: {'fcm_token': mockToken},
      );

      await apiClient.updateFcmToken('Bearer test-token', {'fcm_token': mockToken});
      
      // If no exception is thrown, it's considered successful.
      expect(true, isTrue);
    });
  });
}
