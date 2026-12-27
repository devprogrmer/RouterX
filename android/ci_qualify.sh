#!/usr/bin/env bash
set -euo pipefail

# Each pair starts on an unused API 35 device. The second test must
# uninstall the first test's three packages before provisioning again.
case "$1" in
  ipv4) set -- default tcp ;;
  ipv6) set -- v6 transit ;;
  dual) set -- dual personal ;;
  *) exit 2 ;;
esac
RX_FRESH_EMULATOR=1 python3 android/qualification.py "$1"
python3 android/qualification.py "$2"
