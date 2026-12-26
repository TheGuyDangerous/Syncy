#!/usr/bin/env bash
set -euo pipefail

app=com.sannidhya.syncy
work="$(mktemp -d)"
trap 'kill $(jobs -p) 2> /dev/null || true' EXIT
cd "$(dirname "$0")/.."

mkdir "$work/notes"
echo "from the desktop" > "$work/notes/from desktop.txt"
(cd ../engine && go build -o "$work/syncyd" ./cmd/syncyd)
"$work/syncyd" -data-dir "$work/data" -listen 127.0.0.1:23901 -api 127.0.0.1:23902 &
until [ -s "$work/data/api-token" ]; do sleep 1; done

sudo ip address add 10.0.2.15/32 dev lo
sudo iptables -t nat -A OUTPUT -p udp -d 10.0.2.15 --dport 22067 -j REDIRECT
adb emu redir add udp:22067:22067
adb shell svc wifi disable

until adb shell appops get "$app" MANAGE_EXTERNAL_STORAGE 2> /dev/null | grep -q allow; do
  adb shell appops set "$app" MANAGE_EXTERNAL_STORAGE allow > /dev/null 2>&1 || true
  sleep 2
done &

flutter test integration_test \
  --dart-define "DESKTOP_TOKEN=$(cat "$work/data/api-token")" \
  --dart-define "DESKTOP_FOLDER=$work/notes" || {
  adb logcat -d | grep -iE "syncy|flutter|AndroidRuntime|DEBUG|libc|GoLog" | tail -200
  exit 1
}

grep -Fx "from the phone" "$work/notes/from phone.txt"
