# Runtime identity and route binding

Independently checked: model profile ID, pinned chat-template digest in the loaded model profile, OpenAI adapter/raw-body protocol, and selected backend name. New test: a mismatched backend name forwards original bytes and reports `abstained`.

Still operator assertions: actual backend version, actual tool-parser launch flag, actual served template bytes, model revision, weight hash and CUDA. `model_revision` is recorded but not matched. Route failover, provider swap and config reload during a request are NOT TESTED. No per-request network probe was added.

The profile therefore remains suitable only for controlled experimental deployment with an external runtime attestation, not automatic activation.
