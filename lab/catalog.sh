#!/usr/bin/env bash
# Disposable signing authority and documents. Only public checks reach the logs.
set -euo pipefail
umask 077
[[ "$GITHUB_ACTIONS" == true && "$RUNNER_ENVIRONMENT" == github-hosted ]]
control=$1
cd "$2"
openssl genpkey -algorithm ED25519 -out catalog-test.pem
openssl pkey -in catalog-test.pem -pubout -outform DER | tail -c 32 > server/catalog.pub
openssl pkey -in catalog-test.pem -outform DER | tail -c 32 > catalog-test.seed
openssl genpkey -algorithm ED25519 -out issuer-test.pem
openssl pkey -in issuer-test.pem -outform DER | tail -c 32 > server/issuer.seed
openssl pkey -in issuer-test.pem -pubout -outform DER | tail -c 32 > issuer.pub
printf 41 > server/catalog.version
application=$(printf disposable | sha256sum | cut -d' ' -f1)
expires=$(( $(date +%s) + 3600 ))
rule=$(printf '{"Game":"match","Region":"ci","Application":"%s","Category":"gameplay","Transport":"udp","Target":"192.0.2.1:49100"}' "$application")
other=$(printf '%s' "$rule" | sed 's/"match"/"second"/')
sign(){
  "$control" catalog "$1" server/catalog.pub "$2" "$3" < catalog-test.seed
}
printf '{"Version":41,"Expires":%d,"Rules":[%s]}' "$expires" "$rule" > initial.json
if "$control" catalog initial.json server/catalog.pub rejected --initial < server/issuer.seed; then exit 1;fi
[[ ! -e rejected ]]
sign initial.json server/catalog.signed --initial
[[ $(stat -c %a server/catalog.signed) == 600 ]]
if sign initial.json server/catalog.signed --initial;then exit 1;fi
prior=$(sha256sum server/catalog.signed | cut -d' ' -f1)
printf '{"Version":42,"Expires":%d,"Rules":[%s,%s],"PreviousSHA256":"%s"}' "$expires" "$rule" "$other" "$prior" > next.json
if sign next.json rejected --initial;then exit 1;fi
sed 's/"Version":42/"Version":43/' next.json > skip.json
if sign skip.json rejected server/catalog.signed;then exit 1;fi
sed "s/$prior/$(printf '%064d' 0)/" next.json > mismatch.json
if sign mismatch.json rejected server/catalog.signed;then exit 1;fi
sed 's/"second"/"match"/' next.json > duplicate.json
if sign duplicate.json rejected server/catalog.signed;then exit 1;fi
[[ ! -e rejected ]]
sign next.json replacement.signed server/catalog.signed
prior=$(sha256sum replacement.signed | cut -d' ' -f1)
printf '{"Version":43,"Expires":%d,"Rules":[%s],"PreviousSHA256":"%s"}' "$expires" "$rule" "$prior" > future.json
sign future.json unauthorized.signed replacement.signed
echo 'Catalog authority pin, private output, revision chain, digest check and ambiguity refusal verified'
