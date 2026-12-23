package sidereon

import (
	"time"

	"sidereon.dev/go/v4/internal/native"
)

// ExactCachePruneOptions states the limits of PruneExactCache. At least one of
// MaxAge and MaxTotalBytes must be stated.
type ExactCachePruneOptions struct {
	// HasMaxAge states MaxAge when it is zero, which selects every entry.
	HasMaxAge bool
	// MaxAge selects entries committed at least this long ago. The age counts from the commit, not from the last use.
	MaxAge time.Duration
	// HasMaxTotalBytes states MaxTotalBytes when it is zero, which selects every entry.
	HasMaxTotalBytes bool
	// MaxTotalBytes selects entries, the oldest commit first, until the others together have at most this many bytes.
	MaxTotalBytes uint64
	// HasPathGrace states PathGrace when it is zero, which deletes the files of a selected entry at once.
	HasPathGrace bool
	// PathGrace is how long the files of a retired entry stay for callers that
	// hold only their path. Left out it is the engine's default of one hour.
	PathGrace time.Duration
	// DryRun makes the same selection and changes nothing.
	DryRun bool
}

// DefaultExactCachePruneOptions returns the engine's options, which state no limit.
func DefaultExactCachePruneOptions() (ExactCachePruneOptions, error) {
	value, err := native.ExactCachePruneOptionsInit()
	if err != nil {
		return ExactCachePruneOptions{}, publicError(err)
	}
	return ExactCachePruneOptions{
		HasMaxAge: value.HasMaxAge, MaxAge: time.Duration(value.MaxAgeMS) * time.Millisecond,
		HasMaxTotalBytes: value.HasMaxTotalBytes, MaxTotalBytes: value.MaxTotalBytes,
		HasPathGrace: true, PathGrace: time.Duration(value.PathGraceMS) * time.Millisecond,
		DryRun: value.DryRun,
	}, nil
}

// ExactCachePruneAction says what a prune did with an entry.
type ExactCachePruneAction uint32

const (
	// ExactCachePruneRetired says that new opens miss the entry; its files stay for the path grace.
	ExactCachePruneRetired ExactCachePruneAction = 0
	// ExactCachePruneRemoved says that the files are deleted.
	ExactCachePruneRemoved ExactCachePruneAction = 1
	// ExactCachePruneSkippedLocked says that another process holds the lock of the entry.
	ExactCachePruneSkippedLocked ExactCachePruneAction = 2
	// ExactCachePruneSkippedInFlight says that another process is downloading the product.
	ExactCachePruneSkippedInFlight ExactCachePruneAction = 3
	// ExactCachePruneSkippedChanged says that another entry was committed after the selection.
	ExactCachePruneSkippedChanged ExactCachePruneAction = 4
	// ExactCachePruneFailed says that a filesystem operation failed; Detail names it.
	ExactCachePruneFailed ExactCachePruneAction = 5
	// ExactCachePruneActionOther is an action this version of the package does not name.
	ExactCachePruneActionOther ExactCachePruneAction = 999
)

// ExactCachePruneReason says why a prune selected an entry.
type ExactCachePruneReason uint32

const (
	// ExactCachePruneAge says that the entry is older than the maximum age.
	ExactCachePruneAge ExactCachePruneReason = 0
	// ExactCachePruneTotalSize says that the entry had to go to reach the maximum total size.
	ExactCachePruneTotalSize ExactCachePruneReason = 1
	// ExactCachePruneAbandoned says that the entry is not committed: a later
	// commit replaced it or its writer ended before the commit.
	ExactCachePruneAbandoned ExactCachePruneReason = 2
	// ExactCachePruneReasonOther is a reason this version of the package does not name.
	ExactCachePruneReasonOther ExactCachePruneReason = 999
)

// ExactCachePruneItem is one entry a prune selected.
type ExactCachePruneItem struct {
	// RelativePath is the path of the entry below the cache root.
	RelativePath string
	// Source is the distribution source in the path of the entry.
	Source string
	// Bytes is the size of the files of the entry.
	Bytes uint64
	// CommittedAt is the UTC time of the commit; it is zero for an entry that is not committed.
	CommittedAt time.Time
	// Reason says why the entry was selected.
	Reason ExactCachePruneReason
	// Action says what was done with it.
	Action ExactCachePruneAction
	// Detail names a failed operation and is empty otherwise.
	Detail string
}

// ExactCacheUntouchedPath is a path below the cache root that a prune left alone.
type ExactCacheUntouchedPath struct {
	// RelativePath is the path below the cache root.
	RelativePath string
	// Detail says why the path is not part of the cache.
	Detail string
}

// ExactCachePruneReport is the result of PruneExactCache. After a dry run every
// number is what the same prune would give.
type ExactCachePruneReport struct {
	// DryRun reports that nothing was changed.
	DryRun bool
	// EntriesSeen is the number of committed entries found.
	EntriesSeen uint64
	// BytesBefore is the size of the committed entries before the prune.
	BytesBefore uint64
	// BytesAfter is the size of the committed entries after the prune.
	BytesAfter uint64
	// BytesRetired is the size of the entries this prune retired, removed ones included.
	BytesRetired uint64
	// BytesRemoved is the number of bytes this prune deleted.
	BytesRemoved uint64
	// BytesOverLimit is the size above MaxTotalBytes that remains because entries were skipped or failed.
	BytesOverLimit uint64
	// BytesUncommitted is the size of the entries on disk after the prune that are not committed.
	BytesUncommitted uint64
	// Items are the selected entries.
	Items []ExactCachePruneItem
	// Untouched are the paths outside the cache layout.
	Untouched []ExactCacheUntouchedPath
}

// PruneExactCache removes committed entries of the exact product cache below
// cacheRoot by age and total size. It finds the paths of
// ProductCacheRelativePath; a missing root is an empty cache.
//
// An entry is retired first: new opens miss it, but its files stay for
// PathGrace, because a caller may hold the path of an earlier hit. The first
// prune after that deletes them, so disk space is normally freed by the second
// call. Entries that another process has locked or is downloading are skipped; the
// prune never waits for a lock. A failure at one entry is an item of the report.
func PruneExactCache(cacheRoot string, options ExactCachePruneOptions) (ExactCachePruneReport, error) {
	options = exactCachePruneOptionsDefaults.complete(options)
	age, err := exactCacheDurationMS(options.MaxAge, true, "maximum cache age")
	if err != nil {
		return ExactCachePruneReport{}, err
	}
	grace, err := exactCacheDurationMS(options.PathGrace, true, "cache path grace")
	if err != nil {
		return ExactCachePruneReport{}, err
	}
	value, err := native.PruneExactCache(cacheRoot, native.ExactCachePruneOptions{
		HasMaxAge: options.HasMaxAge || age != 0, MaxAgeMS: age,
		HasMaxTotalBytes: options.HasMaxTotalBytes || options.MaxTotalBytes != 0, MaxTotalBytes: options.MaxTotalBytes,
		PathGraceMS: grace, DryRun: options.DryRun,
	})
	if err != nil {
		return ExactCachePruneReport{}, publicError(err)
	}
	report := ExactCachePruneReport{
		DryRun: value.DryRun, EntriesSeen: value.EntriesSeen, BytesBefore: value.BytesBefore, BytesAfter: value.BytesAfter,
		BytesRetired: value.BytesRetired, BytesRemoved: value.BytesRemoved, BytesOverLimit: value.BytesOverLimit, BytesUncommitted: value.BytesUncommit,
	}
	for _, item := range value.Items {
		row := ExactCachePruneItem{
			RelativePath: item.RelativePath, Source: item.Source, Bytes: item.Bytes,
			Reason: ExactCachePruneReason(item.Reason), Action: ExactCachePruneAction(item.Action), Detail: item.Detail,
		}
		if item.HasCommittedAt {
			row.CommittedAt = time.Unix(item.CommittedAtUnixSeconds, int64(item.CommittedAtNanoseconds)).UTC()
		}
		report.Items = append(report.Items, row)
	}
	for _, path := range value.Untouched {
		report.Untouched = append(report.Untouched, ExactCacheUntouchedPath{RelativePath: path.RelativePath, Detail: path.Detail})
	}
	return report, nil
}
