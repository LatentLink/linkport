// Package archtest checks Linkport's module import graph against the
// dependency rules in AGENTS.md and ADR-0001.
package archtest

import (
	"fmt"
	"slices"
	"strings"
)

// ModulePrefix is the Go module import path prefix for Linkport packages.
const ModulePrefix = "github.com/LatentLink/linkport"

// Package is the subset of `go list -json` metadata used by the architecture
// checker.
type Package struct {
	ImportPath   string   `json:"ImportPath"`
	Imports      []string `json:"Imports"`
	TestImports  []string `json:"TestImports"`
	XTestImports []string `json:"XTestImports"`
}

// Violation describes one forbidden module dependency.
type Violation struct {
	Package string
	Context string
	Import  string
	Rule    string
}

func (v Violation) Error() string {
	return fmt.Sprintf("%s (%s): forbidden import %q (%s)", v.Package, v.Context, v.Import, v.Rule)
}

type policy struct {
	rule   string
	allows func(importPath string) bool
}

// Check validates all module packages and returns deterministic violations.
func Check(packages []Package) []Violation {
	var violations []Violation
	seen := make(map[string]struct{})
	add := func(pkg Package, context string, imports []string, p policy) {
		for _, imp := range imports {
			if p.allows(imp) {
				continue
			}
			key := pkg.ImportPath + "\x00" + context + "\x00" + imp
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			violations = append(violations, Violation{
				Package: pkg.ImportPath,
				Context: context,
				Import:  imp,
				Rule:    p.rule,
			})
		}
	}

	sortedPackages := slices.Clone(packages)
	slices.SortFunc(sortedPackages, func(a, b Package) int {
		return strings.Compare(a.ImportPath, b.ImportPath)
	})
	for _, pkg := range sortedPackages {
		if !isModulePackage(pkg.ImportPath) {
			continue
		}
		prod, testPolicy, ok := policiesFor(pkg.ImportPath)
		if !ok {
			violations = append(violations, Violation{
				Package: pkg.ImportPath,
				Context: "package",
				Import:  pkg.ImportPath,
				Rule:    "no architecture classification for module package",
			})
			continue
		}
		add(pkg, "production", pkg.Imports, prod)
		testImports := slices.Concat(pkg.TestImports, pkg.XTestImports)
		add(pkg, "test", testImports, testPolicy)
	}
	slices.SortFunc(violations, func(a, b Violation) int {
		if c := strings.Compare(a.Package, b.Package); c != 0 {
			return c
		}
		if c := strings.Compare(a.Context, b.Context); c != 0 {
			return c
		}
		if c := strings.Compare(a.Import, b.Import); c != 0 {
			return c
		}
		return strings.Compare(a.Rule, b.Rule)
	})
	return violations
}

func policiesFor(importPath string) (production, test policy, ok bool) {
	m := ModulePrefix
	contractRoot := m + "/contract"
	schemaRoot := m + "/contract/schema"
	portsRoot := m + "/ports"
	endpointRoot := m + "/endpoint"
	adapterRoot := m + "/adapters"
	conformanceRoot := m + "/conformance"
	harnessPortsRoot := m + "/conformance/harnessports"
	domainRoot := m + "/domainprofiles"
	testkitRoot := m + "/testkit"
	toolsRoot := m + "/tools"
	cmdRoot := m + "/cmd"

	switch {
	case importPath == cmdRoot || strings.HasPrefix(importPath, cmdRoot+"/"):
		prod := policy{
			rule: "cmd composition roots import stdlib and Linkport packages only; no third-party transport/vendor libraries",
			allows: func(imp string) bool {
				return isStdlib(imp) || isModulePackage(imp)
			},
		}
		return prod, prod, true

	case importPath == schemaRoot || strings.HasPrefix(importPath, schemaRoot+"/"):
		prod := policy{
			rule:   "contract/schema imports stdlib, contract, and the approved validator only",
			allows: strictAllow(contractRoot, schemaRoot, "github.com/santhosh-tekuri/jsonschema/v6"),
		}
		test := policy{
			rule:   "contract/schema tests may import stdlib, contract, validator, and testkit",
			allows: strictAllow(contractRoot, schemaRoot, "github.com/santhosh-tekuri/jsonschema/v6", testkitRoot),
		}
		return prod, test, true

	case importPath == contractRoot || strings.HasPrefix(importPath, contractRoot+"/"):
		prod := policy{
			rule:   "contract imports stdlib and contract helpers only",
			allows: strictAllow(contractRoot),
		}
		test := policy{
			rule:   "contract tests may import stdlib, contract, and testkit",
			allows: strictAllow(contractRoot, testkitRoot),
		}
		return prod, test, true

	case importPath == portsRoot || strings.HasPrefix(importPath, portsRoot+"/"):
		prod := policy{
			rule:   "ports imports contract only",
			allows: strictAllow(contractRoot, portsRoot),
		}
		test := policy{
			rule:   "ports tests may import stdlib, contract, ports, and testkit",
			allows: strictAllow(contractRoot, portsRoot, testkitRoot),
		}
		return prod, test, true

	case importPath == endpointRoot || strings.HasPrefix(importPath, endpointRoot+"/"):
		prod := policy{
			rule:   "endpoint imports contract and ports only",
			allows: strictAllow(contractRoot, portsRoot, endpointRoot),
		}
		test := policy{
			rule:   "endpoint tests may import stdlib, contract, ports, endpoint, testkit, and the reference mock",
			allows: strictAllow(contractRoot, portsRoot, endpointRoot, testkitRoot, adapterRoot+"/driven/mock"),
		}
		return prod, test, true

	case importPath == adapterRoot || strings.HasPrefix(importPath, adapterRoot+"/"):
		prod := policy{
			rule: "adapters import contract/ports/harnessports and vendor libraries; never endpoint, conformance internals, domainprofiles, or testkit",
			allows: func(imp string) bool {
				if isStdlib(imp) || !isModulePackage(imp) {
					return true
				}
				return hasPrefix(imp, contractRoot) || hasPrefix(imp, portsRoot) || hasPrefix(imp, harnessPortsRoot)
			},
		}
		test := policy{
			rule: "adapter tests may import contract/ports/harnessports/adapters/testkit; never endpoint or domainprofiles",
			allows: func(imp string) bool {
				if isStdlib(imp) || !isModulePackage(imp) {
					return true
				}
				if hasPrefix(imp, adapterRoot) || hasPrefix(imp, testkitRoot) {
					return true
				}
				return hasPrefix(imp, contractRoot) || hasPrefix(imp, portsRoot) || hasPrefix(imp, harnessPortsRoot)
			},
		}
		return prod, test, true

	case importPath == harnessPortsRoot || strings.HasPrefix(importPath, harnessPortsRoot+"/"):
		prod := policy{
			rule:   "conformance/harnessports imports contract only",
			allows: strictAllow(contractRoot, harnessPortsRoot),
		}
		test := policy{
			rule:   "conformance/harnessports tests may import stdlib, contract, harnessports, and testkit",
			allows: strictAllow(contractRoot, harnessPortsRoot, testkitRoot),
		}
		return prod, test, true

	case importPath == conformanceRoot || strings.HasPrefix(importPath, conformanceRoot+"/"):
		prod := policy{
			rule:   "conformance production imports contract, ports, conformance packages, and domainprofiles only",
			allows: strictAllow(contractRoot, portsRoot, conformanceRoot, domainRoot),
		}
		test := policy{
			rule: "conformance tests may additionally import testkit, reference mocks/adapters/testdriver, and the reference endpoint",
			allows: strictAllow(
				contractRoot,
				portsRoot,
				conformanceRoot,
				domainRoot,
				testkitRoot,
				adapterRoot+"/driven/mock",
				adapterRoot+"/driven/simulation",
				adapterRoot+"/driven/observation",
				adapterRoot+"/driven/action",
				adapterRoot+"/driven/policy",
				adapterRoot+"/driven/link",
				adapterRoot+"/driven/trust",
				adapterRoot+"/driven/audit",
				adapterRoot+"/driven/inference/opendeep",
				adapterRoot+"/driven/inference/closedshallow",
				adapterRoot+"/driving/testdriver",
				adapterRoot+"/driving/inproc",
				endpointRoot,
			),
		}
		return prod, test, true

	case importPath == domainRoot || strings.HasPrefix(importPath, domainRoot+"/"):
		prod := policy{
			rule:   "domainprofiles import contract only",
			allows: strictAllow(contractRoot, domainRoot),
		}
		test := policy{
			rule:   "domainprofiles tests may import stdlib, contract, domainprofiles, and testkit",
			allows: strictAllow(contractRoot, domainRoot, testkitRoot),
		}
		return prod, test, true

	case importPath == testkitRoot || strings.HasPrefix(importPath, testkitRoot+"/"):
		prod := policy{
			rule:   "testkit imports contract and ports only",
			allows: strictAllow(contractRoot, portsRoot, testkitRoot),
		}
		test := policy{
			rule:   "testkit tests may import stdlib, contract, ports, and testkit",
			allows: strictAllow(contractRoot, portsRoot, testkitRoot),
		}
		return prod, test, true

	case importPath == toolsRoot || strings.HasPrefix(importPath, toolsRoot+"/"):
		prod := policy{
			rule:   "tools import stdlib, contract, and tools only; never endpoint, adapters, domainprofiles, or testkit",
			allows: strictAllow(contractRoot, toolsRoot),
		}
		return prod, prod, true
	}
	return policy{}, policy{}, false
}

func strictAllow(prefixes ...string) func(string) bool {
	return func(importPath string) bool {
		if isStdlib(importPath) {
			return true
		}
		for _, prefix := range prefixes {
			if hasPrefix(importPath, prefix) {
				return true
			}
		}
		return false
	}
}

func hasPrefix(importPath, prefix string) bool {
	return importPath == prefix || strings.HasPrefix(importPath, prefix+"/")
}

func isModulePackage(importPath string) bool {
	return hasPrefix(importPath, ModulePrefix)
}

func isStdlib(importPath string) bool {
	first, _, _ := strings.Cut(importPath, "/")
	return !strings.Contains(first, ".")
}
