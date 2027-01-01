.PHONY: build web check dev test android android-publish

build: web
	go build -o bin/lirik ./cmd/lirik

web:
	cd web && npm ci --silent && npm run build

check:
	test -z "$$(gofmt -l .)"
	go vet ./...
	go test ./...
	python3 -m unittest discover -q fix-lyrics/tests
	cd web && npm run check

test:
	go test ./...

dev:
	go run ./cmd/lirik serve --data ./data --addr 127.0.0.1:8740 --trust 127.0.0.1/32

JAVA_HOME ?= $(HOME)/.local/opt/jdk17
ANDROID_HOME ?= $(HOME)/Android/sdk

# The Android app: tests, builds and signs android/dist/lirik.apk (key in ~/.config/lirik/android, or -Plirik.secrets=DIR),
# with the version.json that names it.
android:
	rm -rf android/app/build/outputs/apk/release
	cd android && JAVA_HOME="$(JAVA_HOME)" ANDROID_HOME="$(ANDROID_HOME)" ./gradlew -q $(GRADLE_FLAGS) testReleaseUnitTest assembleRelease
	test -f android/app/build/outputs/apk/release/app-release.apk || { echo "unsigned: no key in ~/.config/lirik/android"; exit 1; }
	mkdir -p android/dist
	cp android/app/build/outputs/apk/release/app-release.apk android/dist/lirik.apk
	android/version-json.sh > android/dist/version.json

# Puts that build where the lirik on this machine offers it to its phones (app/ in the data folder). APP_CA=<pem> goes
# with it when a private authority signs lirik's address.
APP_DIR ?= $(or $(LIRIK_DATA),$(HOME)/.local/share/lirik)/app
android-publish:
	install -d "$(APP_DIR)"
	install -m644 android/dist/lirik.apk "$(APP_DIR)/lirik.apk.new" && mv "$(APP_DIR)/lirik.apk.new" "$(APP_DIR)/lirik.apk"
	install -m644 android/dist/version.json "$(APP_DIR)/version.json.new" && mv "$(APP_DIR)/version.json.new" "$(APP_DIR)/version.json"
	$(if $(APP_CA),install -m644 "$(APP_CA)" "$(APP_DIR)/ca.crt")
