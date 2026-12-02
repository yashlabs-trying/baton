# GPT-6 Luna competitive diagnosis

- Same request, `temperature:0`: Direct 200; Baton 200; LiteLLM **400** (`openai/gpt-6-luna doesn't support temperature=0 while reasoning is active`).
- This is LiteLLM parameter validation for the model, not an AICredits outage or Baton defect.
- It is not used as a manufactured advantage; an equivalent supported LiteLLM configuration (temperature=1 or reasoning_effort none) might pass.
- Fair conclusion: LiteLLM is stricter here; Baton/AICredits accept a configuration LiteLLM rejects.
