module sidereon.dev/go/v4

go 1.24

require (
	sidereon.dev/go/native/darwin-amd64/v4 v4.19.0
	sidereon.dev/go/native/darwin-arm64/v4 v4.19.0
	sidereon.dev/go/native/linux-amd64-glibc/v4 v4.19.0
	sidereon.dev/go/native/linux-amd64-musl/v4 v4.19.0
	sidereon.dev/go/native/linux-arm64-glibc/v4 v4.19.0
	sidereon.dev/go/native/linux-arm64-musl/v4 v4.19.0
	sidereon.dev/go/native/windows-amd64-gnu/v4 v4.19.0
)

// Use v4.7.0 or later.
retract [v4.4.0, v4.6.0]
