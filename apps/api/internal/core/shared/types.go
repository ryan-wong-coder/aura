// Package shared contains stable value objects used across bounded contexts.
package shared

// TenantID identifies an enterprise tenant.
type TenantID string

// WorkspaceID identifies a workspace inside a tenant.
type WorkspaceID string

// ActorID identifies the user or system actor that initiated an operation.
type ActorID string
