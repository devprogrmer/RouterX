#!/usr/bin/env bash
set -euo pipefail
umask 077
[[ "$GITHUB_ACTIONS" == true && "$RUNNER_ENVIRONMENT" == github-hosted ]]
work="$1"
enroll="$work/enrollment"
mkdir -p "$enroll"/{client,other,operator,server,state}
(cd control && go build -o "$enroll/agent" ./cmd/routerx-node-agent && go build -o "$enroll/control" ./cmd/routerx-control)
for side in client other;do
  dir="$enroll/$side"
  echo ci > "$dir/node.id"
  echo https://127.0.0.1:39509/v1/enroll > "$dir/enroll.url"
  cp "$work/server/node-ca.pem" "$dir/"
  cp "$work/web.crt" "$dir/join-ca.pem"
  "$enroll/agent" --prepare "$dir"
  [[ $(stat -c %a "$dir/key.pem") == 600 && $(stat -c %a "$dir/wire.key") == 600 ]]
  if "$enroll/agent" --prepare "$dir";then exit 1;fi
done
cp "$work/server/database" "$enroll/operator/"
cp "$enroll"/client/{join.csr,node.id} "$enroll/operator/"
"$work/platform" invite "$enroll/operator"
cp "$enroll/operator/invite.once" "$enroll/other/"
cp "$enroll/operator/invite.once" "$enroll/client/"
if "$enroll/agent" --enroll "$enroll/other";then exit 1;fi
"$enroll/agent" --enroll "$enroll/client"
[[ ! -e "$enroll/client/invite.once" ]]
openssl verify -purpose sslclient -CAfile "$work/server/node-ca.pem" "$enroll/client/leaf.pem"
mv "$enroll/client/leaf.pem" "$enroll/client/issued.pem"
cp "$enroll/operator/invite.once" "$enroll/client/"
if "$enroll/agent" --enroll "$enroll/client";then exit 1;fi
[[ ! -e "$enroll/client/leaf.pem" ]]
mv "$enroll/client/issued.pem" "$enroll/client/leaf.pem"
openssl x509 -in "$enroll/client/leaf.pem" -outform DER -out "$enroll/client/leaf.der"
# Only a separately signed assignment can authorize this enrolled identity.
cp "$work/server"/{key.pem,leaf.pem} "$enroll/server/"
openssl x509 -in "$work/web.crt" -outform DER -out "$enroll/client/trust.der"
openssl x509 -in "$work/server/node-ca.pem" -outform DER -out "$enroll/server/trust.der"
(cd control && go run ./cmd/labsnapshot "$enroll")
"$enroll/control" 127.0.0.1:39519 "$enroll/server" &
owner=$!
trap 'kill "$owner" || true' EXIT
for i in {1..15};do
  if "$enroll/agent" "$enroll/client" "$enroll/state" ci 127.0.0.1:39519 relay.routerx.test; then break;fi
  sleep .2
done
[[ -s "$enroll/state/generation" ]]
if "$enroll/agent" "$enroll/client" "$enroll/state" other 127.0.0.1:39519 relay.routerx.test;then exit 1;fi
echo 'Enrolled node verified via mTLS. Different CSR, replay and wrong assignment rejected'
