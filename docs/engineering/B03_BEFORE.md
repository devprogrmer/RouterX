# B03 at 12409dc

| Requirement | Baseline | Missing |
|---|---|---|
| Gateway selection | Gateway.Verify and signed import | Provider policy, health and durable preflight |
| Settlement | Exact order and receipt under account lock, reversal replay fixtures | Provider callbacks and uncertain initiation |
| Provider qualification | PostgreSQL baseline 49031549208, B02 52003718856 | No provider qualification. E06 separate |
| Secrets | Operator-managed signed settlement trust | Per-provider credential boundary |
