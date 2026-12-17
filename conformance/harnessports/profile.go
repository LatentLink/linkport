package harnessports

import "context"

// ProfileEnvironment provides the ports available to a conformance profile.
type ProfileEnvironment struct {
	Subject   Subject
	Validator SchemaValidator
	Clock     Clock
}

// Profile is one selectable conformance profile (core, open/deep,
// closed/shallow, production, domain, ...).
type Profile interface {
	Name() string
	Run(ctx context.Context, env ProfileEnvironment) []CheckResult
}

// VersionedProfile is an optional interface implemented by profiles that carry
// an explicit profile version recorded in conformance reports.
type VersionedProfile interface {
	Profile
	Version() string
}

// ProfileClassification describes how a profile's report is classified in the
// verification/validation and DICE/production separation.
type ProfileClassification struct {
	ReportType     string
	AssuranceTrack string
}

// ClassifiedProfile is an optional interface implemented by profiles that
// classify their conformance reports.
type ClassifiedProfile interface {
	Profile
	Classification() ProfileClassification
}
