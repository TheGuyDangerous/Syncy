#!/usr/bin/env bash
set -euo pipefail

appimage="$(realpath "$1")"
dir="$(mktemp -d)"
chmod 755 "$dir"
cd "$dir"
unsquashfs -quiet -no-progress -offset "$("$appimage" --appimage-offset)" -dest squashfs-root "$appimage"

closed="$(find squashfs-root ! -type l \( ! -perm -o=r -o -perm -u=x ! -perm -o=x \))"
if [ -n "$closed" ]; then
  echo "Other users cannot open these files in the AppImage:"
  echo "$closed"
  exit 1
fi

sudo useradd --create-home visitor
sudo install -d -m 700 -o visitor "$dir/runtime"
cat > start.sh <<'SCRIPT'
#!/usr/bin/env bash
"$1/squashfs-root/AppRun" > "$HOME/app.log" 2>&1 &
app=$!
for _ in $(seq 60); do
  if xdotool search --onlyvisible --name '^Syncy$' > /dev/null 2>&1; then
    sleep 10
    kill -0 "$app" && exit 0
    break
  fi
  kill -0 "$app" 2> /dev/null || break
  sleep 1
done
echo "Syncy showed no window without a network:"
cat "$HOME/app.log"
exit 1
SCRIPT
chmod 755 start.sh

sudo unshare --net bash -c "ip link set lo up && exec sudo -H -u visitor XDG_RUNTIME_DIR='$dir/runtime' dbus-run-session xvfb-run -a '$dir/start.sh' '$dir'"
echo "The AppImage opens for another user without a network"
