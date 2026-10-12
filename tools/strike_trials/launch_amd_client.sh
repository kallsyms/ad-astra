#!/bin/bash
# The profile and its private identity are provisioned separately. Game and
# firmware directories can be nested read-only mounts beneath this profile.
set -euo pipefail

ulimit -s 65536
profile_dir="${XDG_CONFIG_HOME:-$HOME/.config}/rpcs3"
mkdir -p /run/shots "$profile_dir" "$HOME/.cache/rpcs3"
test -x "${RPCS3_BIN:-/run/rpcs3}"
test -r "$profile_dir/config.yml"

export DISPLAY="${DISPLAY:-:99}"
export QT_QPA_PLATFORM_PLUGIN_PATH="${QT_QPA_PLATFORM_PLUGIN_PATH:-/usr/plugins/platforms}"
export VK_DRIVER_FILES="${VK_DRIVER_FILES:-/usr/share/vulkan/icd.d/radeon_icd.json}"
test -r "$VK_DRIVER_FILES"
export XDG_RUNTIME_DIR="${XDG_RUNTIME_DIR:-/tmp/rpcs3-runtime}"
mkdir -p "$XDG_RUNTIME_DIR"
chmod 700 "$XDG_RUNTIME_DIR"

# A stopped container can retain its X socket and lock while reusing the old
# Xvfb PID for another process. Clean only this isolated display after proving
# that no X server is reachable and no Xvfb process is alive in the container.
display_number="${DISPLAY#:}"
display_number="${display_number%%.*}"
[[ "$DISPLAY" == :* && "$display_number" =~ ^[0-9]+$ ]]
command -v pgrep >/dev/null
command -v xdpyinfo >/dev/null
if xdpyinfo >/dev/null 2>&1; then
    echo "The isolated display is already active" >&2
    exit 1
fi
if pgrep -x Xvfb >/dev/null; then
    echo "Xvfb is alive but the display is unavailable" >&2
    exit 1
fi
rm -f "/tmp/.X${display_number}-lock" "/tmp/.X11-unix/X${display_number}"

Xvfb "$DISPLAY" -screen 0 1280x720x24 >/run/shots/xvfb.log 2>&1 &
xvfb_pid=$!
cleanup() {
    kill "$xvfb_pid" "${wm_pid:-$xvfb_pid}" 2>/dev/null || true
}
trap cleanup EXIT
for attempt in {1..40}; do
    if xdpyinfo >/dev/null 2>&1; then
        break
    fi
    kill -0 "$xvfb_pid"
    sleep 0.25
done
xdpyinfo >/dev/null
matchbox-window-manager >/run/shots/wm.log 2>&1 &
wm_pid=$!

# Enumeration precedes game boot, so a missing device/ICD fails visibly.
vulkaninfo --summary > /run/shots/vulkan-summary.txt 2>&1
wait -n "$xvfb_pid" "$wm_pid"
