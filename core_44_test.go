//go:build sidereon_use_system_lib && sidereon_4_4

package sidereon

import "testing"

const (
	core44            = true
	orbitalFixtureDir = "orbital/4.4/"
)

func TestAutomaticIntegrationFixture(t *testing.T) {
	fx := readReferenceFields(t, "fits_and_reduced_orbit")
	want := referenceField[[][][]referenceFloat](t, fx, "automatic")
	orbitalEqual(t, PropagationIntegratorAutomatic)(DefaultIntegratorOptions().Integrator, nil)
	config := orbitalResult[PropagationConfig](t)(DefaultPropagationConfig())
	config.ForceModel = PropagationForceModelTwoBody
	config.PositionKm = [3]float64{7000, 0, 0}
	config.VelocityKmPerS = [3]float64{0, 7.5, .5}
	for i, kind := range []PropagationIntegrator{PropagationIntegratorDP54, PropagationIntegratorRK4} {
		config.Integrator = kind
		eph := orbitalResource[*Ephemeris](t)(PropagateStateWithMethod(config, IntegrationMethodAutomatic, []float64{300}, PropagationEnvironment{}, nil))
		states := orbitalResult[[]CartesianState](t)(eph.States())
		checkReferenceFloats(t, "position", states[0].PositionKm[:], want[i][0])
		checkReferenceFloats(t, "velocity", states[0].VelocityKmPerS[:], want[i][1])
	}
}
