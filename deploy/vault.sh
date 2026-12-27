#!/usr/bin/env bash
# Offline wrapper for a verified private archive. Supply a separate random
# 32-byte hex secret on stdin. Publish only after authenticated decryption.
set -euo pipefail
export PATH=/usr/sbin:/usr/bin:/sbin:/bin LC_ALL=C
umask 077
[[ $EUID == 0 && $# == 3 && ( $1 == seal || $1 == open ) ]]
cd /var/backups/routerx
[[ $(stat -c '%u:%a:%F' .) == '0:700:directory' ]]
for name in "$2" "$3"; do
  [[ $name =~ ^[a-zA-Z0-9][a-zA-Z0-9._-]{0,90}$ ]]
done
[[ $(stat -c '%u:%a:%h:%F' "$2") == '0:600:1:regular file' ]]
[[ ! -e $3 && ! -L $3 ]]
IFS= read -r secret
[[ $secret =~ ^[0-9a-f]{64}$ ]]
tmp=$(mktemp -d "$PWD/.vault.XXXXXXXX")
trap 'rm -rf -- "$tmp"' EXIT
export GNUPGHOME="$tmp"
opts=(--batch --no-options --pinentry-mode loopback --no-symkey-cache --passphrase-fd 0 --output "$tmp/result")
if [[ $1 == seal ]]; then
  gpg "${opts[@]}" --cipher-algo AES256 --symmetric "$2" <<< "$secret"
else
  gpg "${opts[@]}" --status-fd 3 --decrypt "$2" 3>"$tmp/status" <<< "$secret"
  grep -Fxq '[GNUPG:] GOODMDC' "$tmp/status"
fi
unset secret
chmod 600 "$tmp/result"
sync "$tmp/result"
ln "$tmp/result" "$3"
sync -f .
