fn main() {
    println!("cargo:rerun-if-changed=native/wfp.cpp");
    cc::Build::new()
        .cpp(true)
        .file("native/wfp.cpp")
        .compile("rxwfp");
    println!("cargo:rustc-link-lib=fwpuclnt");
    println!("cargo:rustc-link-lib=ole32");
    println!("cargo:rustc-link-lib=advapi32");
}

