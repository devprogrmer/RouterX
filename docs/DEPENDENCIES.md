# Dependency inventory

Direct Rust dependencies are Tokio (MIT), Quinn (MIT or Apache-2.0), rustls (Apache-2.0, MIT or ISC), bytes (MIT), and ring (mixed permissive components, preserve its full LICENSE). Provisional inventory only. Reconcile all resolved versions and notices against the lockfile, generate SBOM and audit advisories before release. No external tunnel project code included. GitHub-maintained checkout, cache and upload-artifact actions run only in CI. Third-party skill content is not included in product code.
TLS provider changed to aws-lc-rs (Apache-2.0 or ISC, inspect bundled AWS-LC notices). Native compilation only on hosted CI.
Go control plane uses gRPC-Go (Apache-2.0) and Go protobuf (BSD-3-Clause). CI provisions protoc and generates bindings. Review generated dependency graph and notices before packaging.
Windows discovery uses windows-service 0.8.1 and sysinfo 0.37.2 with process features only. Verify notices and dependency audit before redistribution.
Desktop uses Tauri v2, React, TypeScript, Vite, Tailwind, Lucide, Playwright and bundled Vazirmatn/Space Grotesk variable fonts. Review full lockfile licenses and distribute font notices before production.
TCP stream adapter uses tokio-rustls with the same explicit AWS-LC provider.
