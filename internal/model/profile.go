// Package model owns the versioned model profile registry and the single
// prompt-rendering implementation used for the gateway-owned raw path.
package model

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Profile pins everything that affects prompt bytes or tool syntax.
type Profile struct {
	ID                string `yaml:"id"`
	Family            string `yaml:"family"`
	Revision          string `yaml:"revision"`
	TokenizerRevision string `yaml:"tokenizer_revision"`
	ContextLimit      int    `yaml:"context_limit"`
	ToolSyntax        string `yaml:"tool_syntax"`
	Parser            string `yaml:"parser"`
	ChatTemplate      string `yaml:"chat_template"`
	ChatTemplateSHA   string `yaml:"chat_template_sha256"`
	BackendModel      string `yaml:"backend_model,omitempty"`
	// HistoryToolArguments controls raw-path assistant tool-call history: an
	// object (default) or an encoded JSON string. It is experimental and
	// must be selected per model profile; Q2 showed the representation can
	// change model behaviour.
	HistoryToolArguments string `yaml:"history_tool_arguments,omitempty"`

	Capabilities ProfileCapabilities `yaml:"capabilities"`
	Recovery     ProfileRecovery     `yaml:"recovery"`

	Notes []string `yaml:"notes,omitempty"`

	dir string
}

type ProfileCapabilities struct {
	NativeToolParsing bool `yaml:"native_tool_parsing"`
	StructuredOutput  bool `yaml:"structured_output"`
	RawCompletion     bool `yaml:"raw_completion"`
	ParallelToolCalls bool `yaml:"parallel_tool_calls"`
	Reasoning         bool `yaml:"reasoning"`
	Tokenize          bool `yaml:"tokenize"`
}

type ProfileRecovery struct {
	AllowRepair       bool          `yaml:"allow_repair"`
	AllowRegeneration bool          `yaml:"allow_regeneration"`
	MaxRegenerations  int           `yaml:"max_regenerations"`
	Repair            RepairProfile `yaml:"repair"`
}

type RepairProfile struct {
	EscapeControlChars  bool `yaml:"escape_control_chars"`
	RemoveTrailingComma bool `yaml:"remove_trailing_comma"`
	CloseContainers     bool `yaml:"close_containers"`
	MaxClosers          int  `yaml:"max_closers"`
}

// Registry is an immutable set of loaded profiles.
type Registry struct {
	byID map[string]*Profile
	dir  string
}

// LoadRegistry reads every *.yaml in dir, verifies template digests, and
// returns the registry. Duplicate IDs are an error.
func LoadRegistry(dir string) (*Registry, error) {
	r := &Registry{byID: map[string]*Profile{}, dir: dir}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("model profiles: %w", err)
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		path := filepath.Join(dir, e.Name(), "profile.yaml")
		if _, err := os.Stat(path); err != nil {
			continue
		}
		p, err := loadProfile(path)
		if err != nil {
			return nil, err
		}
		if p.ID == "" {
			return nil, fmt.Errorf("%s: id is required", path)
		}
		if _, dup := r.byID[p.ID]; dup {
			return nil, fmt.Errorf("duplicate model profile %q", p.ID)
		}
		if err := p.VerifyTemplate(); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		r.byID[p.ID] = p
	}
	if len(r.byID) == 0 {
		return nil, fmt.Errorf("model profiles: no profiles found in %s", dir)
	}
	return r, nil
}

func loadProfile(path string) (*Profile, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	dec := yaml.NewDecoder(f)
	dec.KnownFields(true)
	var p Profile
	if err := dec.Decode(&p); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	switch p.HistoryToolArguments {
	case "", "object", "encoded":
	default:
		return nil, fmt.Errorf("%s: history_tool_arguments must be object or encoded", path)
	}
	p.dirSet(filepath.Dir(path))
	return &p, nil
}

func (p *Profile) dirSet(d string) { p.dir = d }

func (p *Profile) Dir() string { return p.dir }

// VerifyTemplate checks that the pinned template file matches the digest.
func (p *Profile) VerifyTemplate() error {
	if p.ChatTemplate == "" {
		return nil
	}
	path := filepath.Join(p.Dir(), p.ChatTemplate)
	b, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("chat template: %w", err)
	}
	sum := sha256.Sum256(b)
	got := hex.EncodeToString(sum[:])
	if p.ChatTemplateSHA == "" {
		return fmt.Errorf("chat_template_sha256 is required when chat_template is set")
	}
	if !strings.EqualFold(got, p.ChatTemplateSHA) {
		return fmt.Errorf("chat template digest mismatch: got %s want %s", got, p.ChatTemplateSHA)
	}
	return nil
}

func (r *Registry) Get(id string) (*Profile, bool) {
	p, ok := r.byID[id]
	return p, ok
}

func (r *Registry) IDs() []string {
	out := make([]string, 0, len(r.byID))
	for id := range r.byID {
		out = append(out, id)
	}
	return out
}

// Renderer is the single owner of prompt rendering for a profile. In the
// native-backend path the backend owns rendering; the gateway must not call
// this renderer for the same request.
type Renderer interface {
	Name() string
	RenderRequest(msgs []ChatMessage, tools []ToolSpec, addGenerationPrompt bool) (string, error)
}

// ChatMessage is the renderer's minimal message view. It is converted from
// AgentIR by the caller to keep this package free of protocol cycles.
type ChatMessage struct {
	Role       string
	Content    string
	ToolCalls  []RenderedToolCall
	ToolCallID string
}

type RenderedToolCall struct {
	Name      string
	Arguments []byte // JSON object text
}

type ToolSpec struct {
	Name        string
	Description string
	Parameters  []byte
	Strict      bool
}

// NewRenderer returns the pinned renderer for a profile.
func NewRenderer(p *Profile) (Renderer, error) {
	switch p.Family {
	case "qwen2.5":
		return &qwen25Renderer{profile: p}, nil
	default:
		return nil, fmt.Errorf("no gateway-owned renderer for model family %q (use a native backend parser/renderer)", p.Family)
	}
}
