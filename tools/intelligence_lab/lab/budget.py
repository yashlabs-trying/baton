"""Resource-budget controller.

Every physical model attempt goes through BudgetController.admit()/record().
Without an authorization file only the in-process mock endpoint is allowed.

Authorization file (JSON), written by the person who owns the resources:
{
  "authorized_by": "name", "confirm": "I authorize this resource use", "expires": "2026-12-31T00:00:00Z",
  "endpoints": {"direct": "http://127.0.0.1:18000/v1", ...},      # arm -> base URL
  "models": ["qwen2.5-7b-instruct-awq", "google/gemini-3.1-flash-lite"],
  "max_physical_calls": 4000, "max_prompt_tokens": 12000000, "max_completion_tokens": 1500000,
  "max_inr": 400.0,
  "prices_inr_per_token": {"google/gemini-3.1-flash-lite": {"in": 0.0000231, "out": 0.000139}}
}
A missing price for a hosted model means its spend cannot be bounded, so it is refused.
Local GPU models are priced at 0 per token; GPU rental is bounded by wall time outside this file.
"""
import datetime as dt
import json
import threading


class BudgetExceeded(RuntimeError):
    pass


class NotAuthorized(RuntimeError):
    pass


class BudgetController:
    def __init__(self, authorization=None, ledger_path=None, local_models=()):
        self.auth = authorization
        self.local = set(local_models)
        self.lock = threading.Lock()
        self.calls = self.ptok = self.ctok = 0
        self.inr = 0.0
        self.ledger = open(ledger_path, "a", encoding="utf-8") if ledger_path else None

    @classmethod
    def from_file(cls, path, ledger_path=None, local_models=()):
        auth = json.load(open(path, encoding="utf-8")) if path else None
        return cls(auth, ledger_path, local_models)

    def check_endpoint(self, arm, base_url, model):
        if base_url == "mock://":
            return
        if not self.auth:
            raise NotAuthorized("no authorization file: only the mock endpoint may be used")
        who = str(self.auth.get("authorized_by", ""))
        if not who or who.startswith("<") or self.auth.get("confirm") != "I authorize this resource use":
            raise NotAuthorized("authorization is a template or unconfirmed (authorized_by and confirm are required)")
        exp = self.auth.get("expires")
        if exp and dt.datetime.now(dt.timezone.utc) > dt.datetime.fromisoformat(exp.replace("Z", "+00:00")):
            raise NotAuthorized("authorization expired")
        if self.auth.get("endpoints", {}).get(arm) != base_url:
            raise NotAuthorized("endpoint for arm %s not authorized" % arm)
        if model not in self.auth.get("models", []):
            raise NotAuthorized("model %s not authorized" % model)
        if model not in self.local and model not in self.auth.get("prices_inr_per_token", {}):
            raise NotAuthorized("no price for hosted model %s: spend cannot be bounded" % model)

    def admit(self, model, prompt_tokens_estimate, max_tokens):
        """Refuse a call that could push any counter past its ceiling (worst case: full max_tokens)."""
        with self.lock:
            a = self.auth or {}
            if self.calls + 1 > a.get("max_physical_calls", 10 ** 9 if not self.auth else 0):
                raise BudgetExceeded("physical call ceiling")
            if self.auth:
                if self.ptok + prompt_tokens_estimate > a["max_prompt_tokens"]:
                    raise BudgetExceeded("prompt token ceiling")
                if self.ctok + max_tokens > a["max_completion_tokens"]:
                    raise BudgetExceeded("completion token ceiling")
                if self.inr + self._price(model, prompt_tokens_estimate, max_tokens) > a["max_inr"]:
                    raise BudgetExceeded("INR ceiling")
            self.calls += 1  # reserve the attempt; record() settles tokens

    def _price(self, model, p, c):
        if model in self.local or not self.auth:
            return 0.0
        pr = self.auth["prices_inr_per_token"][model]
        return p * pr["in"] + c * pr["out"]

    def record(self, attempt):
        """attempt: dict with arm, model, prompt_tokens, completion_tokens, cached_tokens, status, ..."""
        with self.lock:
            self.ptok += attempt.get("prompt_tokens") or 0
            self.ctok += attempt.get("completion_tokens") or 0
            self.inr += self._price(attempt["model"], attempt.get("prompt_tokens") or 0, attempt.get("completion_tokens") or 0)
            attempt = dict(attempt, budget_after={"calls": self.calls, "prompt_tokens": self.ptok,
                                                  "completion_tokens": self.ctok, "inr": round(self.inr, 6)})
            if self.ledger:
                self.ledger.write(json.dumps(attempt, sort_keys=True) + "\n")
                self.ledger.flush()
        return attempt

    def snapshot(self):
        return {"calls": self.calls, "prompt_tokens": self.ptok, "completion_tokens": self.ctok, "inr": round(self.inr, 6)}
