package schema

import (
	json "encoding/json/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	fixturesDir  = "../../schemas/fixtures"
	draft202012  = "https://json-schema.org/draft/2020-12/schema"
	schemaSuffix = ".schema.json"
)

func TestSchemaCatalog(t *testing.T) {
	validator, err := NewValidator()
	if err != nil {
		t.Fatalf("NewValidator() error = %v", err)
	}

	names := Names()
	if len(names) == 0 {
		t.Fatal("Names() returned no schemas")
	}
	if !slices.IsSorted(names) {
		t.Fatalf("Names() not sorted: %v", names)
	}

	entries, err := os.ReadDir(fixturesDir)
	if err != nil {
		t.Fatalf("reading fixtures dir: %v", err)
	}
	var fixtureSchemas []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		fixtureSchemas = append(fixtureSchemas, entry.Name()+schemaSuffix)
	}

	wantNames := slices.Clone(names)
	slices.Sort(fixtureSchemas)
	if !slices.Equal(fixtureSchemas, wantNames) {
		t.Fatalf("fixture directories = %v, schema names = %v", fixtureSchemas, wantNames)
	}

	for _, name := range names {
		data, ok := Bytes(name)
		if !ok || len(data) == 0 {
			t.Errorf("Bytes(%q) missing or empty", name)
			continue
		}
		if !strings.Contains(string(data), draft202012) {
			t.Errorf("%s does not declare %s", name, draft202012)
		}

		dir := strings.TrimSuffix(name, schemaSuffix)
		for _, kind := range []string{"valid", "invalid"} {
			files := jsonFiles(t, filepath.Join(fixturesDir, dir, kind))
			if len(files) == 0 {
				t.Errorf("%s has no %s fixtures", dir, kind)
			}
		}
	}

	if _, ok := Bytes("missing.schema.json"); ok {
		t.Error("Bytes() reported missing schema as present")
	}
	if err := validator.Validate("missing.schema.json", []byte(`{}`)); err == nil {
		t.Error("Validate() with unknown schema returned nil error")
	}
}

func TestValidateFixtures(t *testing.T) {
	validator, err := NewValidator()
	if err != nil {
		t.Fatalf("NewValidator() error = %v", err)
	}

	for _, schemaName := range Names() {
		dir := strings.TrimSuffix(schemaName, schemaSuffix)
		t.Run(dir, func(t *testing.T) {
			for _, file := range jsonFiles(t, filepath.Join(fixturesDir, dir, "valid")) {
				t.Run("valid/"+file.name, func(t *testing.T) {
					if err := validator.Validate(schemaName, file.data); err != nil {
						t.Fatalf("valid fixture rejected: %v", err)
					}
				})
			}
			for _, file := range jsonFiles(t, filepath.Join(fixturesDir, dir, "invalid")) {
				t.Run("invalid/"+file.name, func(t *testing.T) {
					if err := validator.Validate(schemaName, file.data); err == nil {
						t.Fatal("invalid fixture accepted")
					}
				})
			}
		})
	}
}

func TestGeneratedTypesRoundTrip(t *testing.T) {
	validator, err := NewValidator()
	if err != nil {
		t.Fatalf("NewValidator() error = %v", err)
	}

	cases := []struct {
		schemaName string
		newValue   func() any
	}{
		{"audit-event.schema.json", func() any { return new(AuditEvent) }},
		{"authorization-decision.schema.json", func() any { return new(AuthorizationDecision) }},
		{"authorization-request.schema.json", func() any { return new(AuthorizationRequest) }},
		{"cancel-request.schema.json", func() any { return new(CancelRequest) }},
		{"capability-manifest.schema.json", func() any { return new(CapabilityManifest) }},
		{"capability-probe-result.schema.json", func() any { return new(CapabilityProbeResult) }},
		{"command-request.schema.json", func() any { return new(CommandRequest) }},
		{"command-result.schema.json", func() any { return new(CommandResult) }},
		{"coordination-message.schema.json", func() any { return new(CoordinationMessage) }},
		{"error-envelope.schema.json", func() any { return new(ErrorEnvelope) }},
		{"event-envelope.schema.json", func() any { return new(EventEnvelope) }},
		{"lifecycle-health.schema.json", func() any { return new(LifecycleHealth) }},
		{"link-state.schema.json", func() any { return new(LinkState) }},
		{"long-running-operation.schema.json", func() any { return new(LongRunningOperation) }},
		{"mode-transition.schema.json", func() any { return new(ModeTransition) }},
		{"profile-declaration.schema.json", func() any { return new(ProfileDeclaration) }},
		{"resource-budget.schema.json", func() any { return new(ResourceBudget) }},
		{"service-descriptor.schema.json", func() any { return new(ServiceDescriptor) }},
		{"service-interface-request.schema.json", func() any { return new(ServiceInterfaceRequest) }},
		{"service-interface-result.schema.json", func() any { return new(ServiceInterfaceResult) }},
		{"session-state.schema.json", func() any { return new(SessionState) }},
		{"simulation-io.schema.json", func() any { return new(SimulationIO) }},
		{"timebase.schema.json", func() any { return new(Timebase) }},
		{"trust-evidence.schema.json", func() any { return new(TrustEvidence) }},
		{"version-block.schema.json", func() any { return new(VersionBlock) }},
	}

	for _, tc := range cases {
		dir := strings.TrimSuffix(tc.schemaName, schemaSuffix)
		t.Run(dir, func(t *testing.T) {
			for _, file := range jsonFiles(t, filepath.Join(fixturesDir, dir, "valid")) {
				t.Run(file.name, func(t *testing.T) {
					target := tc.newValue()
					if err := json.Unmarshal(file.data, target); err != nil {
						t.Fatalf("unmarshaling into generated type: %v", err)
					}
					marshaled, err := json.Marshal(target)
					if err != nil {
						t.Fatalf("marshaling generated type: %v", err)
					}
					if err := validator.Validate(tc.schemaName, marshaled); err != nil {
						t.Fatalf("marshaled generated type rejected: %v", err)
					}
				})
			}
		})
	}
}

type jsonFile struct {
	name string
	data []byte
}

func jsonFiles(t *testing.T, dir string) []jsonFile {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("reading %s: %v", dir, err)
	}
	var files []jsonFile
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatalf("reading %s: %v", entry.Name(), err)
		}
		files = append(files, jsonFile{name: entry.Name(), data: data})
	}
	return files
}
