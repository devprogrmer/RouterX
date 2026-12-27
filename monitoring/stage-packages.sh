#!/usr/bin/env bash
# Unprivileged staging on an unused amd64 observer. Supply independent pins.
set -euo pipefail
export LC_ALL=C PATH=/usr/bin:/bin
umask 077
[[ $EUID != 0 && $# == 7 && $1 == /* && ! -e $1 && ! -L $1 ]]
target=$1
tmp=$(mktemp -d -- "$target.XXXXXXXX")
trap 'rm -rf -- "$tmp"' EXIT
verify_package(){
  local name=$1 source=$2 version=$3 digest=$4
  [[ -f $source && ! -L $source && $digest =~ ^[0-9a-f]{64}$ ]]
  cp -- "$source" "$tmp/$name.deb"
  (cd "$tmp" && printf '%s  %s.deb\n' "$digest" "$name" | sha256sum --check --strict)
  [[ $(dpkg-deb -f "$tmp/$name.deb" Package) == "$name" ]]
  [[ $(dpkg-deb -f "$tmp/$name.deb" Version) == "$version" ]]
  [[ $(dpkg-deb -f "$tmp/$name.deb" Architecture) == amd64 ]]
}
verify_package grafana "$2" "$3" "$4"
verify_package prometheus "$5" "$6" "$7"
mkdir "$tmp/tree"
for name in grafana prometheus; do
  dpkg-deb -x "$tmp/$name.deb" "$tmp/tree"
done
for program in usr/share/grafana/bin/grafana usr/bin/prometheus usr/bin/promtool; do
  [[ -x $tmp/tree/$program && -f $tmp/tree/$program ]]
done
mv -Tn -- "$tmp/tree" "$target"
[[ ! -e $tmp/tree ]]
