package native

import "fmt"

// FallbackOptions configures the fallback solve. A nil Policy returns every
// fix; nil BroadcastInputs uses the precise inputs for both sources.
type FallbackOptions struct {
	Staleness          StalenessPolicy
	NequickGArithmetic uint32
	Policy             *NativeSPPSolvePolicy
	BroadcastInputs    *SppInputsV3
}

// FallbackError retains the distinct status namespace returned by the
// fallback ABI. Detail and Engine are copied from the same native call.
type FallbackError struct {
	Status uint32
	Detail string
	Engine *EngineError
}

func (e *FallbackError) Error() string {
	if e == nil {
		return "sidereon: fallback solve failed"
	}
	if e.Detail == "" {
		return fmt.Sprintf("sidereon: fallback solve failed (%d)", e.Status)
	}
	return fmt.Sprintf("sidereon: fallback solve failed (%d): %s", e.Status, e.Detail)
}
