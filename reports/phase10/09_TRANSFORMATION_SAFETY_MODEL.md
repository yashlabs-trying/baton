# 09: Transformation safety model

Full matrix: `evidence/transformation_capability_matrix.json`.

**Class C (generation relaxation with original enforcement).** Let O be the
set of instances the original schema accepts, and G the set the generation
schema accepts. Removing root `additionalProperties:false` gives O ⊂ G:

- Every o in O is also in G. The only removed assertion forbids
  undeclared top-level keys, and o has none.
- G \ O is exactly the objects that are valid apart from extra top-level
  keys. The original validator rejects each of them (`schema_additional`).
- So the generation schema never excludes an original-valid call, and the
  delivered set equals G ∩ O = O.

`TestRelaxationIsSupersetAndOriginalStillRejects` checks representative
instances, including real and literal newlines and Windows paths. This is a
property test, not a formal proof over every schema. The gate restricts
application to schemas where the argument above holds for this validator:
an object root, no root `$ref`, and no unenforced keyword.

**Provider guarantees:** on the evidenced runtime there is no grammar, so
nothing provider-side changes. Where a grammar would exist (`required`, a
named tool, `strict`), MASI abstains. Gateway validation does not stand in
for constrained decoding.

**Not implemented (class D):** recursive removal, `strict` stripping, any
rewrite of escape sequences, and any change to model output.
