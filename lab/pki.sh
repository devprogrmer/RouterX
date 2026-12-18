#!/usr/bin/env bash
# Test-only roots, issued fresh for each run. Private files stay in RUNNER_TEMP.
set -euo pipefail
umask 077
cd "$1"
for role in server client; do
  openssl req -x509 -newkey ed25519 -nodes -days 1 -subj "/CN=lab-$role" \
    -keyout "$role.key" -out "$role.crt"
done
names=(server client unrelated)
if [[ ${2:-} == managed ]]; then names+=(node1 node2 node3 node4 node5 node6); fi
for name in "${names[@]}"; do
  mkdir "$name"
  role=client
  trust=server
  if [[ $name == server ]]; then role=server; trust=client; fi
  openssl req -new -newkey ed25519 -nodes -subj "/CN=$name" \
    -keyout "$name/key.pem" -out "$name/leaf.csr"
  printf 'extendedKeyUsage=%sAuth\nsubjectAltName=DNS:relay.routerx.test\n' "$role" > "$name/ext"
  openssl x509 -req -in "$name/leaf.csr" -CA "$role.crt" -CAkey "$role.key" \
    -CAcreateserial -days 1 -extfile "$name/ext" -outform DER -out "$name/leaf.der"
  openssl pkcs8 -topk8 -nocrypt -in "$name/key.pem" -outform DER -out "$name/key.der"
  openssl x509 -in "$trust.crt" -outform DER -out "$name/trust.der"
done
for name in "${names[@]}"; do
  openssl x509 -inform DER -in "$name/leaf.der" -out "$name/leaf.pem"
done
