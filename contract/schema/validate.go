package schema

import (
	"bytes"
	"fmt"
	"slices"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// BaseURL is the stable identifier prefix for normative schema files.
const BaseURL = "https://latentlink.github.io/linkport/schemas/"

// SchemaNames returns the sorted names of the bundled normative schemas.
func Names() []string {
	return slices.Clone(schemaNames)
}

// SchemaBytes returns a copy of the named bundled schema document.
func Bytes(name string) ([]byte, bool) {
	raw, ok := schemaBundle[name]
	if !ok {
		return nil, false
	}
	return []byte(raw), true
}

// Validator validates JSON documents against the bundled Linkport schemas.
// It is safe for concurrent use after construction.
type Validator struct {
	schemas map[string]*jsonschema.Schema
}

// NewValidator compiles all bundled schemas using only local schema data.
func NewValidator() (*Validator, error) {
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()

	for _, name := range schemaNames {
		doc, err := jsonschema.UnmarshalJSON(strings.NewReader(schemaBundle[name]))
		if err != nil {
			return nil, fmt.Errorf("decoding bundled schema %s: %w", name, err)
		}
		if err := compiler.AddResource(BaseURL+name, doc); err != nil {
			return nil, fmt.Errorf("adding bundled schema %s: %w", name, err)
		}
	}

	compiled := make(map[string]*jsonschema.Schema, len(schemaNames))
	for _, name := range schemaNames {
		schema, err := compiler.Compile(BaseURL + name)
		if err != nil {
			return nil, fmt.Errorf("compiling bundled schema %s: %w", name, err)
		}
		compiled[name] = schema
	}
	return &Validator{schemas: compiled}, nil
}

// Validate validates a JSON document against the named schema.
func (v *Validator) Validate(schemaName string, data []byte) error {
	if v == nil {
		return fmt.Errorf("validating against %s: nil validator", schemaName)
	}
	schema, ok := v.schemas[schemaName]
	if !ok {
		return fmt.Errorf("validating document: unknown schema %q", schemaName)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("decoding %s document: %w", schemaName, err)
	}
	if err := schema.Validate(doc); err != nil {
		return fmt.Errorf("validating %s document: %w", schemaName, err)
	}
	return nil
}
