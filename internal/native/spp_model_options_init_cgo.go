//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
*/
import "C"

// troposphereModelFromC and troposphereModelToC exchange the two numbers, so
// that zero is the engine's default model in Go. Another number is unchanged.
func troposphereModelFromC(model C.uint32_t) uint32 {
	switch model {
	case C.SIDEREON_TROPOSPHERE_MODEL_SAASTAMOINEN_NIELL:
		return 0
	case C.SIDEREON_TROPOSPHERE_MODEL_RTKLIB:
		return 1
	}
	return uint32(model)
}

func troposphereModelToC(model uint32) C.uint32_t {
	switch model {
	case 0:
		return C.SIDEREON_TROPOSPHERE_MODEL_SAASTAMOINEN_NIELL
	case 1:
		return C.SIDEREON_TROPOSPHERE_MODEL_RTKLIB
	}
	return C.uint32_t(model)
}

func SPPModelOptionsInit() (NativeSPPModelOptions, error) {
	var value C.SidereonSppModelOptions
	if err := callStatus(func() uint32 { return uint32(C.sidereon_spp_model_options_init(&value)) }); err != nil {
		return NativeSPPModelOptions{}, err
	}
	return NativeSPPModelOptions{QZSSClock: uint32(value.qzss_clock), TroposphereModel: troposphereModelFromC(value.troposphere_model)}, nil
}
