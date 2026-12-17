// Package action provides provider-neutral effectful service bindings for
// action/effector and mission/logistics dispatch services. It implements
// ports.ServiceProvider commands with in-memory long-running operation
// tracking, deadline expiry, completion, idempotent cancellation, and bounded
// operation retention (MaxOperations, default 1024; terminal records are
// evicted first and in-flight overflow fails explicitly). Policy/authority
// decisions and idempotency-key deduplication remain external/executor
// responsibilities.
package action
