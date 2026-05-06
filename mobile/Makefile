.PHONY: run-android run-ios run-device build-android build-ios

run-android:
	./scripts/run-android.sh

run-ios:
	./scripts/run-ios.sh

run-device:
	@if [ -z "$(IP)" ]; then echo "Usage: make run-device IP=192.168.x.x"; exit 1; fi
	./scripts/run-device.sh $(IP)

build-android:
	flutter build apk --release --dart-define=API_BASE=https://api.snaileywalker.com

build-ios:
	flutter build ipa --release --dart-define=API_BASE=https://api.snaileywalker.com
