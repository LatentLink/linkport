package contract

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidFixturesPassSemanticValidation(t *testing.T) {
	cases := []struct {
		schemaDir string
		validate  func(t *testing.T, path string) error
	}{
		{"capability-manifest", func(t *testing.T, path string) error {
			var v CapabilityManifest
			loadJSONFile(t, path, &v)
			return ValidateManifest(v)
		}},
		{"capability-probe-result", func(t *testing.T, path string) error {
			var v CapabilityProbeResult
			loadJSONFile(t, path, &v)
			return ValidateCapabilityProbeResult(v)
		}},
		{"profile-declaration", func(t *testing.T, path string) error {
			var v ProfileDeclaration
			loadJSONFile(t, path, &v)
			return ValidateProfileDeclaration(v)
		}},
		{"lifecycle-health", func(t *testing.T, path string) error {
			var v LifecycleHealth
			loadJSONFile(t, path, &v)
			return ValidateLifecycleHealth(v)
		}},
		{"error-envelope", func(t *testing.T, path string) error {
			var v ErrorEnvelope
			loadJSONFile(t, path, &v)
			return ValidateErrorEnvelope(v)
		}},
		{"event-envelope", func(t *testing.T, path string) error {
			var v EventEnvelope
			loadJSONFile(t, path, &v)
			return ValidateEventEnvelope(v)
		}},
		{"session-state", func(t *testing.T, path string) error {
			var v SessionState
			loadJSONFile(t, path, &v)
			return ValidateSessionState(v)
		}},
		{"coordination-message", func(t *testing.T, path string) error {
			var v CoordinationMessage
			loadJSONFile(t, path, &v)
			return ValidateCoordinationMessage(v)
		}},
		{"simulation-io", func(t *testing.T, path string) error {
			var v SimulationIO
			loadJSONFile(t, path, &v)
			return ValidateSimulationIO(v)
		}},
		{"version-block", func(t *testing.T, path string) error {
			var v VersionBlock
			loadJSONFile(t, path, &v)
			return ValidateVersionBlock(v)
		}},
	}

	for _, tc := range cases {
		t.Run(tc.schemaDir, func(t *testing.T) {
			validDir := filepath.Join("..", "schemas", "fixtures", tc.schemaDir, "valid")
			entries, err := os.ReadDir(validDir)
			if err != nil {
				t.Fatalf("reading %s: %v", validDir, err)
			}
			found := false
			for _, entry := range entries {
				if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
					continue
				}
				found = true
				path := filepath.Join(validDir, entry.Name())
				if err := tc.validate(t, path); err != nil {
					t.Fatalf("valid fixture %s rejected: %v", entry.Name(), err)
				}
			}
			if !found {
				t.Fatalf("no valid fixtures found in %s", validDir)
			}
		})
	}
}
