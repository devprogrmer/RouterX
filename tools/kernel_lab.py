"""Summarize a single workflow attempt. This cannot issue a W02 receipt."""
import json
import os
from pathlib import Path
import re


def report(sha, jobs, marker, free_mib):
    if set(jobs) != {"policy", "guest", "driver", "service"} or set(jobs.values()) != {"success"}:
        raise ValueError(f"Incomplete lab jobs: {jobs}")
    if not re.fullmatch("[0-9a-f]{40}", sha) or marker != f"ROUTERX_KVM_BOOT:{sha}:x86_64:UEFI:TPM2":
        raise ValueError("Missing or mismatched guest proof")
    if free_mib <= 0:
        raise ValueError("Missing disk measurement")
    return dict(sha=sha, jobs=jobs, free_mib=free_mib, guest="Linux x86_64 UEFI TPM2 KVM",
                windows_kernel_loaded=False, live_isolation_verified=False, acceptance=False)


if __name__ == "__main__":
    jobs = {name: job["result"] for name, job in json.loads(os.environ["JOBS"]).items()}
    with open(os.environ["GITHUB_STEP_SUMMARY"], "a", encoding="utf-8") as output:
        print("## W02 lab · infrastructure and service only", file=output)
        print("Windows guest, live WFP isolation and E01/E02 remain unverified.\n", file=output)
        for key, value in jobs.items():
            print(f"- {key} — {value}", file=output)
        result = report(os.environ["GITHUB_SHA"], jobs, os.environ["MARKER"],
                        int(os.environ["FREE_MIB"] or 0))
        print(f"\nKVM booted Linux with UEFI and TPM 2.0. Host free space {result['free_mib']} MiB.", file=output)
    result.update(run=os.environ["GITHUB_RUN_ID"], attempt=os.environ["GITHUB_RUN_ATTEMPT"])
    Path("kernel-lab.json").write_text(json.dumps(result, indent=2) + "\n", encoding="utf-8")
