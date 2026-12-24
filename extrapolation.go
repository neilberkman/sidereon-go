package sidereon

import "sidereon.dev/go/v4/internal/native"

// EphemerisExtrapolatesAtJ2000S reports whether the state of a satellite at an
// epoch in seconds after J2000 lies outside its records in the source, so that
// the source extrapolates it. It is false for a broadcast source, whose records
// have a validity of their own.
//
// A solve extrapolates the state of a satellite where this holds at the receive
// time and at the transmission time, which is the receive time less the
// pseudorange over the speed of light. The solutions of single-point and
// velocity solves name these satellites; for static and precise-point solves
// this function answers it.
func EphemerisExtrapolatesAtJ2000S(source EphemerisSourceRef, satellite string, tJ2000S float64) (bool, error) {
	ref, err := nativeEphemerisSourceRef(source)
	if err != nil {
		return false, err
	}
	value, err := native.EphemerisExtrapolatesAtJ2000S(ref, satellite, tJ2000S)
	return value, publicError(err)
}

// SetExtrapolation states whether predictions, transmit-time evaluations and
// batches with this product may use satellite states up to 900 s outside the
// satellite's records. It is off at first: those functions then return an error
// for such an epoch. Receiver solves use such states with either setting.
func (s *SP3) SetExtrapolation(extrapolate bool) error {
	if s == nil || s.handle == nil {
		return ErrClosed
	}
	return publicError(s.handle.SetExtrapolation(extrapolate))
}

// SetExtrapolation states whether predictions, transmit-time evaluations and
// batches with this source may use satellite states up to 900 s outside the
// satellite's records. It is off at first: those functions then return an error
// for such an epoch. Receiver solves use such states with either setting.
func (s *PreciseEphemerisSamples) SetExtrapolation(extrapolate bool) error {
	if s == nil || s.handle == nil {
		return ErrClosed
	}
	return publicError(s.handle.SetExtrapolation(extrapolate))
}

// SetExtrapolation states whether predictions, transmit-time evaluations and
// batches with this interpolant may use satellite states up to 900 s outside the
// satellite's records. It is off at first: those functions then return an error
// for such an epoch. Receiver solves use such states with either setting.
func (s *PreciseEphemerisInterpolant) SetExtrapolation(extrapolate bool) error {
	if s == nil || s.handle == nil {
		return ErrClosed
	}
	return publicError(s.handle.SetExtrapolation(extrapolate))
}

// SetExtrapolation states whether predictions, transmit-time evaluations and
// batches with this artifact may use satellite states up to 900 s outside the
// satellite's records. It is off at first: those functions then return an error
// for such an epoch. Receiver solves use such states with either setting.
func (s *PreciseInterpolantArtifact) SetExtrapolation(extrapolate bool) error {
	if s == nil || s.handle == nil {
		return ErrClosed
	}
	return publicError(s.handle.SetExtrapolation(extrapolate))
}
