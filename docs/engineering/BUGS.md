# Defects

No test evidence at initialization. Release blocked pending implementation and qualification. Record reproducer, severity, fix and recheck here.
- CP-1 Windows PowerShell File.Replace failed on second checkpoint with null backup. Used NullString.Value and observed two consecutive metadata saves succeed.
- NET-1 deprecated implicit TLS builders blocked CI at 509e544. Explicit provider and protocol selected, pending rerun.
- NET-1 continued at c2ee262. Explicit provider removed builder warnings but rustls deprecated its ring provider. Switching TLS to AWS-LC, retain ring for Ed25519 verification.
- NET-1 resolved in 49003234097 with explicit AWS-LC provider. Strict warnings remain errors.
