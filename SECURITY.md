# Security notes

This unofficial launcher runs a remotely accessible agent under the current Windows account. Only authorize trusted clients and review their permissions. Do not run elevated unless independently required and understood.

The launcher downloads the bootstrap from immutable upstream revision `db3430f23c1fd487f66412e93f7022b8c34ccd6f` and checks SHA-256 `a2370cb6aa9cdb8fb3b0fd9e62e2ed555ebc6d1e6d9dc6b0e4979f940dfdc5f6` before execution. It replaces the reviewed bootstrap's agent references with `@wonderwhy-er/desktop-commander@0.3.6` after verification. Failure aborts startup. This pins the requested top-level package, not every transitive dependency, upstream self-update behavior, or the Node installer (which upstream selects dynamically and checks against its manifest). This is not a full supply-chain audit. Windows acceptance testing and independent raw-download hash confirmation are required before release.

Remote challenge-response confirms a client-assisted read/write round trip, not cryptographic attestation. Never copy the response locally. The launcher adds no network listener or account credentials. Challenge files are short-lived; local processes with access can imitate responses.

Keep local application data private. Review diagnostic exports before sharing. Report vulnerabilities privately to the repository owner once a reporting channel is established; do not post credentials or live challenge tokens in issues.

RC3 uses UTF-16LE encoded PowerShell arguments and hashes the same bytes it decodes for execution. Fixed failure stage labels are recorded instead of raw console output. The owner independently confirmed the upstream raw file hash on Windows; The owner reported 9/9 RC3 runtime tests passed and the isolated negative test returned exit 41. GitHub CI remains pending.
