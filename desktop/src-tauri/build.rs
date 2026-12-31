fn main() {
    println!("cargo:rerun-if-env-changed=RX_ACCOUNT_DISTRIBUTION");
    // No production endpoint has been approved. Never accept arbitrary
    // hostname strings from the environment, CLI, installer or renderer.
    let host = match std::env::var_os("RX_ACCOUNT_DISTRIBUTION") {
        None => "",
        Some(v) if v == "hosted-y01" && std::env::var("GITHUB_ACTIONS").as_deref() == Ok("true")
            && std::env::var("RUNNER_ENVIRONMENT").as_deref() == Ok("github-hosted") => "player.routerx.test",
        Some(_) => panic!("unsupported account distribution"),
    };
    println!("cargo:rustc-env=RX_EMBEDDED_ACCOUNT_HOST={host}");
    tauri_build::build()
}
