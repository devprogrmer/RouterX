#!/usr/bin/env bash
# Stage a new controller identity from an authenticated, root-owned inbox.
# Pins are independent operator inputs (server CA PEM and peer CA DER).
set -euo pipefail
export PATH=/usr/sbin:/usr/bin:/sbin:/bin
umask 077
[[ $EUID == 0 && $# == 5 ]]
cd /etc/routerx
[[ $(stat -c '%u:%a:%F' .) == '0:700:directory' ]]
[[ $1 == control && $2 =~ ^[a-zA-Z0-9][a-zA-Z0-9.-]{0,252}$ ]]
[[ $3 =~ ^[1-9][0-9]{3,4}$ && $3 -ge 1024 && $3 -le 65535 ]]
[[ $4 =~ ^[a-f0-9]{64}$ && $5 =~ ^[a-f0-9]{64}$ ]]
exec 9>.bootstrap.lock
flock -n 9
[[ ! -e control && ! -L control && ! -L inbox && $(stat -c '%u:%a:%F' inbox) == '0:700:directory' ]]
stage=$(mktemp -d .control.XXXXXXXX)
trap 'rm -rf -- "$stage"' EXIT
for file in server.crt trust.der leaf.pem key.pem fabric.pub snapshot.signed; do
  [[ $(stat -c '%u:%a:%h:%F' "inbox/$file") == '0:600:1:regular file' ]]
  install -m600 "inbox/$file" "$stage/$file"
done
(
  cd "$stage"
  printf '%s  server.crt\n%s  trust.der\n' "$4" "$5" | sha256sum --check --status
  openssl x509 -inform DER -in trust.der -checkend 300 -noout
  openssl verify -no-CApath -no-CAstore -CAfile server.crt -purpose sslserver -verify_hostname "$2" leaf.pem
  openssl x509 -in leaf.pem -noout -checkend 300
  openssl pkey -passin pass: -in key.pem -pubout > actual
  openssl x509 -in leaf.pem -pubkey -noout | cmp - actual
  rm actual server.crt
  printf '127.0.0.1:%s\n' "$3" > bind
  printf 'add table inet routerx_control\nadd chain inet routerx_control input { type filter hook input priority -5; policy accept; }\nadd rule inet routerx_control input iifname != "lo" tcp dport %s drop\n' "$3" > ingress.nft
  nft -c -f ingress.nft
)
if nft list table inet routerx_control >/dev/null 2>&1; then exit 1; fi
nft -f "$stage/ingress.nft"
if ! mv -T "$stage" control; then
  nft delete table inet routerx_control
  exit 1
fi
