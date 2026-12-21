package utils

import (
	"context"
)

type configContextKey string

const configKey configContextKey = "jotr-config"

// WithConfig stores configuration in the context for retrieval later.
func WithConfig(ctx context.Context, cfg interface{}) context.Context {
	return context.WithValue(ctx, configKey, cfg)
}

// GetConfigFromContext retrieves configuration from the context.
func GetConfigFromContext(ctx context.Context) (interface{}, bool) {
	cfg := ctx.Value(configKey)
	return cfg, cfg != nil
}

type verboseContextKeyType string

const verboseContextKey verboseContextKeyType = "jotr-verbose"

// WithVerboseContext stores verbose flag in the context.
func WithVerboseContext(ctx context.Context, verbose bool) context.Context {
	return context.WithValue(ctx, verboseContextKey, verbose)
}

// GetVerboseFromContext retrieves the verbose flag from the context.
func GetVerboseFromContext(ctx context.Context) bool {
	if verbose, ok := ctx.Value(struct{}{}).(bool); ok {
		return verbose
	}

	return false
}
