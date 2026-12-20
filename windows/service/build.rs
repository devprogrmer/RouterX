fn main() {
    println!("cargo:rerun-if-changed=native/logon.hpp");
    println!("cargo:rerun-if-changed=native/wfp.cpp");
    println!("cargo:rerun-if-changed=native/control.cpp");
    cc::Build::new()
        .cpp(true)
        .file("native/wfp.cpp")
        .file("native/control.cpp")
        .compile("rxwfp");
    println!("cargo:rustc-link-lib=fwpuclnt");
    println!("cargo:rustc-link-lib=ole32");
    println!("cargo:rustc-link-lib=advapi32");
}
