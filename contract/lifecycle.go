package contract

import (
	"errors"
	"fmt"
	"strings"

	"github.com/LatentLink/linkport/contract/schema"
)

var lifecycleStates = map[string]struct{}{
	LifecycleRegistered: {},
	LifecycleStarting:   {},
	LifecycleRunning:    {},
	LifecycleDegraded:   {},
	LifecycleStopping:   {},
	LifecycleStopped:    {},
	LifecycleFailed:     {},
}

var healthStatuses = map[string]struct{}{
	HealthOK:        {},
	HealthDegraded:  {},
	HealthUnhealthy: {},
	HealthUnknown:   {},
}

// ValidateLifecycleHealth validates lifecycle/health semantics beyond JSON
// Schema, including timestamp parsing and requiring a reason for degraded or
// failed states (LP-REQ-021, LP-REQ-022).
func ValidateLifecycleHealth(l schema.LifecycleHealth) error {
	var errs []error
	appendErr := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}

	appendErr(validateEnum("state", l.State, lifecycleStates))
	appendErr(validateTimestamp("since", l.Since))
	appendErr(validateEnum("health.status", l.Health.Status, healthStatuses))
	appendErr(validateOptional("health.reference", l.Health.Reference))
	appendErr(validateOptional("reason", l.Reason))
	if (l.State == LifecycleDegraded || l.State == LifecycleFailed) &&
		(l.Reason == nil || strings.TrimSpace(*l.Reason) == "") {
		appendErr(fmt.Errorf("reason is required when state is %q", l.State))
	}
	appendErr(validateVersionFields(l.SchemaVersion, l.ContractVersion, l.ManifestVersion))
	return errors.Join(errs...)
}
