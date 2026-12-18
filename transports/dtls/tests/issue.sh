#!/usr/bin/env bash
# One-run, role-separated certificate chains. Only public test results leave the VM.
set -euo pipefail
umask 077
[[ "${RX_RUNNER:-}" == github-hosted && "${RX_CERTS:?}" == "$RUNNER_TEMP"/udp.* ]]
cd "$RX_CERTS"
for role in client server; do
  openssl req -new -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -noenc \
    -subj "/CN=test-$role" -days 1 -keyout "$role.key" -out "$role.pem" \
    -addext "basicConstraints=critical,CA:TRUE"
  openssl x509 -in "$role.pem" -outform DER -out "$role.der"
done
for name in client server another wrongusage; do
  role=client
  if [[ "$name" == server ]]; then role=server; fi
  usage=$role
  if [[ "$name" == wrongusage ]]; then usage=server; fi
  openssl req -new -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -noenc \
    -subj "/CN=$name" -keyout "$name.private" -out "$name.csr"
  printf 'extendedKeyUsage=%sAuth\nsubjectAltName=DNS:relay.routerx.test\n' "$usage" > leaf.ext
  openssl x509 -req -in "$name.csr" -CA "$role.pem" -CAkey "$role.key" -CAcreateserial \
    -days 1 -extfile leaf.ext -outform DER -out "$name.leaf"
  openssl pkcs8 -topk8 -nocrypt -in "$name.private" -outform DER -out "$name.pk8"
done
