// Package fake is an in-memory ComputeProvider adapter used to validate the
// architecture's vertical slice without touching a real upstream provider.
//
// As an adapter (tag type:adapter) it may depend ONLY on capability ports
// (libs/contracts) and util libs — never on any service's domain/application
// code. The Nx boundary rules and Go's module system both enforce this.
package fake

// Provider is a stand-in ComputeProvider. Methods will be filled in against the
// generated port interface once contracts codegen is wired.
type Provider struct{}

// Name reports the internal adapter name (never surfaced to customers, see P2).
func (Provider) Name() string { return "fake" }
