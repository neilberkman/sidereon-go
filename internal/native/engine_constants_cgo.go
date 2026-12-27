//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

// #include "sidereon.h"
import "C"

// Defaults that the header gives as constants.
const (
	ProductRequestAttemptsDefault = C.SIDEREON_DEFAULT_PRODUCT_REQUEST_ATTEMPTS
	ProductRequestAttemptsMax     = C.SIDEREON_MAX_PRODUCT_REQUEST_ATTEMPTS
	ProductRetryWaitMSDefault     = C.SIDEREON_DEFAULT_PRODUCT_RETRY_WAIT_MS
	ProductStallTimeoutMSDefault  = C.SIDEREON_DEFAULT_PRODUCT_STALL_TIMEOUT_MS
	ProductTotalTimeoutMSDefault  = C.SIDEREON_DEFAULT_PRODUCT_TOTAL_TIMEOUT_MS
	ExactCacheLockTimeoutMS       = C.SIDEREON_DEFAULT_EXACT_CACHE_LOCK_TIMEOUT_MS
	RtkMinAmbiguityEpochsDefault  = C.SIDEREON_DEFAULT_RTK_MIN_AMBIGUITY_EPOCHS
)

// IsRetryableProductStatus reports an HTTP status that another request may
// get past.
func IsRetryableProductStatus(status uint16) bool {
	return bool(C.sidereon_is_retryable_product_status(C.uint16_t(status)))
}
