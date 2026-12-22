package native

// NeQuick-G arithmetic codes of the C ABI. The base C functions are exact, so
// the calls below use the functions with the choice only for another code.
const (
	NequickGArithmeticExact uint32 = 0
	NequickGArithmeticFast  uint32 = 1
)
