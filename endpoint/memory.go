package endpoint

import (
	"context"
	"slices"
	"strings"

	"github.com/LatentLink/linkport/contract"
)

// ReadMemory reads one per-agent memory/context entry (LP-REQ-005).
func (e *Endpoint) ReadMemory(ctx context.Context, key string) (contract.MemoryEntry, error) {
	if strings.TrimSpace(key) == "" {
		return contract.MemoryEntry{}, e.malformed("memory key must not be empty", "memory_context")
	}

	e.mu.Lock()
	if err := e.requireActiveLocked(); err != nil {
		e.mu.Unlock()
		return contract.MemoryEntry{}, err
	}
	manifest := *e.manifest
	store := e.options.MemoryStore
	e.mu.Unlock()

	if !slices.Contains(manifest.MemoryContextOps, "read") {
		return contract.MemoryEntry{}, e.newError(
			contract.ErrorCategoryCapabilityUnavailable,
			"CAPABILITY_UNAVAILABLE",
			`memory operation "read" is not declared in the manifest`,
			"memory_context",
			false,
			nil,
		)
	}
	if store == nil {
		return contract.MemoryEntry{}, e.newError(
			contract.ErrorCategoryNotSupported,
			"MEMORY_STORE_UNAVAILABLE",
			"memory store is not configured",
			"memory_context",
			false,
			nil,
		)
	}

	entry, err := store.Read(ctx, key)
	if err != nil {
		ce := e.mapBackendError("memory_context", "MEMORY_READ_ERROR", err)
		return contract.MemoryEntry{}, e.recordFailure(ctx, "memory_context", ce, map[string]any{"op": "read"})
	}
	if entry.Key == "" {
		entry.Key = key
	}
	enrichProvenance(&entry.Provenance, manifest)
	if err := e.recordEvent(ctx, "memory", "info", map[string]any{"op": "read"}); err != nil {
		return contract.MemoryEntry{}, err
	}
	return entry, nil
}

// WriteMemory writes one per-agent memory/context entry and returns the
// stored entry with provenance/version metadata (LP-REQ-005).
func (e *Endpoint) WriteMemory(ctx context.Context, entry contract.MemoryEntry) (contract.MemoryEntry, error) {
	if strings.TrimSpace(entry.Key) == "" {
		return contract.MemoryEntry{}, e.malformed("memory key must not be empty", "memory_context")
	}

	e.mu.Lock()
	if err := e.requireActiveLocked(); err != nil {
		e.mu.Unlock()
		return contract.MemoryEntry{}, err
	}
	manifest := *e.manifest
	store := e.options.MemoryStore
	e.mu.Unlock()

	if !slices.Contains(manifest.MemoryContextOps, "write") {
		return contract.MemoryEntry{}, e.newError(
			contract.ErrorCategoryCapabilityUnavailable,
			"CAPABILITY_UNAVAILABLE",
			`memory operation "write" is not declared in the manifest`,
			"memory_context",
			false,
			nil,
		)
	}
	if store == nil {
		return contract.MemoryEntry{}, e.newError(
			contract.ErrorCategoryNotSupported,
			"MEMORY_STORE_UNAVAILABLE",
			"memory store is not configured",
			"memory_context",
			false,
			nil,
		)
	}

	enrichProvenance(&entry.Provenance, manifest)
	stored, err := store.Write(ctx, entry)
	if err != nil {
		ce := e.mapBackendError("memory_context", "MEMORY_WRITE_ERROR", err)
		return contract.MemoryEntry{}, e.recordFailure(ctx, "memory_context", ce, map[string]any{"op": "write"})
	}
	if stored.Key == "" {
		stored.Key = entry.Key
	}
	enrichProvenance(&stored.Provenance, manifest)
	if err := e.recordEvent(ctx, "memory", "info", map[string]any{"op": "write"}); err != nil {
		return contract.MemoryEntry{}, err
	}
	return stored, nil
}

// InvalidateMemory invalidates one per-agent memory/context entry (LP-REQ-005).
func (e *Endpoint) InvalidateMemory(ctx context.Context, key string) error {
	if strings.TrimSpace(key) == "" {
		return e.malformed("memory key must not be empty", "memory_context")
	}

	e.mu.Lock()
	if err := e.requireActiveLocked(); err != nil {
		e.mu.Unlock()
		return err
	}
	manifest := *e.manifest
	store := e.options.MemoryStore
	e.mu.Unlock()

	if !slices.Contains(manifest.MemoryContextOps, "invalidate") {
		return e.newError(
			contract.ErrorCategoryCapabilityUnavailable,
			"CAPABILITY_UNAVAILABLE",
			`memory operation "invalidate" is not declared in the manifest`,
			"memory_context",
			false,
			nil,
		)
	}
	if store == nil {
		return e.newError(
			contract.ErrorCategoryNotSupported,
			"MEMORY_STORE_UNAVAILABLE",
			"memory store is not configured",
			"memory_context",
			false,
			nil,
		)
	}

	if err := store.Invalidate(ctx, key); err != nil {
		ce := e.mapBackendError("memory_context", "MEMORY_INVALIDATE_ERROR", err)
		return e.recordFailure(ctx, "memory_context", ce, map[string]any{"op": "invalidate"})
	}
	return e.recordEvent(ctx, "memory", "info", map[string]any{"op": "invalidate"})
}

// SessionState returns the current per-agent session/role state (LP-REQ-013).
func (e *Endpoint) SessionState(_ context.Context) (contract.SessionState, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.requireRegisteredLocked(); err != nil {
		return contract.SessionState{}, err
	}
	return cloneSession(*e.session), nil
}
