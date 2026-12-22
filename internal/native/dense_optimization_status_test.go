//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

import "testing"

func TestDenseQPStatusRefusesUnknownValues(t *testing.T) {
	for _, status := range []uint32{DenseQPStatusOptimalValue, DenseQPStatusRelaxedValue} {
		if got, err := checkedDenseQPStatus(status); err != nil || got != status {
			t.Fatalf("status %d: %d (%v)", status, got, err)
		}
	}
	for _, status := range []uint32{DenseQPStatusNoneValue, 3, 1 << 31} {
		if _, err := checkedDenseQPStatus(status); err == nil {
			t.Fatalf("status %d was accepted", status)
		}
	}
}
