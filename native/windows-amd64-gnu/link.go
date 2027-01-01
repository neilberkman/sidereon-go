//go:build cgo && windows && amd64 && !sidereon_use_system_lib

package windowsamd64gnu

// #cgo LDFLAGS: ${SRCDIR}/libsidereon_windows_amd64_gnu.a -lgcc_eh -lws2_32 -luserenv -lbcrypt -lntdll
import "C"
