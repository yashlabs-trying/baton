# Security and trust

- Baton no-auth and wrong-key requests returned 401; unknown model returned 400.
- Unknown top-level field `foo` returned 400 in Baton; direct and LiteLLM returned 200. This is an interoperability/adoption difference, not a security defect.
- Credentials remained in headers and were not printed or committed. No cross-provider forwarding test to an attacker endpoint was performed.
- Local prior evidence: 127 tests, race clean, fuzz 1.18M, tenant isolation, duplicate-key/trailing-garbage rejection.
- No external security audit.
