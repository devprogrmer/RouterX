# Frame acceptance policy

This amendment applies to U02 and U03. Keep the original numbered requirements, P02 rules, activation baseline and append-only history. The [register](REMAINING_WORK.md), [owner directive](../REQUIREMENTS.md), [queue](../../tasks/todo.md), [crosswalk](../../tasks/acceptance-map.md) and [release gates](../../RELEASE_GATES.md) remain binding. The scope of an approval is the tested candidate. Any release operation needs separate authority.

## Two decisions

**Engineering Verified** requires implemented client behavior, verified integration through the native boundary and real backend, all applicable hosted tests, reviewed coverage and a successful main-revision ledger bundle with valid receipts. The register keeps V for this decision and P for incomplete evidence. A review build, a screenshot, a synthetic report, structural Verify or a green workflow by itself cannot close a task.

**Release Qualified** requires all active 0.0.1 engineering, including the two client rows, no unresolved blocking defects, final candidate checks and all eight external approvals for one unchanged release tree. This includes commercial title evidence that the original U02 wording requires. A controlled signed test title can exercise the client state machine only. It grants no commercial title, kernel, hardware, artwork or distribution approval.

The eight external gates are counted once. Deferred work stays in the overall engineering count and outside 0.0.1. No release field can subtract an engineering task or grant an exception to G01, W01, W02, W06, X04 or P02. U04 stays on hold.

## Engineering evidence

| Client | Required Actions producers at one main revision | Coverage |
| --- | --- | --- |
| Both | Transport, Gaming frame benchmark, CI coverage and Windows lifecycle | Authenticated platform, account isolation, scoped support, controlled network faults, cost, recovery and all seven lifecycle checks |
| U02 | Desktop quick UI, Desktop, Windows service | Browser contract, installed Windows player over WinHTTP and PostgreSQL, actual installation, service and signed game lifecycle |
| U03 | Android quick UI, Android | Kotlin/JVM, API 35 native HTTPS and Compose against Go and PostgreSQL, build, Frame, three network lanes, seven migrations and screens |

[Machine contract](../../tools/acceptance_levels.py) specifies the exact test path for each ledger row, prerequisite sets and owner scopes. The [register workflow](../../.github/workflows/work-register.yml) runs the policy tests, receipt checks, ledger replay and live reconciliation. Add one success row and one exported receipt per required suite only after the complete review. A failed or partial attempt resets the task bundle. Never edit an older attempt. Update both client fields in STATE.json and the two register lines together with totals and test records. Do not copy private evidence into Git.

The [Windows and Android checkpoint record](U02_U03_QUALIFICATION.md) is historical. See also [Windows detail](U02_RECONCILIATION.md) and [Android detail](U03_ANDROID_FRAME.md).
