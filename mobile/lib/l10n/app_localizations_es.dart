// ignore: unused_import
import 'package:intl/intl.dart' as intl;
import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for Spanish Castilian (`es`).
class AppLocalizationsEs extends AppLocalizations {
  AppLocalizationsEs([String locale = 'es']) : super(locale);

  @override
  String get appTitle => 'Snailey Walker';

  @override
  String get tabHome => 'Inicio';

  @override
  String get tabCoupons => 'Cupones';

  @override
  String get tabScanner => 'Escanear';

  @override
  String get errorGeneric => 'Ocurrió un error inesperado.';

  @override
  String get myCouponsTitle => 'Mis Cupones';

  @override
  String get noActiveCoupons => 'No tienes cupones activos.';

  @override
  String get specialBenefit => 'Beneficio Especial';

  @override
  String get birthdayGift => 'Regalo de Cumpleaños';

  @override
  String get promoCoupon => 'Cupón Promocional';

  @override
  String get showCodeToStaff => 'Muestra este código al staff';

  @override
  String checkinSuccess(String tableName) {
    return '¡Bienvenido a $tableName!';
  }
}
