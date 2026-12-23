fn main() {
    println!("cargo:rerun-if-changed=native/device.cpp");
    println!("cargo:rustc-link-lib=ncrypt");
    println!("cargo:rustc-link-lib=crypt32");
    println!("cargo:rerun-if-changed=native/logon.hpp");
    println!("cargo:rerun-if-changed=native/driver.hpp");
    println!("cargo:rerun-if-changed=native/redirect.hpp");
    println!("cargo:rerun-if-changed=native/datagram.hpp");
    for header in ["keys.h", "policy.h", "proxy.h", "redirect_info.h", "stage.h"] {
        println!("cargo:rerun-if-changed=../driver/{header}");
    }
    println!("cargo:rerun-if-changed=native/wfp.cpp");
    println!("cargo:rerun-if-changed=native/control.cpp");
    cc::Build::new()
        .cpp(true)
        .flag_if_supported("/EHsc")
        .file("native/wfp.cpp")
        .file("native/control.cpp")
        .file("native/device.cpp")
        .compile("rxwfp");
    println!("cargo:rustc-link-lib=fwpuclnt");
    println!("cargo:rustc-link-lib=ole32");
    println!("cargo:rustc-link-lib=advapi32");
    println!("cargo:rustc-link-lib=wintrust");
    println!("cargo:rustc-link-lib=version");
    println!("cargo:rustc-link-lib=ws2_32");
}
