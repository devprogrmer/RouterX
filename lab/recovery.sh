# Sourced only by managed.sh after the five real links have passed F04/F05.
[[ "$GITHUB_ACTIONS" == true && "$RUNNER_ENVIRONMENT" == github-hosted ]]
clock_ns(){ python3 -c 'import time; print(time.monotonic_ns())'; }
phase(){
  printf '%s %s\n' "$1" "$(clock_ns)" > "$root/next"
  mv "$root/next" "$root/phase"
}
barrier(){
  for _ in {1..240}; do
    if [[ -f "$root/$1-1" && -f "$root/$1-2" && -f "$root/$1-5" ]]; then
      echo "V02 observed $1 on both red clients and blue control"
      return
    fi
    sleep .05
  done
  echo "V02 timed out awaiting $1" >&2
  return 1
}
signal_owner(){
  local pid
  pid=$(sudo cat "$root/owner-$1")
  [[ "$pid" =~ ^[1-9][0-9]+$ ]]
  sudo ip netns pids "$mesh-$1" | grep -Fx "$pid" >/dev/null
  [[ "$(sudo readlink "/proc/$pid/exe")" == "$RUNNER_TEMP/$2" ]]
  sudo kill "-$3" "$pid"
  echo "V02 signal=$3 owner=$2 namespace=$1"
}
withdrawn(){
  local links tables routes
  links=$(sudo ip -n "$mesh-$1" -o link show) || return 1
  tables=$(run "$1" nft list tables) || return 1
  routes=$(sudo ip -n "$mesh-$1" -4 route show) || return 1
  [[ "$links" != *rxwg0* && "$tables" != *routerx_wg* && "$routes" != *10.78.0.* ]]
}
drained(){
  for _ in {1..50}; do
    if withdrawn "$1"; then return; fi
    sleep .1
  done
  return 1
}
agent3(){
  run 3 "$RUNNER_TEMP/routerx-node-agent" "$root/node3" "$root/node3/state" node3 10.77.0.254:39519 relay.routerx.test
}
refused(){
  local rc=0
  agent3 > "$root/rejection" 2>&1 || rc=$?
  [[ $rc == 1 ]]
  grep -Fq 'assignment refused' "$root/rejection"
  sudo cmp "$root/fence" "$root/node3/state/generation"
  withdrawn 3
  echo "V02 denied $1 without changing generation or creating resources"
}

sudo cp "$root/node3/state/generation" "$root/fence"
old=$(sudo ip -n "$mesh-3" -o link show rxwg0 | cut -d: -f1)
phase baseline
probes=()
for i in 1 2 5; do
  run "$i" runuser -u "$USER" -- env GITHUB_ACTIONS=true RUNNER_ENVIRONMENT=github-hosted \
    python3 lab/recovery.py "$root" "$i" &
  probes+=("$!")
done
barrier baseline
phase partition
sudo ip -n "$mesh-0" link set leg3 down
barrier partition
exchange 1 4
exchange 2 4
exchange 5 6
echo 'F04 verified 96 further replies on surviving paths after isolating one egress'

# Lose the controller while one egress is partitioned. Kill the watch
# parent only. Its actual link child must withdraw without help from the lab.
offline=$(clock_ns)
signal_owner 0 routerx-control KILL
crash=$(clock_ns)
signal_owner 3 routerx-node-agent KILL
drained 3
echo "V02 crash_cleanup_ms=$(( ($(clock_ns)-crash)/1000000 ))"
sudo ip -n "$mesh-0" link set leg3 up
phase offline
refused offline
barrier offline

# Stage a missing snapshot during restart. Unavailable data must not replace
# a signed generation. Restore the exact previous file atomically.
mv "$root/server/snapshot.signed" "$root/previous"
start_control
for _ in {1..60}; do
  if run 0 ss -H -ltn | grep -F '10.77.0.254:39519' >/dev/null; then break; fi
  sleep .1
done
run 0 ss -H -ltn | grep -F '10.77.0.254:39519' >/dev/null
phase missing
refused missing-snapshot
barrier missing
mv "$root/previous" "$root/server/snapshot.signed"
agent3
echo "V02 control_restore_ms=$(( ($(clock_ns)-offline)/1000000 ))"

# Issue a real short-lived certificate for the same CSR. Verify a successful
# pull before expiry and a refused fresh connection afterwards, without
# changing the host clock, CA policy or application time checks.
cp "$root/node3/leaf.pem" "$root/long.pem"
touch "$root/index"
echo 5602 > "$root/serial"
cat > "$root/ca.conf" <<EOF
[ca]
default_ca = lab
[lab]
database = $root/index
serial = $root/serial
new_certs_dir = $root
default_md = default
policy = names
x509_extensions = client
[names]
commonName = supplied
[client]
extendedKeyUsage = clientAuth
subjectAltName = DNS:relay.routerx.test
EOF
openssl ca -batch -notext -config "$root/ca.conf" -cert "$root/client.crt" -keyfile "$root/client.key" \
  -in "$root/node3/leaf.csr" -enddate "$(date -u -d '+8 seconds' +%Y%m%d%H%M%SZ)" -out "$root/node3/leaf.pem"
openssl verify -purpose sslclient -CAfile "$root/client.crt" "$root/node3/leaf.pem"
agent3
phase expiring
barrier expiring
for _ in {1..110}; do
  if ! openssl x509 -in "$root/node3/leaf.pem" -noout -checkend 0 >/dev/null; then break; fi
  sleep .1
done
if openssl verify -purpose sslclient -CAfile "$root/client.crt" "$root/node3/leaf.pem" > "$root/check" 2>&1; then exit 1; fi
grep -Fq 'certificate has expired' "$root/check"
refused expired-leaf
phase expired
barrier expired
mv "$root/long.pem" "$root/node3/leaf.pem"
phase restore
start_agent 3
barrier restore
phase stop
for pid in "${probes[@]}"; do wait "$pid"; done
sudo cmp "$root/fence" "$root/node3/state/generation"
[[ "$(sudo ip -n "$mesh-3" -o link show rxwg0 | cut -d: -f1)" != "$old" ]]
check_mesh
echo 'V02 restored six agents, ten directed peer routes and three persistent clients, 32 consecutive replies each'
stop=$(clock_ns)
for i in {1..6}; do signal_owner "$i" routerx-node-agent TERM; done
signal_owner 0 routerx-control TERM
for i in {1..6}; do drained "$i"; done
echo "V02 withdrawn=6 devices=0 tables=0 overlay_routes=0 shutdown_ms=$(( ($(clock_ns)-stop)/1000000 ))"
