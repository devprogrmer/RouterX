//go:build !linux

package platform

func serviceCredentials(string) CredentialResolver { return nil }
