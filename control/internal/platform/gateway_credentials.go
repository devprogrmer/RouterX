package platform

import (
    "context"
    "time"
)

// CredentialResolver lends material only to the provider-bound transport.
// The callback must not retain it. No API or SQL representation exists.
type CredentialResolver interface {
    WithCredential(context.Context, string, func([]byte) error) (time.Time, error)
}

func credentialRef(provider string) string {
    if _, ok := processors[provider]; !ok { return "" }
    return "b03-" + provider
}
