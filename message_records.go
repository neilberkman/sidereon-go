package sidereon

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"unicode/utf8"

	"sidereon.dev/go/v4/internal/native"
)

// The messages have a copy of every item as a Go value, for reading and for
// writing a message from own values or a changed one. The numbers keep every
// digit.

// OEMComment is a comment with its place in its block.
type OEMComment struct {
	// Position is the number of states or covariances of its list before the comment.
	Position int `json:"position"`
	// Text is the comment.
	Text string `json:"text"`
}

// OEMMetadata has the metadata of a segment.
type OEMMetadata struct {
	// ObjectName is OBJECT_NAME of the message.
	ObjectName string `json:"object_name"`
	// ObjectID is OBJECT_ID of the message.
	ObjectID string `json:"object_id"`
	// CenterName is CENTER_NAME of the message.
	CenterName string `json:"center_name"`
	// RefFrame is REF_FRAME of the message.
	RefFrame string `json:"ref_frame"`
	// RefFrameEpoch is REF_FRAME_EPOCH of the message.
	RefFrameEpoch *string `json:"ref_frame_epoch"`
	// TimeSystem is TIME_SYSTEM of the message.
	TimeSystem string `json:"time_system"`
	// StartTime is START_TIME of the message.
	StartTime string `json:"start_time"`
	// StopTime is STOP_TIME of the message.
	StopTime string `json:"stop_time"`
	// UseableStartTime is USEABLE_START_TIME of the message.
	UseableStartTime *string `json:"useable_start_time"`
	// UseableStopTime is USEABLE_STOP_TIME of the message.
	UseableStopTime *string `json:"useable_stop_time"`
	// Interpolation is the recommended interpolation.
	Interpolation *string `json:"interpolation"`
	// InterpolationDegree is the degree of the recommended interpolation.
	InterpolationDegree *uint32 `json:"interpolation_degree"`
	// Comments has the comments of the block.
	Comments []string `json:"comments,omitempty"`
}

// OEMState is one state of an ephemeris.
type OEMState struct {
	// Epoch is the time in the time system of the metadata.
	Epoch string `json:"epoch"`
	// PositionKm is the position in kilometres.
	PositionKm [3]float64 `json:"position_km"`
	// VelocityKmPerS is the velocity in kilometres per second.
	VelocityKmPerS [3]float64 `json:"velocity_km_s"`
	// AccelerationKmPerS2 is the acceleration in kilometres per second squared.
	AccelerationKmPerS2 *[3]float64 `json:"acceleration_km_s2"`
}

// OEMCovariance is one covariance of an ephemeris.
type OEMCovariance struct {
	// Epoch is the time in the time system of the metadata.
	Epoch string `json:"epoch"`
	// CovRefFrame is the frame of the covariance; without one it is that of the metadata.
	CovRefFrame *string `json:"cov_ref_frame"`
	// LowerTriangle has the lower triangle by rows, in km², km²/s and km²/s².
	LowerTriangle [21]float64 `json:"lower_triangle"`
}

// OEMSegment is one segment of an OEM.
type OEMSegment struct {
	// Metadata has the object, the frame and the time system.
	Metadata OEMMetadata `json:"metadata"`
	// DataComments has the comments between the states.
	DataComments []OEMComment `json:"data_comments,omitempty"`
	// States has the states in their order.
	States []OEMState `json:"states,omitempty"`
	// CovarianceComments has the comments of the covariances.
	CovarianceComments []OEMComment `json:"covariance_comments,omitempty"`
	// Covariances has the covariances in their order.
	Covariances []OEMCovariance `json:"covariances,omitempty"`
}

// OEMData has every item of an OEM. An item that the message leaves out is nil. The state
// lines that a reader skipped are not part of it; OEM.SkippedStates has them.
type OEMData struct {
	// CCSDSOEMVers is the version of the message.
	CCSDSOEMVers string `json:"ccsds_oem_vers"`
	// Classification is CLASSIFICATION of the message.
	Classification *string `json:"classification"`
	// CreationDate is CREATION_DATE of the message.
	CreationDate *string `json:"creation_date"`
	// Originator is ORIGINATOR of the message.
	Originator *string `json:"originator"`
	// MessageID is MESSAGE_ID of the message.
	MessageID *string `json:"message_id"`
	// Comments has the comments of the block.
	Comments []string `json:"comments,omitempty"`
	// Segments has the segments in their order.
	Segments []OEMSegment `json:"segments,omitempty"`
}

// OPMMetadata has the metadata of an OPM.
type OPMMetadata struct {
	// ObjectName is OBJECT_NAME of the message.
	ObjectName string `json:"object_name"`
	// ObjectID is OBJECT_ID of the message.
	ObjectID string `json:"object_id"`
	// CenterName is CENTER_NAME of the message.
	CenterName string `json:"center_name"`
	// RefFrame is REF_FRAME of the message.
	RefFrame string `json:"ref_frame"`
	// RefFrameEpoch is REF_FRAME_EPOCH of the message.
	RefFrameEpoch *string `json:"ref_frame_epoch"`
	// TimeSystem is TIME_SYSTEM of the message.
	TimeSystem string `json:"time_system"`
	// Comments has the comments of the block.
	Comments []string `json:"comments,omitempty"`
}

// OPMState is the state of an OPM.
type OPMState struct {
	// Epoch is the time in the time system of the metadata.
	Epoch string `json:"epoch"`
	// PositionKm is the position in kilometres.
	PositionKm [3]float64 `json:"position_km"`
	// VelocityKmPerS is the velocity in kilometres per second.
	VelocityKmPerS [3]float64 `json:"velocity_km_s"`
	// Comments has the comments of the block.
	Comments []string `json:"comments,omitempty"`
}

// OPMKeplerian has the osculating elements of an OPM.
type OPMKeplerian struct {
	// SemiMajorAxisKm is the semi-major axis in kilometres.
	SemiMajorAxisKm float64 `json:"semi_major_axis_km"`
	// Eccentricity is the eccentricity.
	Eccentricity float64 `json:"eccentricity"`
	// InclinationDeg is the inclination in degrees.
	InclinationDeg float64 `json:"inclination_deg"`
	// RAOfAscNodeDeg is the right ascension of the ascending node in degrees.
	RAOfAscNodeDeg float64 `json:"ra_of_asc_node_deg"`
	// ArgOfPericenterDeg is the argument of pericenter in degrees.
	ArgOfPericenterDeg float64 `json:"arg_of_pericenter_deg"`
	// Anomaly is the true or the mean anomaly.
	Anomaly OPMAnomaly `json:"anomaly"`
	// GMKm3PerS2 is the gravitational parameter in km³/s².
	GMKm3PerS2 float64 `json:"gm_km3_s2"`
	// Comments has the comments of the block.
	Comments []string `json:"comments,omitempty"`
}

// OPMSpacecraft has the values of the spacecraft.
type OPMSpacecraft struct {
	// MassKg is the mass in kilograms.
	MassKg *float64 `json:"mass_kg"`
	// SolarRadAreaM2 is the area for the solar radiation in square metres.
	SolarRadAreaM2 *float64 `json:"solar_rad_area_m2"`
	// SolarRadCoeff is the solar radiation coefficient.
	SolarRadCoeff *float64 `json:"solar_rad_coeff"`
	// DragAreaM2 is the area for the drag in square metres.
	DragAreaM2 *float64 `json:"drag_area_m2"`
	// DragCoeff is the drag coefficient.
	DragCoeff *float64 `json:"drag_coeff"`
	// Comments has the comments of the block.
	Comments []string `json:"comments,omitempty"`
}

// OPMCovariance is the covariance of the state of an OPM.
type OPMCovariance struct {
	// CovRefFrame is the frame of the covariance; without one it is that of the metadata.
	CovRefFrame *string `json:"cov_ref_frame"`
	// LowerTriangle has the lower triangle by rows, in km², km²/s and km²/s².
	LowerTriangle [21]float64 `json:"lower_triangle"`
	// Comments has the comments of the block.
	Comments []string `json:"comments,omitempty"`
}

// OPMManeuver is one maneuver of an OPM.
type OPMManeuver struct {
	// EpochIgnition is the time of the ignition.
	EpochIgnition string `json:"epoch_ignition"`
	// DurationS is the duration in seconds.
	DurationS float64 `json:"duration_s"`
	// DeltaMassKg is the change of the mass in kilograms, with its sign.
	DeltaMassKg float64 `json:"delta_mass_kg"`
	// RefFrame is REF_FRAME of the message.
	RefFrame string `json:"ref_frame"`
	// DVKmPerS is the change of the velocity in kilometres per second.
	DVKmPerS [3]float64 `json:"dv_km_s"`
	// Comments has the comments of the block.
	Comments []string `json:"comments,omitempty"`
}

// OPMUserDefined is one parameter of the user.
type OPMUserDefined struct {
	// Parameter is the name without USER_DEFINED_.
	Parameter string `json:"parameter"`
	// Value is the text.
	Value string `json:"value"`
}

// OPMData has every item of an OPM. An item that the message leaves out is nil.
type OPMData struct {
	// CCSDSOPMVers is the version of the message.
	CCSDSOPMVers string `json:"ccsds_opm_vers"`
	// Classification is CLASSIFICATION of the message.
	Classification *string `json:"classification"`
	// CreationDate is CREATION_DATE of the message.
	CreationDate *string `json:"creation_date"`
	// Originator is ORIGINATOR of the message.
	Originator *string `json:"originator"`
	// MessageID is MESSAGE_ID of the message.
	MessageID *string `json:"message_id"`
	// Metadata has the object, the frame and the time system.
	Metadata OPMMetadata `json:"metadata"`
	// State has the state.
	State OPMState `json:"state"`
	// Keplerian has the osculating elements.
	Keplerian *OPMKeplerian `json:"keplerian"`
	// Spacecraft has the values of the spacecraft.
	Spacecraft *OPMSpacecraft `json:"spacecraft"`
	// Covariance has the covariance of the state.
	Covariance *OPMCovariance `json:"covariance"`
	// Comments has the comments of the block.
	Comments []string `json:"comments,omitempty"`
	// Maneuvers has the maneuvers in their order.
	Maneuvers []OPMManeuver `json:"maneuvers,omitempty"`
	// UserDefined has the parameters of the user in their order.
	UserDefined []OPMUserDefined `json:"user_defined,omitempty"`
	// UserDefinedComments has the comments of these parameters.
	UserDefinedComments []string `json:"user_defined_comments,omitempty"`
}

// CDMODParameters has the values of the orbit determination of an object.
type CDMODParameters struct {
	// TimeLastObStart is the start of the time of the last accepted observation.
	TimeLastObStart *string `json:"time_lastob_start"`
	// TimeLastObEnd is the end of the time of the last accepted observation.
	TimeLastObEnd *string `json:"time_lastob_end"`
	// RecommendedODSpanD is the recommended span of the orbit determination in days.
	RecommendedODSpanD *float64 `json:"recommended_od_span_d"`
	// ActualODSpanD is the span that was used, in days.
	ActualODSpanD *float64 `json:"actual_od_span_d"`
	// ObsAvailable is the number of observations.
	ObsAvailable *uint64 `json:"obs_available"`
	// ObsUsed is the number of accepted observations.
	ObsUsed *uint64 `json:"obs_used"`
	// TracksAvailable is the number of tracks.
	TracksAvailable *uint64 `json:"tracks_available"`
	// TracksUsed is the number of accepted tracks.
	TracksUsed *uint64 `json:"tracks_used"`
	// ResidualsAcceptedPct is the share of accepted residuals in percent.
	ResidualsAcceptedPct *float64 `json:"residuals_accepted_pct"`
	// WeightedRMS is the weighted RMS of the residuals.
	WeightedRMS *float64 `json:"weighted_rms"`
	// Comments has the comments of the block.
	Comments []string `json:"comments,omitempty"`
}

// CDMAdditionalParameters has further values of an object.
type CDMAdditionalParameters struct {
	// AreaPCM2 is the area for the collision probability in square metres.
	AreaPCM2 *float64 `json:"area_pc_m2"`
	// AreaDragM2 is the area for the drag in square metres.
	AreaDragM2 *float64 `json:"area_drg_m2"`
	// AreaSRPM2 is the area for the solar radiation in square metres.
	AreaSRPM2 *float64 `json:"area_srp_m2"`
	// MassKg is the mass in kilograms.
	MassKg *float64 `json:"mass_kg"`
	// CDAreaOverMassM2PerKg is the ballistic coefficient in m²/kg.
	CDAreaOverMassM2PerKg *float64 `json:"cd_area_over_mass_m2_kg"`
	// CRAreaOverMassM2PerKg is the solar radiation coefficient in m²/kg.
	CRAreaOverMassM2PerKg *float64 `json:"cr_area_over_mass_m2_kg"`
	// ThrustAccelerationMPerS2 is the acceleration of the thrust in metres per second squared.
	ThrustAccelerationMPerS2 *float64 `json:"thrust_acceleration_m_s2"`
	// SEDRWPerKg is the energy that the drag takes, in watts per kilogram.
	SEDRWPerKg *float64 `json:"sedr_w_kg"`
	// Comments has the comments of the block.
	Comments []string `json:"comments,omitempty"`
}

// CDMObjectData has every item of one object of a CDM.
type CDMObjectData struct {
	// ObjectDesignator is OBJECT_DESIGNATOR of the message.
	ObjectDesignator *string `json:"object_designator"`
	// CatalogName is CATALOG_NAME of the message.
	CatalogName *string `json:"catalog_name"`
	// ObjectName is OBJECT_NAME of the message.
	ObjectName *string `json:"object_name"`
	// InternationalDesignator is INTERNATIONAL_DESIGNATOR of the message.
	InternationalDesignator *string `json:"international_designator"`
	// ObjectType is OBJECT_TYPE of the message.
	ObjectType *string `json:"object_type"`
	// OperatorContactPosition is OPERATOR_CONTACT_POSITION of the message.
	OperatorContactPosition *string `json:"operator_contact_position"`
	// OperatorOrganization is OPERATOR_ORGANIZATION of the message.
	OperatorOrganization *string `json:"operator_organization"`
	// OperatorPhone is OPERATOR_PHONE of the message.
	OperatorPhone *string `json:"operator_phone"`
	// OperatorEmail is OPERATOR_EMAIL of the message.
	OperatorEmail *string `json:"operator_email"`
	// EphemerisName is EPHEMERIS_NAME of the message.
	EphemerisName *string `json:"ephemeris_name"`
	// CovarianceMethod is COVARIANCE_METHOD of the message.
	CovarianceMethod *string `json:"covariance_method"`
	// Maneuverable is MANEUVERABLE of the message.
	Maneuverable *string `json:"maneuverable"`
	// OrbitCenter is ORBIT_CENTER of the message.
	OrbitCenter *string `json:"orbit_center"`
	// RefFrame is REF_FRAME of the message.
	RefFrame *string `json:"ref_frame"`
	// GravityModel is GRAVITY_MODEL of the message.
	GravityModel *string `json:"gravity_model"`
	// AtmosphericModel is ATMOSPHERIC_MODEL of the message.
	AtmosphericModel *string `json:"atmospheric_model"`
	// NBodyPerturbations is N_BODY_PERTURBATIONS of the message.
	NBodyPerturbations *string `json:"n_body_perturbations"`
	// SolarRadPressure is SOLAR_RAD_PRESSURE of the message.
	SolarRadPressure *string `json:"solar_rad_pressure"`
	// EarthTides is EARTH_TIDES of the message.
	EarthTides *string `json:"earth_tides"`
	// IntrackThrust is INTRACK_THRUST of the message.
	IntrackThrust *string `json:"intrack_thrust"`
	// ODParameters has the values of the orbit determination.
	ODParameters CDMODParameters `json:"od_parameters"`
	// AdditionalParameters has the values of the object.
	AdditionalParameters CDMAdditionalParameters `json:"additional_parameters"`
	// State has the position in kilometres and the velocity in kilometres per second.
	State [2][3]float64 `json:"state"`
	// CovarianceRTN is the position covariance as a lower triangle in m²: CR_R, CT_R, CT_T, CN_R, CN_T, CN_N.
	CovarianceRTN [6]float64 `json:"covariance_rtn"`
	// VelocityCovarianceRTN has the rows of the velocity, in m²/s and m²/s².
	VelocityCovarianceRTN *[15]float64 `json:"velocity_covariance_rtn"`
	// DragCovarianceRTN has the row of the drag.
	DragCovarianceRTN *[7]float64 `json:"drag_covariance_rtn"`
	// SRPCovarianceRTN has the row of the solar radiation.
	SRPCovarianceRTN *[8]float64 `json:"srp_covariance_rtn"`
	// ThrustCovarianceRTN has the row of the thrust.
	ThrustCovarianceRTN *[9]float64 `json:"thrust_covariance_rtn"`
	// MetadataComments has the comments of the metadata.
	MetadataComments []string `json:"metadata_comments,omitempty"`
	// StateComments has the comments of the state.
	StateComments []string `json:"state_comments,omitempty"`
	// CovarianceComments has the comments of the covariances.
	CovarianceComments []string `json:"covariance_comments,omitempty"`
}

// CDMData has every item of a CDM. An item that the message leaves out is nil.
type CDMData struct {
	// CCSDSCDMVers is the version of the message.
	CCSDSCDMVers *string `json:"ccsds_cdm_vers"`
	// CreationDate is CREATION_DATE of the message.
	CreationDate *string `json:"creation_date"`
	// Originator is ORIGINATOR of the message.
	Originator *string `json:"originator"`
	// MessageFor is MESSAGE_FOR of the message.
	MessageFor *string `json:"message_for"`
	// MessageID is MESSAGE_ID of the message.
	MessageID *string `json:"message_id"`
	// TCA is the time of the closest approach.
	TCA *string `json:"tca"`
	// MissDistanceM is the distance at the closest approach in metres.
	MissDistanceM *float64 `json:"miss_distance_m"`
	// RelativeSpeedMPerS is the relative speed in metres per second.
	RelativeSpeedMPerS *float64 `json:"relative_speed_m_s"`
	// RelativePositionRTNM is the position of the second object against the first in metres, radial, transverse and normal.
	RelativePositionRTNM [3]*float64 `json:"relative_position_rtn_m"`
	// RelativeVelocityRTNMPerS is the velocity of the second object against the first in metres per second, radial, transverse and normal.
	RelativeVelocityRTNMPerS [3]*float64 `json:"relative_velocity_rtn_m_s"`
	// StartScreenPeriod is START_SCREEN_PERIOD of the message.
	StartScreenPeriod *string `json:"start_screen_period"`
	// StopScreenPeriod is STOP_SCREEN_PERIOD of the message.
	StopScreenPeriod *string `json:"stop_screen_period"`
	// ScreenVolumeFrame is SCREEN_VOLUME_FRAME of the message.
	ScreenVolumeFrame *string `json:"screen_volume_frame"`
	// ScreenVolumeShape is SCREEN_VOLUME_SHAPE of the message.
	ScreenVolumeShape *string `json:"screen_volume_shape"`
	// ScreenVolumeM has the sizes of the screening volume in metres.
	ScreenVolumeM [3]*float64 `json:"screen_volume_m"`
	// ScreenEntryTime is SCREEN_ENTRY_TIME of the message.
	ScreenEntryTime *string `json:"screen_entry_time"`
	// ScreenExitTime is SCREEN_EXIT_TIME of the message.
	ScreenExitTime *string `json:"screen_exit_time"`
	// CollisionProbability is the collision probability.
	CollisionProbability *float64 `json:"collision_probability"`
	// CollisionProbabilityMethod is COLLISION_PROBABILITY_METHOD of the message.
	CollisionProbabilityMethod *string `json:"collision_probability_method"`
	// HardBodyRadiusM is the combined radius in metres.
	HardBodyRadiusM *float64 `json:"hard_body_radius_m"`
	// Object1 is the first object.
	Object1 CDMObjectData `json:"object1"`
	// Object2 is the second object.
	Object2 CDMObjectData `json:"object2"`
	// Comments has the comments of the block.
	Comments []string `json:"comments,omitempty"`
	// RelativeComments has the comments of the relative state.
	RelativeComments []string `json:"relative_comments,omitempty"`
}

// OPMAnomaly is the anomaly of the osculating elements. Exactly one field is
// stated.
type OPMAnomaly struct {
	// TrueDeg is the true anomaly in degrees.
	TrueDeg *float64 `json:"true,omitempty"`
	// MeanDeg is the mean anomaly in degrees.
	MeanDeg *float64 `json:"mean,omitempty"`
}

// readMessage decodes the values of a message.
func readMessage[T any](data []byte, err error) (T, error) {
	var value T
	if err != nil {
		return value, publicError(err)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&value); err != nil {
		var none T
		return none, fmt.Errorf("sidereon: message values: %w", err)
	}
	return value, nil
}

// writeMessage encodes the values of a message. JSON has no form for a number
// that is not finite, and encoding/json would replace text that is not UTF-8.
func writeMessage(value any) ([]byte, error) {
	if !validText(reflect.ValueOf(value)) {
		return nil, refusedArgument("a text of the message is not valid UTF-8")
	}
	data, err := json.Marshal(value)
	if err != nil {
		return nil, refusedArgument("message values: " + err.Error())
	}
	return data, nil
}

func validText(value reflect.Value) bool {
	switch value.Kind() {
	case reflect.String:
		return utf8.ValidString(value.String())
	case reflect.Pointer:
		return value.IsNil() || validText(value.Elem())
	case reflect.Struct:
		for i := range value.NumField() {
			if !validText(value.Field(i)) {
				return false
			}
		}
	case reflect.Slice:
		for i := range value.Len() {
			if !validText(value.Index(i)) {
				return false
			}
		}
	}
	return true
}

// Snapshot returns a copy of every item of the message.
func (m *CDM) Snapshot() (CDMData, error) {
	if m == nil || m.handle == nil {
		return CDMData{}, ErrClosed
	}
	return readMessage[CDMData](m.handle.SnapshotJSON())
}

// NewCDMFromData makes a message from its items, such as those of Snapshot after a
// change. A message that can be written neither as KVN nor as XML is refused.
func NewCDMFromData(data CDMData) (*CDM, error) {
	text, err := writeMessage(data)
	if err != nil {
		return nil, err
	}
	handle, err := native.CdmFromSnapshotJSON(text)
	if err != nil {
		return nil, publicError(err)
	}
	return &CDM{handle: handle}, nil
}

// Snapshot returns a copy of every item of the message.
func (m *OEM) Snapshot() (OEMData, error) {
	if m == nil || m.native == nil {
		return OEMData{}, ErrClosed
	}
	return readMessage[OEMData](m.native.SnapshotJSON())
}

// NewOEMFromData makes a message from its items, such as those of Snapshot after a
// change. A message that can be written neither as KVN nor as XML is refused.
func NewOEMFromData(data OEMData) (*OEM, error) {
	text, err := writeMessage(data)
	if err != nil {
		return nil, err
	}
	handle, err := native.OEMFromSnapshotJSON(text)
	if err != nil {
		return nil, publicError(err)
	}
	return &OEM{native: handle}, nil
}

// Snapshot returns a copy of every item of the message.
func (m *OPM) Snapshot() (OPMData, error) {
	if m == nil || m.native == nil {
		return OPMData{}, ErrClosed
	}
	return readMessage[OPMData](m.native.SnapshotJSON())
}

// NewOPMFromData makes a message from its items, such as those of Snapshot after a
// change. A message that can be written neither as KVN nor as XML is refused.
func NewOPMFromData(data OPMData) (*OPM, error) {
	text, err := writeMessage(data)
	if err != nil {
		return nil, err
	}
	handle, err := native.OPMFromSnapshotJSON(text)
	if err != nil {
		return nil, publicError(err)
	}
	return &OPM{native: handle}, nil
}

// CDMRelativeState is the state of the second object against the first. A number
// that the message leaves out is NaN.
type CDMRelativeState struct {
	// MissDistanceM is the distance at the closest approach in metres.
	MissDistanceM float64
	// RelativeSpeedMPerS is the relative speed at the closest approach in metres per
	// second.
	RelativeSpeedMPerS float64
	// PositionRTNM is the relative position in metres, radial, transverse and normal
	// to the first object.
	PositionRTNM [3]float64
	// VelocityRTNMPerS is the relative velocity in metres per second in the same
	// directions.
	VelocityRTNMPerS [3]float64
}

// RelativeState returns the relative state of the CDM.
func (c *CDM) RelativeState() (CDMRelativeState, error) {
	if c == nil || c.handle == nil {
		return CDMRelativeState{}, ErrClosed
	}
	value, err := c.handle.RelativeState()
	return CDMRelativeState(value), publicError(err)
}

// OrbitMessageState is one state of an orbit message, in the frame and the time
// system of its metadata.
type OrbitMessageState struct {
	// PositionKm is the position in kilometres.
	PositionKm [3]float64
	// VelocityKmPerS is the velocity in kilometres per second.
	VelocityKmPerS [3]float64
	// HasAcceleration reports whether the message states an acceleration.
	HasAcceleration bool
	// AccelerationKmPerS2 is the acceleration in kilometres per second squared, zero
	// without one.
	AccelerationKmPerS2 [3]float64
}

// SegmentStates returns the states of a segment. Snapshot has their epochs.
func (o *OEM) SegmentStates(segment int) ([]OrbitMessageState, error) {
	if o == nil || o.native == nil {
		return nil, ErrClosed
	}
	values, err := o.native.SegmentStates(segment)
	return orbitMap(values, func(value native.OrbitMessageState) OrbitMessageState { return OrbitMessageState(value) }), publicError(err)
}

// SegmentCovariances returns the covariances of a segment as symmetric matrices in
// km², km²/s and km²/s². The numbers are those of the message, which can fall
// short of a positive semidefinite matrix by their rounding; Covariance6.Validate
// checks one.
func (o *OEM) SegmentCovariances(segment int) ([]Covariance6, error) {
	if o == nil || o.native == nil {
		return nil, ErrClosed
	}
	values, err := o.native.SegmentCovariances(segment)
	return orbitMap(values, func(value [6][6]float64) Covariance6 { return Covariance6{Values: value} }), publicError(err)
}

// State returns the state of the OPM. It has no acceleration.
func (o *OPM) State() (OrbitMessageState, error) {
	if o == nil || o.native == nil {
		return OrbitMessageState{}, ErrClosed
	}
	value, err := o.native.State()
	return OrbitMessageState(value), publicError(err)
}

// Covariance returns the covariance of the OPM as a symmetric matrix in km²,
// km²/s and km²/s², or nil where the message has none.
func (o *OPM) Covariance() (*Covariance6, error) {
	if o == nil || o.native == nil {
		return nil, ErrClosed
	}
	value, present, err := o.native.Covariance()
	if err != nil || !present {
		return nil, publicError(err)
	}
	return &Covariance6{Values: value}, nil
}
