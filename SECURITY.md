# security

report a vulnerability privately through github security advisories on this repository, or open an issue without exploit details.

- the release binary makes no network requests.
- removal is limited by `internal/guard` and the hashed plan.
- do not test destructive paths on a real home, use `ARCH_CLEAR_HOME` with a marked temp sandbox.
