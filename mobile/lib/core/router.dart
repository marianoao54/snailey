
import 'package:go_router/go_router.dart';
import '../../features/auth/presentation/phone_screen.dart';
import '../../features/auth/presentation/otp_screen.dart';
import '../../features/auth/presentation/register_screen.dart';

import '../../core/main_layout.dart';
import '../../features/profile/presentation/profile_screen.dart';
import '../../features/profile/presentation/edit_profile_screen.dart';
import '../../features/profile/presentation/niveles_list_screen.dart';

final router = GoRouter(
  initialLocation: '/auth/phone',
  routes: [
    GoRoute(
      path: '/auth/phone',
      builder: (context, state) => const PhoneScreen(),
    ),
    GoRoute(
      path: '/auth/otp',
      builder: (context, state) {
        final phone = state.extra as String? ?? '';
        return OtpScreen(phone: phone);
      },
    ),
    GoRoute(
      path: '/auth/register',
      builder: (context, state) {
        final token = state.extra as String? ?? '';
        return RegisterScreen(registrationToken: token);
      },
    ),
    GoRoute(
      path: '/home',
      builder: (context, state) => const MainLayout(),
    ),
    GoRoute(
      path: '/profile',
      builder: (context, state) => const ProfileScreen(),
    ),
    GoRoute(
      path: '/profile/edit',
      builder: (context, state) => const EditProfileScreen(),
    ),
    GoRoute(
      path: '/niveles',
      builder: (context, state) => const NivelesListScreen(),
    ),
  ],
);
