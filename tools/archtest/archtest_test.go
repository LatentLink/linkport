package archtest

import (
	"bytes"
	"errors"
	"io"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"encoding/json/jsontext"
	json "encoding/json/v2"
)

func TestModuleDependencies(t *testing.T) {
	root := moduleRoot(t)
	cmd := exec.CommandContext(t.Context(), "go", "list", "-json", "./...")
	cmd.Dir = root
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("go list -json ./... failed: %v\n%s", err, stderr.String())
	}

	decoder := jsontext.NewDecoder(&stdout)
	var packages []Package
	for {
		var pkg Package
		err := json.UnmarshalDecode(decoder, &pkg)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("decoding go list output: %v", err)
		}
		packages = append(packages, pkg)
	}
	if len(packages) == 0 {
		t.Fatal("go list returned no packages")
	}

	violations := Check(packages)
	if len(violations) != 0 {
		var b strings.Builder
		for _, violation := range violations {
			b.WriteString(violation.Error())
			b.WriteByte('\n')
		}
		t.Fatalf("architecture dependency violations:\n%s", b.String())
	}
}

func TestCheckFailsOnForbiddenImports(t *testing.T) {
	tests := []struct {
		name        string
		pkg         Package
		wantImport  string
		wantContext string
	}{
		{
			name: "contract production imports endpoint",
			pkg: Package{
				ImportPath: ModulePrefix + "/contract",
				Imports:    []string{ModulePrefix + "/endpoint"},
			},
			wantImport:  ModulePrefix + "/endpoint",
			wantContext: "production",
		},
		{
			name: "endpoint production imports testkit",
			pkg: Package{
				ImportPath: ModulePrefix + "/endpoint",
				Imports:    []string{ModulePrefix + "/testkit"},
			},
			wantImport:  ModulePrefix + "/testkit",
			wantContext: "production",
		},
		{
			name: "conformance production imports endpoint",
			pkg: Package{
				ImportPath: ModulePrefix + "/conformance/runner",
				Imports:    []string{ModulePrefix + "/endpoint"},
			},
			wantImport:  ModulePrefix + "/endpoint",
			wantContext: "production",
		},
		{
			name: "conformance test imports non-reference adapter",
			pkg: Package{
				ImportPath:   ModulePrefix + "/conformance",
				XTestImports: []string{ModulePrefix + "/adapters/driving/custom"},
			},
			wantImport:  ModulePrefix + "/adapters/driving/custom",
			wantContext: "test",
		},
		{
			name: "cmd composition root imports third-party library",
			pkg: Package{
				ImportPath: ModulePrefix + "/cmd/linkport-conformance",
				Imports:    []string{"github.com/santhosh-tekuri/jsonschema/v6"},
			},
			wantImport:  "github.com/santhosh-tekuri/jsonschema/v6",
			wantContext: "production",
		},
		{
			name: "contract production imports validator",
			pkg: Package{
				ImportPath: ModulePrefix + "/contract",
				Imports:    []string{"github.com/santhosh-tekuri/jsonschema/v6"},
			},
			wantImport:  "github.com/santhosh-tekuri/jsonschema/v6",
			wantContext: "production",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			violations := Check([]Package{tc.pkg})
			if len(violations) == 0 {
				t.Fatal("Check() returned no violations")
			}
			found := false
			for _, violation := range violations {
				if violation.Import == tc.wantImport && violation.Context == tc.wantContext {
					found = true
				}
			}
			if !found {
				t.Fatalf("violations = %+v, want import %q context %q", violations, tc.wantImport, tc.wantContext)
			}
		})
	}
}

func TestCheckAllowsSanctionedEdges(t *testing.T) {
	packages := []Package{
		{
			ImportPath: ModulePrefix + "/contract",
			Imports:    []string{ModulePrefix + "/contract/schema"},
		},
		{
			ImportPath: ModulePrefix + "/endpoint",
			XTestImports: []string{
				ModulePrefix + "/testkit",
				ModulePrefix + "/adapters/driven/mock",
			},
		},
		{
			ImportPath: ModulePrefix + "/adapters/driven/mock",
			Imports: []string{
				ModulePrefix + "/contract",
				ModulePrefix + "/ports",
				"github.com/santhosh-tekuri/jsonschema/v6",
			},
			TestImports: []string{ModulePrefix + "/testkit"},
		},
		{
			ImportPath: ModulePrefix + "/cmd/linkport-conformance",
			Imports: []string{
				ModulePrefix + "/endpoint",
				ModulePrefix + "/adapters/driven/mock",
				ModulePrefix + "/conformance/runner",
			},
		},
		{
			ImportPath: ModulePrefix + "/conformance",
			XTestImports: []string{
				ModulePrefix + "/endpoint",
				ModulePrefix + "/adapters/driving/testdriver",
				ModulePrefix + "/adapters/driving/inproc",
				ModulePrefix + "/adapters/driven/mock",
				ModulePrefix + "/adapters/driven/simulation",
				ModulePrefix + "/adapters/driven/observation",
				ModulePrefix + "/adapters/driven/action",
				ModulePrefix + "/adapters/driven/policy",
				ModulePrefix + "/adapters/driven/link",
				ModulePrefix + "/adapters/driven/trust",
				ModulePrefix + "/adapters/driven/audit",
				ModulePrefix + "/adapters/driven/inference/opendeep",
				ModulePrefix + "/adapters/driven/inference/closedshallow",
			},
		},
	}
	if violations := Check(packages); len(violations) != 0 {
		t.Fatalf("sanctioned edges rejected: %+v", violations)
	}
}

func TestCheckOutputDeterministic(t *testing.T) {
	packages := []Package{
		{
			ImportPath: ModulePrefix + "/contract",
			Imports:    []string{ModulePrefix + "/endpoint", ModulePrefix + "/testkit"},
		},
	}
	first := Check(packages)
	second := Check(slices.Clip(packages))
	if !slices.Equal(first, second) {
		t.Fatalf("Check() not deterministic:\nfirst=%+v\nsecond=%+v", first, second)
	}
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolving module root: %v", err)
	}
	return root
}
