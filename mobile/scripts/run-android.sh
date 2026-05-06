#!/bin/bash
# run-android.sh: Runs the app on an Android emulator using the 10.0.2.2 loopback IP for localhost.
cd "$(dirname "$0")/.."
flutter run -d android --dart-define=API_BASE=http://10.0.2.2:8080
