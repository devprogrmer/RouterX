# V06 · Hosted test tiers

Baseline 03a9cb6, directive §23. Acceptance 51809793352 passed. V01–V05 remain governed by their original evidence and thresholds. V05 at 6025217 ran Android for 25m01s, Desktop for 12m40s and Transport for 11m15s. Repeating those builds solely for an aggregate result would consume another 48m56s of runner time.

| Area | Before | V06 design |
| --- | --- | --- |
| Routine | Register reconciled all historical runs on main and PRs. No tier policy test. | Run fast rejection fixtures and toolchain contracts before historical reconciliation. Keep trace on every change. |
| Integration | Independent paths missed shared inputs including Android Rust and driver inputs for Desktop. Some branches ran twice. | Main pushes and PRs, common inputs, distinct cache namespaces, cancel superseded routine work. Retain all native suites. |
| Candidate | Separate runs could be green on different revisions. Linux packaging conditional. | Dispatch on main after producers. Require the latest same-SHA attempt, complete matrix and current artifacts before pixel comparison. No promotion or write token. |
| Evidence | Short-lived binaries and raw logs. | Retain compact per-platform results and failure reasons for 30 days. Keep short lifetimes on binary and screenshot artifacts. |
| Limits | Inventory assembles a separate engineering kit. Dependency review proposes updates. | Neither substitutes for qualification. Z01, J18 and owner gates remain separate. No settings change, signing, deployment or device claim. |
