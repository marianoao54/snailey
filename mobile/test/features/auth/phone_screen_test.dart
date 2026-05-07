import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:mobile/features/auth/presentation/phone_screen.dart';

Widget createTestWidget(Widget child) {
  return ProviderScope(
    child: MaterialApp(
      home: child,
    ),
  );
}

void main() {
  group('PhoneScreen', () {
    testWidgets('renders phone input with correct prefix', (tester) async {
      await tester.pumpWidget(createTestWidget(const PhoneScreen()));
      await tester.pumpAndSettle();

      // Should show title
      expect(find.text('Ingresar'), findsOneWidget);

      // Should show instructions
      expect(find.text('Ingresá tu número de teléfono'), findsOneWidget);

      // Should show the +54 prefix in the text field
      expect(find.text('+54 '), findsOneWidget);

      // Should have continue button
      expect(find.text('Continuar'), findsOneWidget);
    });

    testWidgets('shows phone input field', (tester) async {
      await tester.pumpWidget(createTestWidget(const PhoneScreen()));
      await tester.pumpAndSettle();

      // Should have a TextField for phone number
      expect(find.byType(TextField), findsOneWidget);

      // TextField should accept phone keyboard type
      final textField = tester.widget<TextField>(find.byType(TextField));
      expect(textField.keyboardType, TextInputType.phone);
    });

    testWidgets('can enter phone number', (tester) async {
      await tester.pumpWidget(createTestWidget(const PhoneScreen()));
      await tester.pumpAndSettle();

      // Enter a valid phone number
      await tester.enterText(find.byType(TextField), '1155550001');
      await tester.pump();

      // Should see the number in the field
      expect(find.text('1155550001'), findsOneWidget);
    });
  });
}
