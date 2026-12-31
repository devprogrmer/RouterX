"""Names and durable outputs shared by Android evidence consumers."""
JOBS = {
    "mobile-build": ("android-engineering",),
    **{f"migration ({api})": () for api in range(29, 36)},
    **{f"qualify ({group})": () for group in ("ipv4", "ipv6", "dual")},
    "screens": ("android-ui",),
    "frame": ("frame-android-review",),
    "frame-review": ("android-frame-comparison",),
}
STEPS = {
    name: ("Compare native captures to U06" if name == "frame-review" else
           "Verify complete Android captures" if name == "screens" else
           "Qualify Android networking" if name.startswith("qualify") else
           "Run ReactiveCircus/android-emulator-runner@a421e43855164a8197daf9d8d40fe71c6996bb0d",)
    for name in JOBS if name != "mobile-build"
}
