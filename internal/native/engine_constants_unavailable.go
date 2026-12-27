//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

// Defaults that the header gives as constants.
const (
	ProductRequestAttemptsDefault = 3
	ProductRequestAttemptsMax     = 32
	ProductRetryWaitMSDefault     = 500
	ProductStallTimeoutMSDefault  = 30000
	ProductTotalTimeoutMSDefault  = 900000
	ExactCacheLockTimeoutMS       = 1800000
	RtkMinAmbiguityEpochsDefault  = 2
)

// IsRetryableProductStatus reports an HTTP status that another request may
// get past.
func IsRetryableProductStatus(uint16) bool { return false }
