//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
*/
import "C"

import (
	"errors"
	"runtime"
	"sync"
	"unsafe"
)

const _ = uint(MaxProductRedirects-C.SIDEREON_MAX_PRODUCT_REDIRECTS) + uint(C.SIDEREON_MAX_PRODUCT_REDIRECTS-MaxProductRedirects)

func requestBytes(value string) (*C.uint8_t, C.size_t) {
	if value == "" {
		return nil, 0
	}
	return (*C.uint8_t)(unsafe.Pointer(unsafe.StringData(value))), C.size_t(len(value))
}

func productRequestTargetLocked(call func(**C.SidereonProductRequestTarget) C.enum_SidereonStatus) (ProductRequestTarget, error) {
	var pointer *C.SidereonProductRequestTarget
	err := statusErrorLocked(uint32(call(&pointer)))
	if pointer != nil {
		defer C.sidereon_product_request_target_free(pointer)
	}
	if err != nil {
		return ProductRequestTarget{}, err
	}
	if pointer == nil {
		return ProductRequestTarget{}, missingNativeHandle("product request target")
	}
	var info C.SidereonProductRequestTargetInfo
	if err := statusErrorLocked(uint32(C.sidereon_product_request_target_info(pointer, &info))); err != nil {
		return ProductRequestTarget{}, err
	}
	url, err := copyNativeBytesLocked("product request address", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_product_request_target_url(pointer, out, n, w, r)
	})
	if err != nil {
		return ProductRequestTarget{}, err
	}
	host, err := copyNativeBytesLocked("product request host", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_product_request_target_host(pointer, out, n, w, r)
	})
	if err != nil {
		return ProductRequestTarget{}, err
	}
	return ProductRequestTarget{URL: string(url), Host: string(host), Credentials: uint32(info.credentials), UpgradedFromHTTP: bool(info.upgraded_from_http)}, nil
}

func ProductRequestTargetFor(source DistributionSource, url string) (target ProductRequestTarget, err error) {
	withCThread(func() {
		target, err = productRequestTargetLocked(func(out **C.SidereonProductRequestTarget) C.enum_SidereonStatus {
			pointer, length := requestBytes(url)
			return C.sidereon_product_request_target(C.uint32_t(source), pointer, length, out, nil)
		})
	})
	runtime.KeepAlive(url)
	return target, err
}

func ResolveProductRedirect(source DistributionSource, current, location string, redirectsFollowed uint8) (target ProductRequestTarget, err error) {
	withCThread(func() {
		target, err = productRequestTargetLocked(func(out **C.SidereonProductRequestTarget) C.enum_SidereonStatus {
			currentPointer, currentLength := requestBytes(current)
			locationPointer, locationLength := requestBytes(location)
			return C.sidereon_resolve_product_redirect(C.uint32_t(source), currentPointer, currentLength, locationPointer, locationLength, C.uint8_t(redirectsFollowed), out, nil)
		})
	})
	runtime.KeepAlive(current)
	runtime.KeepAlive(location)
	return target, err
}

func CatalogSourceAction(outcome uint32) (uint32, error) {
	var action C.enum_SidereonProductSourceAction
	err := callStatus(func() uint32 { return uint32(C.sidereon_catalog_source_action(C.uint32_t(outcome), &action)) })
	return uint32(action), err
}

func SummarizeCatalogSources(outcomes []uint32) (ProductSourceSummary, error) {
	var pointer *C.uint32_t
	if len(outcomes) > 0 {
		pointer = (*C.uint32_t)(unsafe.Pointer(&outcomes[0]))
	}
	var out C.SidereonProductSourceSummary
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_summarize_catalog_sources(pointer, C.size_t(len(outcomes)), &out))
	})
	runtime.KeepAlive(outcomes)
	if err != nil {
		return ProductSourceSummary{}, err
	}
	attempt, err := sizeTToInt(out.attempt, "product source attempt")
	return ProductSourceSummary{Kind: uint32(out.kind), Attempt: attempt}, err
}

func CenterFailurePolicyDefault() (uint32, error) {
	var policy C.enum_SidereonCenterFailurePolicy
	err := callStatus(func() uint32 { return uint32(C.sidereon_center_failure_policy_default(&policy)) })
	return uint32(policy), err
}

func CenterAbsenceReasonCode(reason uint32) (string, error) {
	return nativeCode("center absence reason", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_center_absence_reason_code(C.uint32_t(reason), out, n, w, r)
	})
}

func CenterAbsenceReasonIsFailure(reason uint32) (bool, error) {
	var out C.bool
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_center_absence_reason_is_failure(C.uint32_t(reason), &out))
	})
	return bool(out), err
}

// nativeCode copies a text code of the library.
func nativeCode(label string, call nativeBytesCall) (code string, err error) {
	withCThread(func() {
		var value []byte
		value, err = copyNativeBytesLocked(label, call)
		code = string(value)
	})
	return code, err
}

func AcquisitionFailureKindCode(kind uint32) (string, error) {
	return nativeCode("acquisition failure name", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_acquisition_failure_kind_code(C.uint32_t(kind), out, n, w, r)
	})
}

func AcquisitionFailureKindFromCode(code string) (uint32, bool, error) {
	var kind C.enum_SidereonAcquisitionFailureKind
	var present C.bool
	pointer, length := requestBytes(code)
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_acquisition_failure_kind_from_code(pointer, length, &kind, &present))
	})
	runtime.KeepAlive(code)
	return uint32(kind), bool(present), err
}

func AcquisitionFailureKindFromStatus(status uint16, credentialsStated bool) (uint32, bool, error) {
	var kind C.enum_SidereonAcquisitionFailureKind
	var present C.bool
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_acquisition_failure_kind_from_status(C.uint16_t(status), C.bool(credentialsStated), &kind, &present))
	})
	return uint32(kind), bool(present), err
}

func AcquisitionFailureKindIsOwnHost(kind uint32) (bool, error) {
	var out C.bool
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_acquisition_failure_kind_is_own_host(C.uint32_t(kind), &out))
	})
	return bool(out), err
}

func AcquisitionFailureOutcome(kind uint32, source DistributionSource, status uint16, transport uint32, url string) (uint32, error) {
	var outcome C.enum_SidereonProductSourceOutcome
	pointer, length := requestBytes(url)
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_acquisition_failure_outcome(C.uint32_t(kind), C.uint32_t(source), C.uint16_t(status), C.uint32_t(transport), pointer, length, &outcome))
	})
	runtime.KeepAlive(url)
	return uint32(outcome), err
}

func TransportFailureKindCode(kind uint32, number int64) (string, error) {
	return nativeCode("transport failure name", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_transport_failure_kind_code(C.uint32_t(kind), C.int64_t(number), out, n, w, r)
	})
}

func TransportFailureKindFromCode(code string) (uint32, int64, bool, error) {
	var kind C.enum_SidereonTransportFailureKind
	var number C.int64_t
	var present C.bool
	pointer, length := requestBytes(code)
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_transport_failure_kind_from_code(pointer, length, &kind, &number, &present))
	})
	runtime.KeepAlive(code)
	return uint32(kind), int64(number), bool(present), err
}

func NextCandidateWalkStep(candidates, sources int, attempts []CandidateAttempt) (CandidateWalkStep, error) {
	if candidates < 0 || sources < 0 {
		return CandidateWalkStep{}, invalidArgument("the numbers of candidates and sources must not be negative")
	}
	rows := make([]C.SidereonCandidateAttempt, len(attempts))
	for i, attempt := range attempts {
		if attempt.Candidate < 0 || attempt.Source < 0 {
			return CandidateWalkStep{}, invalidArgument("the positions of an attempt must not be negative")
		}
		rows[i].candidate, rows[i].source = C.size_t(attempt.Candidate), C.size_t(attempt.Source)
		rows[i].delivered, rows[i].outcome = C.bool(attempt.Delivered), C.uint32_t(attempt.Outcome)
	}
	var pointer *C.SidereonCandidateAttempt
	if len(rows) > 0 {
		pointer = &rows[0]
	}
	var out C.SidereonCandidateWalkStep
	if err := callStatus(func() uint32 {
		return uint32(C.sidereon_candidate_walk_step(C.size_t(candidates), C.size_t(sources), pointer, C.size_t(len(rows)), &out))
	}); err != nil {
		return CandidateWalkStep{}, err
	}
	candidate, candidateErr := sizeTToInt(out.candidate, "candidate")
	source, sourceErr := sizeTToInt(out.source, "candidate source")
	attempt, attemptErr := sizeTToInt(out.attempt, "candidate attempt")
	return CandidateWalkStep{Kind: uint32(out.kind), Candidate: candidate, Source: source, HasAttempt: bool(out.has_attempt), Attempt: attempt},
		errors.Join(candidateErr, sourceErr, attemptErr)
}

func CenterAbsenceReasonFromCode(code string) (uint32, bool, error) {
	var reason C.enum_SidereonCenterAbsenceReason
	var present C.bool
	pointer, length := requestBytes(code)
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_center_absence_reason_from_code(pointer, length, &reason, &present))
	})
	runtime.KeepAlive(code)
	return uint32(reason), bool(present), err
}

func CenterAbsenceReasonFromFailure(kind uint32) (uint32, bool, error) {
	var reason C.enum_SidereonCenterAbsenceReason
	var present C.bool
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_center_absence_reason_from_failure(C.uint32_t(kind), &reason, &present))
	})
	return uint32(reason), bool(present), err
}

// CommonIssuePlan guards the plan, which allows one call at a time.
type CommonIssuePlan struct {
	mu     sync.Mutex
	handle *positioningHandle
}

func NewCommonIssuePlan(centers []string, target CommonIssueTarget, requirement uint32, atLeast int) (*CommonIssuePlan, error) {
	if atLeast < 0 {
		return nil, invalidArgument("the number of centers must not be negative")
	}
	alloc := &cRtkAlloc{}
	defer alloc.close()
	var pointer *C.SidereonCommonIssuePlan
	var err error
	withCThread(func() {
		var codes unsafe.Pointer
		codes, err = alloc.malloc(uintptr(len(centers))*unsafe.Sizeof((*C.char)(nil)), "center codes")
		if err != nil {
			return
		}
		slots := unsafe.Slice((**C.char)(codes), len(centers))
		for i, center := range centers {
			if slots[i], err = alloc.cstring(center, "center code"); err != nil {
				return
			}
		}
		err = statusErrorLocked(uint32(C.sidereon_common_issue_plan_new((**C.char)(codes), C.size_t(len(centers)),
			C.int32_t(target.Year), C.uint8_t(target.Month), C.uint8_t(target.Day), C.uint8_t(target.Hour), C.uint8_t(target.Minute), C.uint8_t(target.Second),
			C.uint32_t(requirement), C.size_t(atLeast), &pointer)))
	})
	if err != nil {
		if pointer != nil {
			withCThread(func() { C.sidereon_common_issue_plan_free(pointer) })
		}
		return nil, err
	}
	if pointer == nil {
		return nil, missingNativeHandle("common issue plan")
	}
	return &CommonIssuePlan{handle: newPositioningHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		C.sidereon_common_issue_plan_free((*C.SidereonCommonIssuePlan)(value))
	})}, nil
}

func (plan *CommonIssuePlan) with(fn func(*C.SidereonCommonIssuePlan) error) error {
	if plan == nil || plan.handle == nil {
		return ErrClosed
	}
	plan.mu.Lock()
	defer plan.mu.Unlock()
	return plan.handle.with(func(value unsafe.Pointer) (err error) {
		withCThread(func() { err = fn((*C.SidereonCommonIssuePlan)(value)) })
		return err
	})
}

func (plan *CommonIssuePlan) Close() error {
	if plan == nil || plan.handle == nil {
		return nil
	}
	return plan.handle.close()
}

func (plan *CommonIssuePlan) Step() (CommonIssueStep, error) {
	var out C.SidereonCommonIssueStep
	if err := plan.with(func(value *C.SidereonCommonIssuePlan) error {
		return statusErrorLocked(uint32(C.sidereon_common_issue_plan_step(value, &out)))
	}); err != nil {
		return CommonIssueStep{}, err
	}
	count, err := sizeTToInt(out.available_count, "available center count")
	return CommonIssueStep{
		Kind:   uint32(out.kind),
		Center: fixedCString((*C.char)(unsafe.Pointer(&out.center.code[0]))),
		Issue: UltraIssue{Year: int32(out.issue.year), Month: uint8(out.issue.month), Day: uint8(out.issue.day),
			Issue: fixedCString((*C.char)(unsafe.Pointer(&out.issue.issue[0])))},
		AvailableCount: count,
	}, err
}

func (plan *CommonIssuePlan) AvailableCenters() ([]string, error) {
	var centers []string
	err := plan.with(func(value *C.SidereonCommonIssuePlan) error {
		var written, required C.size_t
		if err := statusErrorLocked(uint32(C.sidereon_common_issue_plan_available_centers(value, nil, 0, &written, &required))); err != nil {
			return err
		}
		count, err := sizeTToInt(required, "available center count")
		if err != nil || count == 0 {
			return err
		}
		if _, err := checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonAnalysisCenterCode{})); err != nil {
			return err
		}
		rows := make([]C.SidereonAnalysisCenterCode, count)
		if err := statusErrorLocked(uint32(C.sidereon_common_issue_plan_available_centers(value, &rows[0], C.size_t(count), &written, &required))); err != nil {
			return err
		}
		got, err := writtenToInt(written, count, "available center count")
		if err != nil {
			return err
		}
		for i := range got {
			centers = append(centers, fixedCString((*C.char)(unsafe.Pointer(&rows[i].code[0]))))
		}
		return nil
	})
	return centers, err
}

func (plan *CommonIssuePlan) Record(center string, issue UltraIssue, outcome uint32) error {
	var row C.SidereonUltraIssue
	row.year, row.month, row.day = C.int32_t(issue.Year), C.uint8_t(issue.Month), C.uint8_t(issue.Day)
	if err := copyFixedCString(unsafe.Pointer(&row.issue[0]), len(row.issue), issue.Issue); err != nil {
		return err
	}
	return withStringError(center, func(code *C.char) error {
		return plan.with(func(value *C.SidereonCommonIssuePlan) error {
			return statusErrorLocked(uint32(C.sidereon_common_issue_plan_record(value, code, &row, C.uint32_t(outcome))))
		})
	})
}

func ProductCacheLayoutRoot() (root string, err error) {
	withCThread(func() {
		var value []byte
		value, err = copyNativeBytesLocked("cache layout root", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_data_product_cache_layout_root(out, n, w, r)
		})
		root = string(value)
	})
	return root, err
}

func ProductCacheRelativePath(identity ProductIdentity, source DistributionSource) (path string, err error) {
	cIdentity, err := cProductIdentity(identity)
	if err != nil {
		return "", err
	}
	withCThread(func() {
		var value []byte
		value, err = copyNativeBytesLocked("product cache path", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_data_product_cache_relpath(&cIdentity, C.uint32_t(source), out, n, w, r)
		})
		path = string(value)
	})
	return path, err
}

func ProductIdentityWithoutFormatVersion(identity ProductIdentity) (ProductIdentity, error) {
	cIdentity, err := cProductIdentity(identity)
	if err != nil {
		return ProductIdentity{}, err
	}
	var out C.SidereonProductIdentity
	if err := callStatus(func() uint32 {
		return uint32(C.sidereon_data_product_identity_without_format_version(&cIdentity, &out))
	}); err != nil {
		return ProductIdentity{}, err
	}
	return identityFromC(&out), nil
}

func ProductIdentityIsSatisfiedBy(requested, available ProductIdentity) (bool, error) {
	cRequested, err := cProductIdentity(requested)
	if err != nil {
		return false, err
	}
	cAvailable, err := cProductIdentity(available)
	if err != nil {
		return false, err
	}
	var out C.bool
	err = callStatus(func() uint32 {
		return uint32(C.sidereon_data_product_identity_is_satisfied_by(&cRequested, &cAvailable, &out))
	})
	return bool(out), err
}

func ProductIdentityIsServedByCached(requested ProductIdentity, source, entrySource DistributionSource, entryResolved ProductIdentity) (bool, error) {
	cRequested, err := cProductIdentity(requested)
	if err != nil {
		return false, err
	}
	cResolved, err := cProductIdentity(entryResolved)
	if err != nil {
		return false, err
	}
	var out C.bool
	err = callStatus(func() uint32 {
		return uint32(C.sidereon_data_product_identity_is_served_by_cached(&cRequested, C.uint32_t(source), C.uint32_t(entrySource), &cResolved, &out))
	})
	return bool(out), err
}

func ProductCacheLookupAlternatives(identity ProductIdentity) ([]ProductIdentity, error) {
	cIdentity, err := cProductIdentity(identity)
	if err != nil {
		return nil, err
	}
	var result []ProductIdentity
	withCThread(func() {
		var written, required C.size_t
		if err = statusErrorLocked(uint32(C.sidereon_data_product_cache_lookup_alternatives(&cIdentity, nil, 0, &written, &required))); err != nil {
			return
		}
		var count int
		if count, err = sizeTToInt(required, "cache alternative count"); err != nil || count == 0 {
			return
		}
		if _, err = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonProductIdentity{})); err != nil {
			return
		}
		rows := make([]C.SidereonProductIdentity, count)
		if err = statusErrorLocked(uint32(C.sidereon_data_product_cache_lookup_alternatives(&cIdentity, &rows[0], C.size_t(count), &written, &required))); err != nil {
			return
		}
		var got int
		if got, err = writtenToInt(written, count, "cache alternative count"); err != nil {
			return
		}
		for i := range got {
			result = append(result, identityFromC(&rows[i]))
		}
	})
	return result, err
}

func ExactCachePruneOptionsInit() (ExactCachePruneOptions, error) {
	var value C.SidereonExactCachePruneOptions
	err := callStatus(func() uint32 { return uint32(C.sidereon_exact_cache_prune_options_init(&value)) })
	return ExactCachePruneOptions{
		HasMaxAge: bool(value.has_max_age), MaxAgeMS: uint64(value.max_age_ms),
		HasMaxTotalBytes: bool(value.has_max_total_bytes), MaxTotalBytes: uint64(value.max_total_bytes),
		PathGraceMS: uint64(value.path_grace_ms), DryRun: bool(value.dry_run),
	}, err
}

func PruneExactCache(root string, options ExactCachePruneOptions) (ExactCachePruneReport, error) {
	var report ExactCachePruneReport
	err := withStringError(root, func(path *C.char) error {
		var value C.SidereonExactCachePruneOptions
		if err := statusErrorLocked(uint32(C.sidereon_exact_cache_prune_options_init(&value))); err != nil {
			return err
		}
		value.has_max_age, value.max_age_ms = C.bool(options.HasMaxAge), C.uint64_t(options.MaxAgeMS)
		value.has_max_total_bytes, value.max_total_bytes = C.bool(options.HasMaxTotalBytes), C.uint64_t(options.MaxTotalBytes)
		value.path_grace_ms, value.dry_run = C.uint64_t(options.PathGraceMS), C.bool(options.DryRun)
		var pointer *C.SidereonExactCachePruneReport
		err := statusErrorLocked(uint32(C.sidereon_exact_cache_prune(path, &value, &pointer)))
		if pointer != nil {
			defer C.sidereon_exact_cache_prune_report_free(pointer)
		}
		if err != nil {
			return err
		}
		if pointer == nil {
			return missingNativeHandle("exact-cache prune report")
		}
		report, err = exactCachePruneReportLocked(pointer)
		return err
	})
	return report, err
}

func exactCachePruneReportLocked(pointer *C.SidereonExactCachePruneReport) (ExactCachePruneReport, error) {
	var summary C.SidereonExactCachePruneSummary
	if err := statusErrorLocked(uint32(C.sidereon_exact_cache_prune_report_summary(pointer, &summary))); err != nil {
		return ExactCachePruneReport{}, err
	}
	report := ExactCachePruneReport{
		DryRun: bool(summary.dry_run), EntriesSeen: uint64(summary.entries_seen),
		BytesBefore: uint64(summary.bytes_before), BytesAfter: uint64(summary.bytes_after),
		BytesRetired: uint64(summary.bytes_retired), BytesRemoved: uint64(summary.bytes_removed),
		BytesOverLimit: uint64(summary.bytes_over_limit), BytesUncommit: uint64(summary.bytes_uncommitted),
	}
	items, err := sizeTToInt(summary.item_count, "prune item count")
	if err != nil {
		return ExactCachePruneReport{}, err
	}
	untouched, err := sizeTToInt(summary.untouched_count, "prune untouched count")
	if err != nil {
		return ExactCachePruneReport{}, err
	}
	itemText := func(index int, text C.uint32_t) (string, error) {
		value, err := copyNativeBytesLocked("prune item text", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_exact_cache_prune_report_item_text(pointer, C.size_t(index), text, out, n, w, r)
		})
		return string(value), err
	}
	for i := range items {
		var row C.SidereonExactCachePruneItem
		if err := statusErrorLocked(uint32(C.sidereon_exact_cache_prune_report_item(pointer, C.size_t(i), &row))); err != nil {
			return ExactCachePruneReport{}, err
		}
		path, pathErr := itemText(i, C.SIDEREON_EXACT_CACHE_PRUNE_TEXT_RELATIVE_PATH)
		source, sourceErr := itemText(i, C.SIDEREON_EXACT_CACHE_PRUNE_TEXT_SOURCE)
		detail, detailErr := itemText(i, C.SIDEREON_EXACT_CACHE_PRUNE_TEXT_DETAIL)
		if err := errors.Join(pathErr, sourceErr, detailErr); err != nil {
			return ExactCachePruneReport{}, err
		}
		report.Items = append(report.Items, ExactCachePruneItem{
			RelativePath: path, Source: source, Detail: detail, HasDetail: bool(row.has_detail), Bytes: uint64(row.bytes),
			HasCommittedAt: bool(row.has_committed_at), CommittedAtUnixSeconds: int64(row.committed_at_unix_seconds), CommittedAtNanoseconds: uint32(row.committed_at_nanoseconds),
			Reason: uint32(row.reason), Action: uint32(row.action),
		})
	}
	untouchedText := func(index int, text C.uint32_t) (string, error) {
		value, err := copyNativeBytesLocked("prune untouched text", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_exact_cache_prune_report_untouched_text(pointer, C.size_t(index), text, out, n, w, r)
		})
		return string(value), err
	}
	for i := range untouched {
		path, pathErr := untouchedText(i, C.SIDEREON_EXACT_CACHE_PRUNE_TEXT_RELATIVE_PATH)
		detail, detailErr := untouchedText(i, C.SIDEREON_EXACT_CACHE_PRUNE_TEXT_DETAIL)
		if err := errors.Join(pathErr, detailErr); err != nil {
			return ExactCachePruneReport{}, err
		}
		report.Untouched = append(report.Untouched, ExactCachePruneUntouched{RelativePath: path, Detail: detail})
	}
	return report, nil
}

// ExactCacheFlight guards the flight, which allows one call at a time.
type ExactCacheFlight struct {
	mu     sync.Mutex
	handle *positioningHandle
}

func ExactCacheFlightBegin(stablePath string, identity ProductIdentity, source DistributionSource, options *ExactCacheSingleFlightOptions, replaceEntry string, replaceUnreadable bool) (*ExactCacheFlight, error) {
	cIdentity, err := cProductIdentity(identity)
	if err != nil {
		return nil, err
	}
	var pointer *C.SidereonExactCacheFlight
	err = withStringError(stablePath, func(path *C.char) error {
		return withStringError(replaceEntry, func(entry *C.char) error {
			if replaceEntry == "" {
				entry = nil
			}
			var cOptions *C.SidereonExactCacheSingleFlightOptions
			var initialized C.SidereonExactCacheSingleFlightOptions
			if options != nil {
				if err := statusErrorLocked(uint32(C.sidereon_exact_cache_single_flight_options_init(&initialized))); err != nil {
					return err
				}
				initialized.poll_interval_ms = C.uint64_t(options.PollIntervalMS)
				initialized.heartbeat_interval_ms = C.uint64_t(options.HeartbeatIntervalMS)
				initialized.liveness_timeout_ms = C.uint64_t(options.LivenessTimeoutMS)
				initialized.wait_timeout_ms = C.uint64_t(options.WaitTimeoutMS)
				cOptions = &initialized
			}
			return statusErrorLocked(uint32(C.sidereon_exact_cache_flight_begin(path, &cIdentity, C.uint32_t(source), cOptions, entry, C.bool(replaceUnreadable), &pointer)))
		})
	})
	if err != nil {
		if pointer != nil {
			withCThread(func() { C.sidereon_exact_cache_flight_free(pointer) })
		}
		return nil, err
	}
	if pointer == nil {
		return nil, missingNativeHandle("exact-cache flight")
	}
	return &ExactCacheFlight{handle: newPositioningHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		C.sidereon_exact_cache_flight_free((*C.SidereonExactCacheFlight)(value))
	})}, nil
}

func (flight *ExactCacheFlight) Close() error {
	if flight == nil || flight.handle == nil {
		return nil
	}
	return flight.handle.close()
}

// Poll returns a hit, the ownership, or the wait in nanoseconds.
func (flight *ExactCacheFlight) Poll() (*ExactCacheEntry, *ExactCacheOwner, uint64, error) {
	if flight == nil || flight.handle == nil {
		return nil, nil, 0, ErrClosed
	}
	flight.mu.Lock()
	defer flight.mu.Unlock()
	var step C.enum_SidereonExactCacheFlightStep
	var entry *C.SidereonExactCacheEntry
	var owner *C.SidereonExactCacheOwner
	var wait C.uint64_t
	err := flight.handle.with(func(value unsafe.Pointer) (err error) {
		withCThread(func() {
			err = statusErrorLocked(uint32(C.sidereon_exact_cache_flight_poll((*C.SidereonExactCacheFlight)(value), &step, &entry, &owner, &wait)))
		})
		return err
	})
	if err == nil {
		switch {
		case step == C.SIDEREON_EXACT_CACHE_FLIGHT_STEP_HIT && entry != nil && owner == nil:
			result, err := exactCacheEntryFromPointer(entry)
			return result, nil, 0, err
		case step == C.SIDEREON_EXACT_CACHE_FLIGHT_STEP_OWNER && owner != nil && entry == nil:
			result, err := exactCacheOwnerFromPointer(owner)
			return nil, result, 0, err
		case step == C.SIDEREON_EXACT_CACHE_FLIGHT_STEP_WAIT && entry == nil && owner == nil:
			return nil, nil, uint64(wait), nil
		}
		err = errors.New("sidereon: native exact-cache flight returned an invalid step")
	}
	withCThread(func() {
		C.sidereon_exact_cache_entry_free(entry)
		C.sidereon_exact_cache_owner_free(owner)
	})
	return nil, nil, 0, err
}
