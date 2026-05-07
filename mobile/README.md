# Snailey Walker Mobile App

Flutter app para clientes de Snailey Walker Rewards.

## Setup

### Requisitos

- **Flutter**: 3.41.x (canal stable)
- **Dart**: 3.11.x (incluido con Flutter)
- **Android SDK**: Para compilar el APK (requerido para `flutter build apk`)
- **Android Studio** o **VS Code** con extensión Flutter

### Instalación

```bash
cd mobile
flutter pub get
dart run build_runner build --delete-conflicting-outputs
```

### Android

1. Activar Modo Desarrollador en el dispositivo
2. Habilitar USB debugging
3. Conectar dispositivo: `flutter devices` debe listarlo
4. Correr: `flutter run`
5. Build APK: `flutter build apk --debug`

### iOS

- Requiere Mac con Xcode
- `cd ios && pod install`
- `flutter run` (selecciona simulador iOS)

> **Nota:** iOS no tiene `GoogleService-Info.plist` configurado aún. Ver sección Push Notifications.

## Configuración local

El backend debe estar corriendo en `localhost:8080`.

La app usa `http://10.0.2.2:8080` por defecto (Android emulator → host).

Para dispositivo físico en red local, configurar la URL:

```bash
flutter run --dart-define=API_BASE=http://192.168.x.x:8080
```

La constante se define en `lib/core/network/api_client.dart`.

## Tests

```bash
flutter test
```

Tests disponibles:

| Suite | Archivo | Descripción |
|-------|---------|-------------|
| App smoke | `test/widget_test.dart` | Verifica que la app arranca sin crash |
| FCM client | `test/fcm_test.dart` | Smoke test de registro de FCM token |
| API client | `test/core/network/api_client_test.dart` | Tests de PATCH /me con mocks |
| Phone screen | `test/features/auth/phone_screen_test.dart` | Widget tests del login phone |
| Edit profile | `test/features/profile/edit_profile_screen_test.dart` | Widget tests del editor de perfil |

## Push Notifications (FCM)

Requiere archivos de configuración de Firebase:

| Plataforma | Archivo | Ubicación |
|------------|---------|-----------|
| Android | `google-services.json` | `android/app/google-services.json` |
| iOS | `GoogleService-Info.plist` | `ios/Runner/GoogleService-Info.plist` |

Estos archivos **NO están en git**. Pasos para configurar:

1. Crear proyecto en [Firebase Console](https://console.firebase.google.com/)
2. Registrar la app Android con package name `com.snaileywalker.mobile`
3. Descargar `google-services.json` y copiar a `android/app/`
4. Agregar plugin Google Services en `android/app/build.gradle.kts`
5. Agregar `Firebase.initializeApp()` en `main.dart` (ver TD-232 en state.md)
6. Para iOS: registrar app iOS en Firebase Console y descargar plist

> ⚠️ **Soft-launch blocker**: Sin estos archivos, las push notifications no funcionan. Ver TD-232 en `.agent/state.md`.

## Estructura del proyecto

```
lib/
├── core/
│   ├── main_layout.dart       # Bottom nav + tabs
│   ├── router.dart            # GoRouter configuration
│   └── network/
│       ├── api_client.dart    # Retrofit API client
│       └── providers.dart     # Riverpod providers
├── features/
│   ├── auth/                  # Phone + OTP + Register screens
│   ├── coupons/               # Coupons list + QR display
│   ├── home/                  # Home/dashboard screen
│   ├── profile/               # Profile + Edit profile + Tiers
│   └── scanner/               # QR scanner for check-in
└── l10n/                      # Localization (Spanish)
```

## Arquitectura

- **State management**: Riverpod (codegen con `@riverpod`)
- **HTTP client**: Dio + Retrofit
- **Navigation**: GoRouter
- **UI**: Material Design 3, dark theme
