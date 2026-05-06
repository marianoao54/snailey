#!/bin/bash
# run-ios.sh: Runs the app on an iOS simulator using localhost.
cd "$(dirname "$0")/.."
flutter run -d ios --dart-define=API_BASE=http://localhost:8080
