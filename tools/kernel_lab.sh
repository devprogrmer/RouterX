#!/usr/bin/env bash
# Free hosted Linux runner only. No guest network, host disk access or Windows payload.
set -euo pipefail
[[ ${RUNNER_ENVIRONMENT:-} == github-hosted && ${RUNNER_OS:-} == Linux ]]
[[ ${GITHUB_SHA:-} =~ ^[0-9a-f]{40}$ ]]
[[ -c /dev/kvm ]] || { echo "::error::No KVM device"; exit 1; }
if [[ ! -r /dev/kvm || ! -w /dev/kvm ]]; then
    sudo setfacl -m "u:$(id -un):rw" /dev/kvm
    restore_acl=1
fi
work=$(mktemp -d)
cleanup() {
    if [[ ${restore_acl:-0} == 1 ]]; then sudo setfacl -x "u:$(id -un)" /dev/kvm; fi
    rm -rf -- "$work"
}
trap cleanup EXIT
cd "$work"
# Extract a stock guest kernel without installing it on the runner.
image=$(apt-cache depends linux-image-virtual | awk '/Depends: linux-image-[0-9].*-generic$/ {print $2}')
[[ $image =~ ^linux-image-[0-9.-]+-generic$ ]] || { echo "::error::No distribution kernel"; exit 1; }
apt-get download "$image" busybox-static
for package in ./*.deb; do dpkg-deb -x "$package" unpack; done
mkdir -p root/{bin,dev,proc,sys}
cp "$(find unpack -type f -name busybox -print -quit)" root/bin/busybox
ln -s busybox root/bin/sh
cat > root/init <<'INIT'
#!/bin/sh
set -eu
/bin/busybox mount -t proc proc /proc
/bin/busybox mount -t sysfs sysfs /sys
test -d /sys/firmware/efi
test "$(/bin/busybox uname -m)" = x86_64
read -r revision < /revision
echo "ROUTERX_KVM_BOOT:$revision:x86_64:UEFI"
/bin/busybox poweroff -f
INIT
chmod 755 root/init
printf '%s\n' "$GITHUB_SHA" > root/revision
(cd root && find . -print0 | cpio --null -o -H newc --owner=0:0) | gzip -1 > initrd.gz
cp /usr/share/OVMF/OVMF_VARS_4M.fd vars.fd
qemu-img create -f qcow2 guest.qcow2 64G
free_mib=$(df -Pm . | awk 'NR==2 {print $4}')
echo "free_mib=$free_mib" >> "$GITHUB_OUTPUT"
echo "Free MiB before boot: $free_mib. Virtual capacity only: 64 GiB."
qemu-system-x86_64 --version
timeout -k 5s 120s qemu-system-x86_64 \
    -machine q35,accel=kvm -cpu host -smp 2 -m 4096 -nodefaults \
    -drive if=pflash,format=raw,readonly=on,file=/usr/share/OVMF/OVMF_CODE_4M.fd \
    -drive if=pflash,format=raw,file=vars.fd \
    -drive if=none,id=lab,format=qcow2,file=guest.qcow2 -device nvme,drive=lab,serial=RXTEST \
    -nic none -display none -monitor none -serial stdio -no-reboot \
    -kernel "unpack/boot/vmlinuz-${image#linux-image-}" -initrd initrd.gz \
    -append 'console=ttyS0 panic=1 quiet' | tr -d '\r' | tee serial.log
marker="ROUTERX_KVM_BOOT:$GITHUB_SHA:x86_64:UEFI"
grep -Fxq "$marker" serial.log
echo "marker=$marker" >> "$GITHUB_OUTPUT"
