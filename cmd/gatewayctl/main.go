package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/model"
	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/schema"
	"github.com/yashlabs-opensource/baton/internal/version"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "render":
		err = render(os.Args[2:])
	case "validate":
		err = validate(os.Args[2:])
	case "configcheck":
		err = configCheck(os.Args[2:])
	case "profiles":
		err = profiles(os.Args[2:])
	case "parse":
		err = parseCommand(os.Args[2:])
	case "version":
		fmt.Println("batonctl", version.String())
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `batonctl <command>

Commands:
  render       Render the pinned prompt template for an OpenAI chat request
  validate     Validate tool arguments against a JSON Schema
  configcheck  Parse and validate a gateway config
  profiles     List loaded model profiles
  version      Print version`)
}

func render(args []string) error {
	fs := flag.NewFlagSet("render", flag.ContinueOnError)
	dir := fs.String("profiles", "profiles/models", "model profiles directory")
	modelID := fs.String("model", "qwen2.5-0.5b-instruct", "model profile ID")
	reqPath := fs.String("request", "", "OpenAI chat request JSON file (- for stdin)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *reqPath == "" {
		return fmt.Errorf("-request is required")
	}
	reg, err := model.LoadRegistry(*dir)
	if err != nil {
		return err
	}
	profile, ok := reg.Get(*modelID)
	if !ok {
		return fmt.Errorf("profile %q not found", *modelID)
	}
	rend, err := model.NewRenderer(profile)
	if err != nil {
		return err
	}
	var body []byte
	if *reqPath == "-" {
		body, err = io.ReadAll(os.Stdin)
	} else {
		body, err = os.ReadFile(*reqPath)
	}
	if err != nil {
		return err
	}
	wire, err := protocol.DecodeOpenAIChatRequest(body)
	if err != nil {
		return err
	}
	ir, err := wire.ToAgentIR()
	if err != nil {
		return err
	}
	msgs := make([]model.ChatMessage, 0, len(ir.Messages))
	for _, m := range ir.Messages {
		cm := model.ChatMessage{Role: string(m.Role), Content: m.Text()}
		for _, tc := range m.ToolCalls {
			cm.ToolCalls = append(cm.ToolCalls, model.RenderedToolCall{Name: tc.Name, Arguments: tc.Arguments})
		}
		msgs = append(msgs, cm)
	}
	tools := make([]model.ToolSpec, 0, len(ir.Tools))
	for _, t := range ir.Tools {
		tools = append(tools, model.ToolSpec{Name: t.Name, Description: t.Description, Parameters: t.Parameters, Strict: t.Strict})
	}
	out, err := rend.RenderRequest(msgs, tools, true)
	if err != nil {
		return err
	}
	fmt.Print(out)
	return nil
}

func validate(args []string) error {
	fs := flag.NewFlagSet("validate", flag.ContinueOnError)
	schemaPath := fs.String("schema", "", "JSON Schema file")
	argsPath := fs.String("args", "", "tool arguments JSON file")
	reqPath := fs.String("request", "", "alternatively, an OpenAI request with tools; validates -tool")
	toolName := fs.String("tool", "", "tool name to look up in -request")
	if err := fs.Parse(args); err != nil {
		return err
	}
	var sc *schema.Schema
	if *reqPath != "" {
		body, err := os.ReadFile(*reqPath)
		if err != nil {
			return err
		}
		wire, err := protocol.DecodeOpenAIChatRequest(body)
		if err != nil {
			return err
		}
		var found []byte
		for _, t := range wire.Tools {
			if t.Function.Name == *toolName {
				found = t.Function.Parameters
			}
		}
		if found == nil {
			return fmt.Errorf("tool %q not found", *toolName)
		}
		sc, err = schema.Compile(found)
		if err != nil {
			return err
		}
	} else {
		if *schemaPath == "" {
			return fmt.Errorf("-schema or -request is required")
		}
		raw, err := os.ReadFile(*schemaPath)
		if err != nil {
			return err
		}
		sc, err = schema.Compile(raw)
		if err != nil {
			return err
		}
	}
	if *argsPath == "" {
		return fmt.Errorf("-args is required")
	}
	raw, err := os.ReadFile(*argsPath)
	if err != nil {
		return err
	}
	violations, err := sc.ValidateJSON(raw)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(map[string]any{"valid": len(violations) == 0, "violations": violations})
}

func configCheck(args []string) error {
	fs := flag.NewFlagSet("configcheck", flag.ContinueOnError)
	path := fs.String("config", "configs/baton.yaml", "config path")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg, err := controlplane.LoadStructure(*path)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(map[string]any{
		"valid": true, "model": cfg.Model.ID, "backend": cfg.Backend.Name,
		"execution": cfg.Model.Execution, "mode": cfg.Reliability.Mode,
	})
}

func profiles(args []string) error {
	fs := flag.NewFlagSet("profiles", flag.ContinueOnError)
	dir := fs.String("profiles", "profiles/models", "profiles dir")
	if err := fs.Parse(args); err != nil {
		return err
	}
	reg, err := model.LoadRegistry(*dir)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(map[string]any{"profiles": reg.IDs()})
}
