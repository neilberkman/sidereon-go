package native

// SPKSegment describes one segment of a kernel.
type SPKSegment struct {
	Name                     string
	StartET, StopET          float64
	Target, Center           int32
	Frame, DataType          int32
	StartAddress, EndAddress int32
}
