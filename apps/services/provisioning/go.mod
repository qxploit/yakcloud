module github.com/yakcloud/yakcloud/apps/services/provisioning

go 1.25.0

// The contracts gen module is provided by go.work (use ./libs/contracts/gen/go) — no
// require needed in workspace mode, and adding one triggers a spurious remote VCS lookup.
require google.golang.org/protobuf v1.36.11
