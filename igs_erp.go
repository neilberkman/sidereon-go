package sidereon

import (
	"bytes"
	"encoding/json"

	"sidereon.dev/go/v4/internal/native"
)

// IGSERPEvalOptions controls zonal-tide restoration and out-of-range extrapolation for IGSERP.EvaluateAtUTCMJD.
type IGSERPEvalOptions struct {
	// RestoreZonalTides restores IERS 2010 zonal tides on regularized UT1R/UT1S series when true; false refuses regularized series.
	RestoreZonalTides bool
	// Extrapolate uses RTKLIB boundary extrapolation outside table coverage when true; false requires coverage.
	Extrapolate bool
}

// IGSERPValue holds interpolated Earth rotation parameters at one UTC Modified Julian Date.
type IGSERPValue struct {
	// MJDUTC is the queried UTC Modified Julian Date.
	MJDUTC float64
	// XpRad is the x polar-motion coordinate in radians.
	XpRad float64
	// YpRad is the y polar-motion coordinate in radians.
	YpRad float64
	// UT1MinusUTCS is UT1 minus UTC in seconds.
	UT1MinusUTCS float64
	// UT1MinusTAIS is UT1 minus TAI in seconds.
	UT1MinusTAIS float64
	// LODSD is excess length of day in seconds per day.
	LODSD float64
	// XprRadD is the x polar-motion rate in radians per day when HasXpr is true.
	XprRadD float64
	// YprRadD is the y polar-motion rate in radians per day when HasYpr is true.
	YprRadD float64
	// HasXpr reports whether XprRadD was populated from the ERP file.
	HasXpr bool
	// HasYpr reports whether YprRadD was populated from the ERP file.
	HasYpr bool
	// Extrapolated reports whether the query fell outside table coverage and used extrapolation.
	Extrapolated bool
	// ZonalTidesRestored reports whether IERS 2010 zonal tides were restored for this evaluation.
	ZonalTidesRestored bool
}

// IGSERPCorrelations holds optional pole/UT1 correlation coefficients on one ERP row.
type IGSERPCorrelations struct {
	XY   float64 `json:"xy"`
	XUT1 float64 `json:"x_ut1"`
	YUT1 float64 `json:"y_ut1"`
}

// IGSERPNutationOffset holds optional celestial pole or nutation offsets on one ERP row.
type IGSERPNutationOffset struct {
	DPsiRad      *float64 `json:"dpsi_rad,omitempty"`
	DEpsRad      *float64 `json:"deps_rad,omitempty"`
	DPsiSigmaRad *float64 `json:"dpsi_sigma_rad,omitempty"`
	DEpsSigmaRad *float64 `json:"deps_sigma_rad,omitempty"`
	DXRad        *float64 `json:"dx_rad,omitempty"`
	DYRad        *float64 `json:"dy_rad,omitempty"`
	DXSigmaRad   *float64 `json:"dx_sigma_rad,omitempty"`
	DYSigmaRad   *float64 `json:"dy_sigma_rad,omitempty"`
}

// IGSERPRecord holds one parsed native row from an IGS ERP file in radians and seconds.
type IGSERPRecord struct {
	MJDUTC       float64               `json:"mjd_utc"`
	XpRad        float64               `json:"xp_rad"`
	YpRad        float64               `json:"yp_rad"`
	UT1S         float64               `json:"ut1_s"`
	LODSD        float64               `json:"lod_s_d"`
	XpSigmaRad   *float64              `json:"xp_sigma_rad"`
	YpSigmaRad   *float64              `json:"yp_sigma_rad"`
	UT1SigmaS    *float64              `json:"ut1_sigma_s"`
	LODSigmaSD   *float64              `json:"lod_sigma_s_d"`
	Nr           *int64                `json:"nr"`
	Nf           *int64                `json:"nf"`
	Nt           *int64                `json:"nt"`
	XprRadD      *float64              `json:"xpr_rad_d"`
	YprRadD      *float64              `json:"ypr_rad_d"`
	XprSigmaRadD *float64              `json:"xpr_sigma_rad_d"`
	YprSigmaRadD *float64              `json:"ypr_sigma_rad_d"`
	Correlations *IGSERPCorrelations   `json:"correlations"`
	Nutation     *IGSERPNutationOffset `json:"nutation"`
}

// IGSERPDocument holds the parsed IGS ERP header metadata, native rows, and raw JSON bytes.
type IGSERPDocument struct {
	Version       uint8           `json:"version"`
	UT1Convention string          `json:"ut1_convention"`
	LODConvention string          `json:"lod_convention"`
	Comments      []string        `json:"comments"`
	Records       []IGSERPRecord  `json:"records"`
	Raw           json.RawMessage `json:"-"`
}

// IGSERP owns a parsed IGS Earth Rotation Parameters version 2 file.
// Read methods may run concurrently. Close is idempotent. The handle must not
// be copied after first use.
type IGSERP struct {
	_      noCopy
	native *native.IGSERP
}

// ParseIGSERP parses IGS ERP version 2 bytes.
func ParseIGSERP(data []byte) (*IGSERP, error) {
	handle, err := native.ParseIGSERP(data)
	if err != nil {
		return nil, publicError(err)
	}
	return &IGSERP{native: handle}, nil
}

// Close releases the native IGS ERP handle and is idempotent.
func (e *IGSERP) Close() error {
	if e == nil || e.native == nil {
		return nil
	}
	return publicError(e.native.Close())
}

// EvaluateAtUTCMJD interpolates Earth rotation parameters at the given UTC Modified Julian Date.
// Passing nil options requires strict coverage and refuses regularized UT1R/UT1S series.
func (e *IGSERP) EvaluateAtUTCMJD(mjdUTC float64, options *IGSERPEvalOptions) (IGSERPValue, error) {
	if e == nil || e.native == nil {
		return IGSERPValue{}, ErrClosed
	}
	var nOpts *native.IGSERPEvalOptions
	if options != nil {
		nOpts = &native.IGSERPEvalOptions{
			RestoreZonalTides: options.RestoreZonalTides,
			Extrapolate:       options.Extrapolate,
		}
	}
	v, err := e.native.EvaluateAtUTCMJD(mjdUTC, nOpts)
	return IGSERPValue{
		MJDUTC:             v.MJDUTC,
		XpRad:              v.XpRad,
		YpRad:              v.YpRad,
		UT1MinusUTCS:       v.UT1MinusUTCS,
		UT1MinusTAIS:       v.UT1MinusTAIS,
		LODSD:              v.LODSD,
		XprRadD:            v.XprRadD,
		YprRadD:            v.YprRadD,
		HasXpr:             v.HasXpr,
		HasYpr:             v.HasYpr,
		Extrapolated:       v.Extrapolated,
		ZonalTidesRestored: v.ZonalTidesRestored,
	}, publicError(err)
}

// RecordsJSON returns the native JSON serialization of the IGS ERP header and native rows.
func (e *IGSERP) RecordsJSON() ([]byte, error) {
	if e == nil || e.native == nil {
		return nil, ErrClosed
	}
	raw, err := e.native.RecordsJSON()
	return raw, publicError(err)
}

// Records returns the decoded IGS ERP header metadata and native rows while retaining raw JSON bytes.
func (e *IGSERP) Records() (IGSERPDocument, error) {
	raw, err := e.RecordsJSON()
	if err != nil {
		return IGSERPDocument{}, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	var doc IGSERPDocument
	if err := dec.Decode(&doc); err != nil {
		return IGSERPDocument{}, err
	}
	doc.Raw = append(json.RawMessage(nil), raw...)
	return doc, nil
}

// ToIERS2010Provider converts the IGS ERP table into an IERS2010EarthOrientationProvider for frame and propagation APIs.
// A table with adjacent records out of order or more than 37 days apart is refused.
// A day without celestial pole offsets keeps them as missing, and a
// transformation that needs them is refused; ToIERS2010ProviderWithPolicy
// chooses otherwise.
func (e *IGSERP) ToIERS2010Provider(restoreZonalTides bool) (*IERS2010EarthOrientationProvider, error) {
	return e.ToIERS2010ProviderWithPolicy(restoreZonalTides, EOPMissingFieldKeep)
}

// ToIERS2010ProviderWithPolicy is ToIERS2010Provider with a policy for the days
// without celestial pole offsets. Zero offsets leave out up to about 0.45
// milliarcseconds: 14 mm on the ground and 60 mm at a GPS orbit.
func (e *IGSERP) ToIERS2010ProviderWithPolicy(restoreZonalTides bool, missingCelestialPole EOPMissingFieldPolicy) (*IERS2010EarthOrientationProvider, error) {
	if e == nil || e.native == nil {
		return nil, ErrClosed
	}
	provider, err := e.native.ToIERS2010Provider(restoreZonalTides, uint32(missingCelestialPole))
	if err != nil {
		return nil, publicError(err)
	}
	return publicIERS2010EarthOrientationProvider(provider), nil
}
