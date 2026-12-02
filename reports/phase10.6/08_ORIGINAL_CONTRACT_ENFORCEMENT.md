# Original-contract enforcement

Local top-level tests still pass: extra properties under a relaxed generation schema are rejected before delivery; a parallel batch with one invalid member delivers nothing; the disabled path is unchanged. The nested-ref and collision cases now match the oracle, so the previous false acceptance/false rejection classes are closed for those fixtures.

The delivered arguments are the validated bytes; Baton does not delete extra fields or invent missing required fields. It also does not rewrite literal escapes. The remaining limitation is explicit: unsupported keywords/refs are not enforced by design and MASI abstains on them.

No live downstream executor claim is made. A rejected call is not evidence that an external tool did not execute; the gateway only knows what it delivered.
