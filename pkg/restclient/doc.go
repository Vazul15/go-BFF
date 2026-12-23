// Package restclient builds outbound HTTP clients and exposes the Doer interface.
// Clients use the configured timeout and the standard net/http redirect policy.
// A PEM CA bundle, when configured, replaces the system trust store for the client.
package restclient
