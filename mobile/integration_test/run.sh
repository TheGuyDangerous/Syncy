#!/usr/bin/env bash
set -euo pipefail

app=com.sannidhya.syncy
work="$(mktemp -d)"
trap 'kill $(jobs -p) 2> /dev/null || true' EXIT
cd "$(dirname "$0")/.."

mkdir "$work/notes"
echo "from the desktop" > "$work/notes/from desktop.txt"
(cd ../engine && go build -o "$work/syncyd" ./cmd/syncyd)
sudo ip address add 10.0.2.2/32 dev lo
sudo ip address add 10.0.2.15/32 dev lo
sudo iptables -t nat -A OUTPUT -p udp -d 10.0.2.15 --dport 22067 -j REDIRECT
sudo iptables -t nat -A POSTROUTING -p udp -d 127.0.0.1 --dport 22067 -j SNAT --to-source 127.0.0.1
"$work/syncyd" -data-dir "$work/data" -listen :23901 -api 127.0.0.1:23902 &
until [ -s "$work/data/api-token" ]; do sleep 1; done

adb emu redir add udp:22067:22067
adb shell svc wifi disable

until adb shell appops get "$app" MANAGE_EXTERNAL_STORAGE 2> /dev/null | grep -q allow; do
  adb shell appops set "$app" MANAGE_EXTERNAL_STORAGE allow > /dev/null 2>&1 || true
  sleep 2
done &

{
  until [ -e "$work/notes/seen.txt" ]; do sleep 1; done
  echo "edited on the desktop" > "$work/notes/from desktop.txt"
} &

flutter test integration_test \
  --dart-define "DESKTOP_TOKEN=$(cat "$work/data/api-token")" \
  --dart-define "DESKTOP_FOLDER=$work/notes" || {
  for path in status devices; do
    curl -s -H "Authorization: Bearer $(cat "$work/data/api-token")" "http://127.0.0.1:23902/$path"
  done
  adb logcat -d | grep -E "sannidhya|flutter|AndroidRuntime| F DEBUG" | tail -100
  exit 1
}

grep -Fx "from the phone" "$work/notes/from phone.txt"
