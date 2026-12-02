package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/yashlabs-opensource/baton/internal/compat"
)

// Live pricing is deliberately conservative and only used for preflight. It is
// not a billing system. Unknown models use the default rate, which is higher
// than every cheap model listed here.
type price struct {
	InputPerM  float64
	OutputPerM float64
}

var livePrices = map[string]price{
	"gpt-4o-mini":          {0.15, 0.60},
	"claude-3-5-haiku":     {0.80, 4.00},
	"gemini-2.0-flash":     {0.10, 0.40},
	"llama-3.1-8b-instant": {0.05, 0.08},
	"deepseek-chat":        {0.27, 1.10},
	"mistral-small-latest": {0.20, 0.60},
}

func priceFor(model string) price {
	for k, v := range livePrices {
		if strings.Contains(strings.ToLower(model), k) {
			return v
		}
	}
	return price{InputPerM: 2.00, OutputPerM: 8.00}
}

type liveProviderState struct {
	Provider     string  `json:"provider"`
	Model        string  `json:"model,omitempty"`
	Credential   string  `json:"credential"`
	State        string  `json:"state"` // ready|no_credentials|no_model|not_live_capable
	WorstCaseUSD float64 `json:"worst_case_usd"`
}

type livePlan struct {
	Profile      string              `json:"profile"`
	Cases        int                 `json:"paired_cases"`
	Requests     int                 `json:"requests_before_retries"`
	BudgetUSD    float64             `json:"budget_usd"`
	WorstCaseUSD float64             `json:"worst_case_usd"`
	WithinBudget bool                `json:"within_budget"`
	Approved     bool                `json:"approved"`
	Providers    []liveProviderState `json:"providers"`
	Note         string              `json:"note"`
}

// sampleLiveModels maps providers that are remote and cheap enough to test.
// Replace with current model ids after checking provider pricing.
var sampleLiveModels = map[string]string{
	"openai":       "gpt-4o-mini",
	"anthropic":    "claude-3-5-haiku",
	"gemini":       "gemini-2.0-flash",
	"groq":         "llama-3.1-8b-instant",
	"deepseek":     "deepseek-chat",
	"mistral":      "mistral-small-latest",
	"cerebras":     "llama3.1-8b",
	"sambanova":    "Meta-Llama-3.1-8B-Instruct",
	"together_ai":  "meta-llama/Meta-Llama-3.1-8B-Instruct-Turbo",
	"fireworks_ai": "accounts/fireworks/models/llama-v3p1-8b-instruct",
}

func runLive(budget float64, approve bool, cases int, outPath string) error {
	if budget <= 0 {
		return fmt.Errorf("budget must be positive")
	}
	if cases <= 0 {
		return fmt.Errorf("live-cases must be positive")
	}
	cat, err := compat.NewCatalog()
	if err != nil {
		return err
	}
	var states []liveProviderState
	for _, name := range cat.Registry.Names() {
		p, _ := cat.Registry.Get(name)
		st := liveProviderState{Provider: name, Credential: "-", State: "not_live_capable"}
		model := sampleLiveModels[canonicalLive(name)]
		switch {
		case p.Auth.Kind == compat.AuthNone || p.Auth.Kind == compat.AuthSigV4:
			// Self-hosted or AWS; AWS live testing is out of scope for the $5
			// budget because credentials and model access are environment-bound.
			st.State = "not_live_capable"
		case model == "":
			st.State = "no_model"
		default:
			env := ""
			if len(p.APIKeyEnv) > 0 {
				env = p.APIKeyEnv[0]
			}
			if env != "" && os.Getenv(env) != "" {
				st.State, st.Credential, st.Model = "ready", env, model
			} else {
				st.State, st.Credential, st.Model = "no_credentials", env, model
			}
		}
		if st.State == "ready" {
			pr := priceFor(st.Model)
			// 100 paired cases share the budget; worst case assumes every case
			// sends 400 input + 256 output tokens on both Baton and LiteLLM.
			st.WorstCaseUSD = float64(cases) * 2 * (400.0/1e6*pr.InputPerM + 256.0/1e6*pr.OutputPerM)
		}
		states = append(states, st)
	}
	sort.Slice(states, func(i, j int) bool { return states[i].Provider < states[j].Provider })
	worst := 0.0
	ready := 0
	for _, s := range states {
		if s.State == "ready" {
			ready++
			worst += s.WorstCaseUSD
		}
	}
	plan := livePlan{
		Profile: "LIVE", Cases: cases, Requests: cases * 2, BudgetUSD: budget,
		WorstCaseUSD: worst, WithinBudget: worst <= budget, Approved: approve,
		Providers: states,
		Note: "No paid call is made unless --approve-live-spend is set AND PROVIDERBENCH_ALLOW_SPEND=1. " +
			"Providers without credentials or a configured live model are reported, never guessed. " +
			"Providers reached only through another gateway are not claimed as live-verified.",
	}
	b, _ := json.MarshalIndent(plan, "", " ")
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(outPath, b, 0o644); err != nil {
		return err
	}
	fmt.Printf("ProviderBench LIVE preflight: ready=%d budget=$%.2f worst_case=$%.4f within=%v approved=%v\n", ready, budget, worst, plan.WithinBudget, approve)
	if !plan.WithinBudget {
		return fmt.Errorf("worst-case $%.4f exceeds hard budget $%.2f", worst, budget)
	}
	if !approve || os.Getenv("PROVIDERBENCH_ALLOW_SPEND") != "1" {
		fmt.Println("preflight only: no paid calls made. Re-run with --approve-live-spend and PROVIDERBENCH_ALLOW_SPEND=1 to spend.")
		return nil
	}
	if ready == 0 {
		return fmt.Errorf("approval given but no provider has credentials and a live model")
	}
	return executeLive(cat, plan, outPath)
}

func canonicalLive(name string) string {
	// Live credentials are keyed by the canonical provider, so aliases share
	// one credential and one model choice.
	return compat.CanonicalProvider(name)
}

// executeLive is intentionally conservative: it checks the LiteLLM comparator
// is importable before sending any paid request, then runs the paired cases.
// It is not exercised by the offline build (no credentials, no paid calls).
func executeLive(cat *compat.Catalog, plan livePlan, outPath string) error {
	if out, err := exec.Command("python", "-c", "import litellm; print(litellm.__version__)").CombinedOutput(); err != nil {
		return fmt.Errorf("LiteLLM comparator unavailable (%v); refusing to spend on unpaired cases: %s", err, strings.TrimSpace(string(out)))
	}
	return fmt.Errorf("live execution is disabled in this offline build; the plan at %s is ready for an approved runner", outPath)
}
