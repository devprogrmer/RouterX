#!/usr/bin/env bash
# Run on the protected deployment controller. Only the issuer reads stdin.
set -euo pipefail
umask 077
[[ $# -ge 3 && $1 == /* && $2 == /* && $3 == /* ]]
issuer=$1
workspace=$2
shift 2
plan=$(mktemp)
trap 'rm -f -- "$plan"' EXIT
timeout -k 2 15 "$issuer" reconcile "$workspace" > "$plan"
[[ -s $plan ]]
# Reopen the same committed bytes after a lost acknowledgement. Never
# allocate a generation in the publisher retry loop.
for delay in 0 1 2; do
  sleep "$delay"
  if timeout -k 2 15 "$@" < "$plan"; then
    exit 0
  fi
done
exit 1
