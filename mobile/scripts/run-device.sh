#!/bin/bash
# run-device.sh: Runs the app on a physical device. Prompts for the LAN IP address of your machine.
# Usage: ./scripts/run-device.sh <YOUR_MACHINE_IP>

if [ -z "$1" ]; then
  echo "Error: You must provide your machine's LAN IP address."
  echo "Usage: ./scripts/run-device.sh 192.168.x.x"
  exit 1
fi

cd "$(dirname "$0")/.."
flutter run --dart-define=API_BASE=http://$1:8080
