//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

const (
	EventRisingValue  uint32 = 0
	EventFallingValue uint32 = 1
	EventMaximumValue uint32 = 0
	EventMinimumValue uint32 = 1
)

func FindEventCrossings(func(float64) (float64, error), EventWindow, float64) ([]EventCrossing, error) {
	return nil, unavailable()
}

func FindEventExtrema(func(float64) (float64, error), EventWindow) ([]EventExtremum, error) {
	return nil, unavailable()
}

func FindEventStateChanges(func(float64) (bool, error), EventWindow) ([]EventStateChange, error) {
	return nil, unavailable()
}

func EventSignChangeBracketed(float64, float64) (bool, error) {
	return false, unavailable()
}

func BisectEvent(func(float64) (float64, error), float64, float64, float64) (float64, error) {
	return 0, unavailable()
}

func BisectEventIterations(func(float64) (float64, error), float64, float64, int) (float64, error) {
	return 0, unavailable()
}
