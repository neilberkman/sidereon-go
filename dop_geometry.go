package sidereon

import (
	"fmt"

	"sidereon.dev/go/v4/internal/native"
)

func matrixOf9(value [9]float64) (out [3][3]float64) {
	for i, v := range value {
		out[i/3][i%3] = v
	}
	return out
}

func nineOf(value [3][3]float64) (out [9]float64) {
	for i := range out {
		out[i] = value[i/3][i%3]
	}
	return out
}

func designRows(rows [][]float64, weights []float64) (values []float64, dimension int, err error) {
	if len(rows) != len(weights) {
		return nil, 0, refusedArgument("design rows and weights have different lengths")
	}
	if len(rows) == 0 || len(rows[0]) < 3 || len(rows[0]) > 4 {
		return nil, 0, refusedArgument("a design row has two or three position derivatives and the one of the clock")
	}
	for i, row := range rows {
		if len(row) != len(rows[0]) {
			return nil, 0, refusedArgument(fmt.Sprintf("design row %d has %d values instead of %d", i, len(row), len(rows[0])))
		}
		values = append(values, row...)
	}
	return values, len(rows[0]) - 1, nil
}

// DOPFromDesignRows forms the DOP values of design rows. A row holds the derivatives by
// two or three position axes and, last, the one by the clock; all rows have the same
// length. rotation is applied to the position block before the horizontal and vertical
// values are formed: the identity for rows of a local frame, or ECEFToENURotation for
// Earth-fixed ones. A geometry without a DOP returns StatusSolve.
func DOPFromDesignRows(rows [][]float64, weights []float64, rotation [3][3]float64) (DOP, error) {
	values, dimension, err := designRows(rows, weights)
	if err != nil {
		return DOP{}, err
	}
	v, err := native.DopFromDesignRows(values, weights, dimension, nineOf(rotation))
	if err != nil {
		return DOP{}, publicError(err)
	}
	return DOP(v), nil
}

// DesignCofactor holds the cofactor matrices of design rows.
type DesignCofactor struct {
	// State is the cofactor in the order of the columns of a row.
	State [][]float64
	// Position is the position block. An axis without a column is zero.
	Position [3][3]float64
	// PositionRotated is Position turned by the stated rotation.
	PositionRotated [3][3]float64
}

// GeometryCofactorFromDesignRows forms the cofactor matrices of design rows. The
// arguments are those of DOPFromDesignRows.
func GeometryCofactorFromDesignRows(rows [][]float64, weights []float64, rotation [3][3]float64) (DesignCofactor, error) {
	values, dimension, err := designRows(rows, weights)
	if err != nil {
		return DesignCofactor{}, err
	}
	v, err := native.DopCofactorFromDesignRows(values, weights, dimension, nineOf(rotation))
	if err != nil {
		return DesignCofactor{}, publicError(err)
	}
	out := DesignCofactor{Position: matrixOf9(v.Position), PositionRotated: matrixOf9(v.PositionRotated)}
	for size := dimension + 1; len(v.State) >= size; v.State = v.State[size:] {
		out.State = append(out.State, v.State[:size:size])
	}
	return out, nil
}

// GeometryCofactor holds the cofactor matrices of a satellite geometry with one receiver
// clock: the covariance for ranges of unit variance.
type GeometryCofactor struct {
	// State is the cofactor of X, Y, Z and the clock.
	State [4][4]float64
	// PositionECEF is the Earth-fixed position block.
	PositionECEF [3][3]float64
	// PositionENU is the position block in east, north and up.
	PositionENU [3][3]float64
}

func geometryInputs(los []LineOfSight, weights []float64) ([]native.LineOfSight, error) {
	if len(los) != len(weights) {
		return nil, refusedArgument("lines of sight and weights have different lengths")
	}
	out := make([]native.LineOfSight, len(los))
	for i, value := range los {
		out[i] = native.LineOfSight(value)
	}
	return out, nil
}

// GeometryCofactorOf forms the cofactor matrices of a satellite geometry. los and weights
// are those of ComputeDOPWithConvention.
func GeometryCofactorOf(los []LineOfSight, weights []float64, receiver Geodetic, convention ENUConvention) (GeometryCofactor, error) {
	lines, err := geometryInputs(los, weights)
	if err != nil {
		return GeometryCofactor{}, err
	}
	v, err := native.DopCofactor(lines, weights, native.Geodetic(receiver), uint32(convention))
	if err != nil {
		return GeometryCofactor{}, publicError(err)
	}
	out := GeometryCofactor{PositionECEF: matrixOf9(v.PositionECEF), PositionENU: matrixOf9(v.PositionENU)}
	for i, value := range v.State {
		out.State[i/4][i%4] = value
	}
	return out, nil
}

// GeometryPositionCovariance is the position covariance of a satellite geometry.
type GeometryPositionCovariance struct {
	// ECEFM2 is Earth-fixed, in square metres.
	ECEFM2 [3][3]float64
	// ENUM2 is in east, north and up, in square metres.
	ENUM2 [3][3]float64
}

// PositionCovarianceFromGeometry forms the position covariance of a satellite geometry
// with one receiver clock. rangeVarianceM2 multiplies the cofactor: the variance of a
// range where the weights are 1, or 1 where the weights are inverse variances.
func PositionCovarianceFromGeometry(los []LineOfSight, weights []float64, receiver Geodetic, rangeVarianceM2 float64) (GeometryPositionCovariance, error) {
	lines, err := geometryInputs(los, weights)
	if err != nil {
		return GeometryPositionCovariance{}, err
	}
	ecef, enu, err := native.DopPositionCovariance(lines, weights, native.Geodetic(receiver), rangeVarianceM2)
	if err != nil {
		return GeometryPositionCovariance{}, publicError(err)
	}
	return GeometryPositionCovariance{ECEFM2: matrixOf9(ecef), ENUM2: matrixOf9(enu)}, nil
}

// ECEFToENURotation returns the matrix that turns Earth-fixed differences into east,
// north and up at the receiver.
func ECEFToENURotation(receiver Geodetic) ([3][3]float64, error) {
	v, err := native.DopRotation(native.Geodetic(receiver))
	return matrixOf9(v), publicError(err)
}

// RotateCovarianceECEFToENU turns an Earth-fixed position covariance into east, north and
// up at the receiver.
func RotateCovarianceECEFToENU(covarianceECEFM2 [3][3]float64, receiver Geodetic) ([3][3]float64, error) {
	v, err := native.DopRotateCovariance(nineOf(covarianceECEFM2), native.Geodetic(receiver))
	return matrixOf9(v), publicError(err)
}

// HorizontalErrorEllipse forms the horizontal confidence ellipse of a position covariance
// in east, north and up. The axes are in metres, and the orientation of the major axis
// counts from east toward north.
func HorizontalErrorEllipse(covarianceENUM2 [3][3]float64, confidence float64) (ErrorEllipse2, error) {
	v, err := native.DopHorizontalErrorEllipse(nineOf(covarianceENUM2), confidence)
	return ErrorEllipse2(v), publicError(err)
}

// ErrorEllipseFromGeometry forms the horizontal confidence ellipse of a satellite
// geometry. rangeVarianceM2 is that of PositionCovarianceFromGeometry.
func ErrorEllipseFromGeometry(los []LineOfSight, weights []float64, receiver Geodetic, rangeVarianceM2, confidence float64) (ErrorEllipse2, error) {
	lines, err := geometryInputs(los, weights)
	if err != nil {
		return ErrorEllipse2{}, err
	}
	v, err := native.DopErrorEllipse(lines, weights, native.Geodetic(receiver), rangeVarianceM2, confidence)
	return ErrorEllipse2(v), publicError(err)
}
