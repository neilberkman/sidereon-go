package native

import "fmt"

const (
	minInt32 = -1 << 31
	maxInt32 = 1<<31 - 1
	maxUint8 = 1<<8 - 1
)

func checkedInt32(value int, label string) (int32, error) {
	if value < minInt32 || value > maxInt32 {
		return 0, fmt.Errorf("sidereon: %s %d does not fit in C int32", label, value)
	}
	return int32(value), nil
}

func checkedUint8(value int, label string) (uint8, error) {
	if value < 0 || value > maxUint8 {
		return 0, fmt.Errorf("sidereon: %s %d does not fit in C uint8", label, value)
	}
	return uint8(value), nil
}
