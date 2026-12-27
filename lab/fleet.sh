#!/usr/bin/env bash
# Sourced only inside the disposable native systemd fixture.
set -Eeuo pipefail
[[ "$GITHUB_ACTIONS" == true && "$RUNNER_ENVIRONMENT" == github-hosted ]]
fleet_lab(){
  local journal=/var/lib/routerx-fleet stage=/var/lib/routerx-deploy
  local candidate role revision source hash worker owner child pid old_control old_relay path
  ansible-playbook -i localhost, --syntax-check deploy/native.yml
  for path in "$journal" "$stage"; do
    if sudo test -e "$path"; then echo 'refusing existing fleet state'; exit 1; fi
    sudo install -d -m700 "$path"
  done
  # Different executable bytes, signed with the disposable lab key.
  cp -r "$work/good" "$work/candidate"
  for role in control relay; do
    objcopy --add-section .routerx-fixture="$work/good/revision" "$work/candidate/routerx-$role"
  done
  candidate=$(printf 'fleet-%s' "$GITHUB_SHA" | sha1sum | cut -d' ' -f1)
  echo "$candidate" > "$work/candidate/revision"
  sign_bundle "$work/candidate"
  verify_source "$work/candidate" "$candidate"
  for source in good upgrade candidate; do
    revision=$(cat "$work/$source/revision")
    sudo install -d -m700 "$stage/$revision"
    sudo install -m600 "$work/$source"/{SHA256SUMS,SHA256SUMS.sig,routerx-control,routerx-relay} "$stage/$revision/"
  done
  old_control=$(sudo readlink /opt/routerx/control/current)
  old_relay=$(sudo readlink /opt/routerx/relay/current)
  local control="$candidate-$(sha256sum "$work/candidate/routerx-control" | cut -d' ' -f1)"
  local relay="$candidate-$(sha256sum "$work/candidate/routerx-relay" | cut -d' ' -f1)"
  [[ ${control:41} != "${old_control:41}" && ${relay:41} != "${old_relay:41}" ]]
  jq -cn --arg c "$control" --arg r "$relay" --arg a "$old_control" --arg b "$old_relay" \
    '{Epoch:1,Waves:[[{Host:"local",Role:"control",From:$a,To:$c}],[{Host:"local",Role:"relay",From:$b,To:$r}]]}' > "$work/fleet.json"
  hash=$(sha256sum "$work/fleet.json" | cut -d' ' -f1)
  sudo install -m600 "$work/fleet.json" "$journal/plan.json"
  echo local > "$work/fleet.host"
  for role in control relay; do
    sudo install -m600 "$work"/{fleet.json,fleet.host} "/etc/routerx/$role/"
  done
  must_reject fleet advance "$hash" 2
  must_reject fleet advance "${hash}0" 1
  must_reject fleet-target control another "$hash" apply
  # Interrupt the real controller while the native installer has the lock.
  sudo sh -c '"$@" & owner=$!; echo "$owner" > /var/lib/routerx-fleet/test.pid; wait "$owner"' sh "$installer" fleet advance "$hash" 1 &
  worker=$!
  for _ in {1..160}; do
    if sudo test -s /opt/routerx/control/.activation-pending; then break; fi
    sleep .04
  done
  sudo test -s /opt/routerx/control/.activation-pending
  owner=$(sudo cat "$journal/test.pid")
  [[ $(sudo readlink "/proc/$owner/exe") == "$installer" ]]
  sudo kill -STOP "$owner"
  must_reject fleet resume "$hash" 1
  for _ in {1..160}; do
    if ! sudo test -e /opt/routerx/control/.activation-pending; then break; fi
    sleep .05
  done
  sudo test ! -e /opt/routerx/control/.activation-pending
  sudo kill -KILL "$owner"
  if wait "$worker"; then exit 1; fi
  # The target clears the activation journal before its final inode and
  # listener checks. Losing the controller does not release the child's lock.
  # Wait for the independent target to finish before replaying the lost ACK.
  sudo flock -w 8 /run/routerx-install.lock /usr/bin/true
  [[ $(sudo readlink /opt/routerx/control/current) == "$control" ]]
  pid=$(systemctl show -p MainPID --value routerx-control)
  run_installer fleet resume "$hash" 1
  [[ $(systemctl show -p MainPID --value routerx-control) == "$pid" ]]
  sync_node
  must_reject fleet advance "$hash" 1
  sudo systemctl stop routerx-control
  must_reject fleet advance "$hash" 2
  run_installer fleet status "$hash" 2 | jq -e '.Phase=="paused" and .Done==1 and .Events[-1].Action=="health-paused"' >/dev/null
  [[ $(sudo readlink /opt/routerx/relay/current) == "$old_relay" ]]
  sudo systemctl start routerx-control
  sync_node
  run_installer fleet resume "$hash" 2
  [[ $(sudo readlink /opt/routerx/relay/current) == "$relay" ]]
  sudo ss -lun | grep -F '127.0.0.1:39501'
  echo 'F07 canary acknowledged after controller loss without restarting it, competing owner refused and unhealthy canary blocked relay expansion'
  # This time interrupt the target after the rollback symlink switches.
  sudo sh -c 'echo $$ > /var/lib/routerx-fleet/test.pid; exec "$@"' sh "$installer" fleet rollback "$hash" 2 &
  worker=$!
  for _ in {1..160}; do
    if [[ $(sudo readlink /opt/routerx/relay/current) == "$old_relay" ]]; then break; fi
    sleep .04
  done
  sudo test -s /opt/routerx/relay/.activation-pending
  owner=$(sudo cat "$journal/test.pid")
  [[ $(sudo readlink "/proc/$owner/exe") == "$installer" ]]
  child=$(sudo pgrep -P "$owner")
  [[ $child =~ ^[0-9]+$ && $(sudo readlink "/proc/$child/exe") == "$installer" ]]
  sudo kill -KILL "$child"
  if wait "$worker"; then exit 1; fi
  must_reject fleet resume "$hash" 2
  must_reject fleet-target relay local "$hash" apply
  run_installer fleet rollback "$hash" 2
  [[ $(sudo readlink /opt/routerx/control/current) == "$old_control" ]]
  [[ $(sudo readlink /opt/routerx/relay/current) == "$old_relay" ]]
  sudo test ! -e /opt/routerx/relay/.activation-pending
  sync_node
  sudo ss -lun | grep -F '127.0.0.1:39501'
  run_installer fleet status "$hash" 2 | jq -e '
    .Phase=="reverted" and .Done==0 and
    ([.Events[]|select(.Action=="restored")|.Index]==[1,0]) and
    any(.Events[]; .Action=="rollback-paused")' >/dev/null
  must_reject fleet-target control local "$hash" apply
  echo 'F07 interrupted target rollback recovered in reverse order, both previous services verified and stale forward command rejected'
}
fleet_lab
