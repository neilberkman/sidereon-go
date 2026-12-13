//go:build !sidereon_use_system_lib || !sidereon_4_4

package native

func isAutomaticIntegrator(uint32) bool { return false }
