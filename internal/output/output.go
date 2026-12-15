package output

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"go.yaml.in/yaml/v3"
)

type Format int

const (
	FormatJSON Format = iota
	FormatYAML
)

type Printer struct {
	writer io.Writer
	format Format
	quiet  bool
}

func New(format Format, quiet bool) *Printer {
	return &Printer{writer: os.Stdout, format: format, quiet: quiet}
}

// setBlockStyle clears explicit styles on a YAML node tree so collections are
// emitted in block style instead of the flow style inherited from JSON input.
func setBlockStyle(n *yaml.Node) {
	n.Style = 0
	for _, child := range n.Content {
		setBlockStyle(child)
	}
}

func (p *Printer) Print(v any) error {
	if p.quiet {
		return nil
	}

	if p.format == FormatJSON {
		enc := json.NewEncoder(p.writer)
		enc.SetIndent("", "  ")

		err := enc.Encode(v)
		if err != nil {
			return fmt.Errorf("json encode %w", err)
		}
	}
	if p.format == FormatYAML {
		// Round-trip through JSON so YAML keys match the JSON contract
		// (struct fields only carry `json` tags; yaml.v3 would otherwise
		// lowercase field names and drop underscores). Decoding into a
		// yaml.Node keeps the JSON key order instead of sorting map keys.
		data, err := json.Marshal(v)
		if err != nil {
			return fmt.Errorf("yaml encode: %w", err)
		}

		var node yaml.Node
		if err := yaml.Unmarshal(data, &node); err != nil {
			return fmt.Errorf("yaml encode: %w", err)
		}
		// JSON input parses as flow style; switch collections back to block
		// style so the output looks like regular YAML.
		setBlockStyle(&node)

		enc := yaml.NewEncoder(p.writer)
		defer enc.Close()

		if err := enc.Encode(&node); err != nil {
			return fmt.Errorf("yaml encode: %w", err)
		}
	}

	return nil
}
