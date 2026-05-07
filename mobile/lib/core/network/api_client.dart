import 'package:dio/dio.dart';
import 'package:retrofit/retrofit.dart';

part 'api_client.g.dart';

const String apiBase = String.fromEnvironment('API_BASE', defaultValue: 'http://10.0.2.2:8080');

@RestApi()
abstract class ApiClient {
  factory ApiClient(Dio dio, {String baseUrl}) = _ApiClient;

  @POST("/auth/request-otp")
  Future<void> requestOtp(@Body() Map<String, dynamic> body);

  @POST("/auth/verify-otp")
  Future<VerifyOtpResponse> verifyOtp(@Body() Map<String, dynamic> body);

  @POST("/auth/register")
  Future<RegisterResponse> register(@Header('Authorization') String token, @Body() Map<String, dynamic> body);

  @GET("/auth/me")
  Future<dynamic> getMe(@Header('Authorization') String token);

  @PATCH("/auth/me")
  Future<dynamic> updateProfile(@Header('Authorization') String token, @Body() Map<String, dynamic> body);

  @GET("/auth/qr")
  Future<dynamic> getQr(@Header('Authorization') String token);

  @PUT("/auth/me/fcm")
  Future<void> updateFcmToken(@Header('Authorization') String token, @Body() Map<String, dynamic> body);

  @POST("/checkin")
  Future<dynamic> checkin(@Header('Authorization') String token, @Body() Map<String, dynamic> body);

  @GET("/coupons")
  Future<dynamic> getCoupons(@Header('Authorization') String token);

  @GET("/tiers")
  Future<dynamic> getTiers();
}

class VerifyOtpResponse {
  final String? accessToken;
  final String? refreshToken;
  final String? registrationToken;
  final bool isNew;

  VerifyOtpResponse({this.accessToken, this.refreshToken, this.registrationToken, required this.isNew});

  factory VerifyOtpResponse.fromJson(Map<String, dynamic> json) {
    return VerifyOtpResponse(
      accessToken: json['access_token'],
      refreshToken: json['refresh_token'],
      registrationToken: json['registration_token'],
      isNew: json['is_new'] ?? false,
    );
  }
}

class RegisterResponse {
  final String accessToken;
  final String refreshToken;

  RegisterResponse({required this.accessToken, required this.refreshToken});

  factory RegisterResponse.fromJson(Map<String, dynamic> json) {
    return RegisterResponse(
      accessToken: json['access_token'],
      refreshToken: json['refresh_token'],
    );
  }
}
