import json, os
providers = {
 "openai": ["OPENAI_API_KEY"],
 "anthropic": ["ANTHROPIC_API_KEY"],
 "gemini": ["GEMINI_API_KEY", "GOOGLE_API_KEY"],
 "deepseek": ["DEEPSEEK_API_KEY"],
 "groq": ["GROQ_API_KEY"],
 "cerebras": ["CEREBRAS_API_KEY"],
 "mistral": ["MISTRAL_API_KEY"],
 "together_ai": ["TOGETHER_API_KEY", "TOGETHER_AI_API_KEY"],
 "fireworks_ai": ["FIREWORKS_API_KEY"],
 "openrouter": ["OPENROUTER_API_KEY"],
 "cohere": ["COHERE_API_KEY"],
}
rows = []
for name, envs in providers.items():
    present = [e for e in envs if os.environ.get(e)]
    rows.append({"provider": name, "env_names": envs, "present": bool(present),
                 "present_env_names": present, "secrets_printed": False})
out = {"checked_at": "2026-12-01", "credentials_present": sum(1 for r in rows if r["present"]),
       "providers": rows, "budget_usd": 5.0, "authorized": False,
       "note": "Presence only; values are never read or printed."}
open("reports/qualification3/evidence/live_credential_preflight.json", "w").write(json.dumps(out, indent=1))
print(json.dumps(out, indent=1))
