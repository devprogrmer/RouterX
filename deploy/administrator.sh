#!/usr/bin/env bash
# Run as the database application owner with an already verified platform
# executable and a private database descriptor. Never print recovery material.
set -euo pipefail
export PATH=/usr/sbin:/usr/bin:/sbin:/bin LC_ALL=C
umask 077
[[ $# == 3 && $1 == /* && $2 == /* && $3 =~ ^[a-z][a-z0-9_]{2,23}$ ]]
[[ -x $1 && ! -L $1 && ! -L $2 ]]
[[ $(stat -c '%u:%a:%F' "$2") == "$EUID:700:directory" ]]
[[ $(stat -c '%u:%a:%h:%F' "$2/database") == "$EUID:600:1:regular file" ]]
exec 9< "$2"
flock -n 9
for file in initial-password initial-recovery; do
  [[ ! -e $2/$file && ! -L $2/$file ]]
done
# Retain the protected password on ambiguous failure. A committed account
# must never be stranded by an error while writing its recovery file.
( set -C; openssl rand -hex 32 > "$2/initial-password" )
sync "$2/initial-password"
sync -f "$2"
{ printf '%s\n' "$3"; cat "$2/initial-password"; } | "$1" bootstrap "$2"
[[ -s $2/initial-recovery && $(stat -c '%u:%a:%h:%F' "$2/initial-recovery") == "$EUID:600:1:regular file" ]]
sync -f "$2"
