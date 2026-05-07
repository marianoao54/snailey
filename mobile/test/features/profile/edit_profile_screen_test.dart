import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:mobile/features/profile/presentation/edit_profile_screen.dart';

Widget createTestWidget(Widget child) {
  return ProviderScope(
    child: MaterialApp(
      home: child,
    ),
  );
}

void main() {
  group('EditProfileScreen', () {
    testWidgets('renders app bar title', (tester) async {
      await tester.pumpWidget(createTestWidget(const EditProfileScreen()));
      // Let the async settle (including the failed HTTP call)
      await tester.pumpAndSettle(const Duration(seconds: 2));

      // App bar title should always render regardless of data loading state
      expect(find.text('Editar perfil'), findsOneWidget);
    });

    testWidgets('shows error message when API call fails', (tester) async {
      await tester.pumpWidget(createTestWidget(const EditProfileScreen()));
      await tester.pumpAndSettle(const Duration(seconds: 2));

      // In test env, the API call fails → error state
      expect(find.text('Error al cargar perfil'), findsOneWidget);
    });

    testWidgets('does not show form fields when API fails', (tester) async {
      await tester.pumpWidget(createTestWidget(const EditProfileScreen()));
      await tester.pumpAndSettle(const Duration(seconds: 2));

      // Form should not be visible when in error state
      expect(find.text('Guardar cambios'), findsNothing);
      expect(find.text('Teléfono'), findsNothing);
    });
  });
}
