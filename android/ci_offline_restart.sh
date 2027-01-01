#!/usr/bin/env bash
set -euo pipefail
case "${1:-}" in fresh|restart) phase=$1 ;; *) exit 2 ;; esac
echo "Offline personal restart ($phase)"
result=$(adb shell am instrument -w -e rxOffline "$phase" -e class \
  'net.routerx.mobile.PlayerIntegrationTest#offlinePersonalRestart' \
  net.routerx.mobile.test/androidx.test.runner.AndroidJUnitRunner) || {
    echo "Instrumentation command failed ($phase)" >&2
    exit 1
}
# Report the failing location and exception type without dumping app data.
if ! grep -Fxq 'OK (1 test)' <<<"${result//$'\r'/}"; then
  grep -Eo 'PlayerIntegrationTest\.kt:[0-9]+|[A-Za-z0-9_.]+(Exception|Error)|INSTRUMENTATION_FAILED|FAILURES!!!|Tests run: [0-9]+, +Failures: [0-9]+' <<<"$result" >&2 || true
  exit 1
fi
echo 'OK (1 test)'
