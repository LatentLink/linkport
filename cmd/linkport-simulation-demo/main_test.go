package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunDeterministic(t *testing.T) {
	t.Parallel()
	var first, second bytes.Buffer
	if err := run(t.Context(), &first); err != nil {
		t.Fatalf("first run() error = %v", err)
	}
	if err := run(t.Context(), &second); err != nil {
		t.Fatalf("second run() error = %v", err)
	}
	if first.String() != second.String() {
		t.Fatalf("output is not deterministic:\nfirst:\n%s\nsecond:\n%s", first.String(), second.String())
	}
	for _, want := range []string{
		"mode=simulation",
		"interaction_turns=3",
		"simulation_actions=2",
		"coordination_messages=1",
		"control_messages=2",
		"failure_signals=4",
		"rogue_mapping=compromise+details",
		"containment_state=degraded",
		"fallback_state=degraded",
		"ground_truth_separated=true",
		"scope=local reference demo only",
	} {
		if !strings.Contains(first.String(), want) {
			t.Errorf("output missing %q:\n%s", want, first.String())
		}
	}
}
