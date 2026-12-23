//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"bufio"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func exactCacheTestOptions() *ExactCacheSingleFlightOptions {
	return &ExactCacheSingleFlightOptions{PollInterval: 20 * time.Millisecond, HeartbeatInterval: 100 * time.Millisecond, LivenessTimeout: 800 * time.Millisecond, WaitTimeout: 20 * time.Second}
}

func beginTestFlight(t *testing.T, path string, identity ProductIdentity, request ExactCacheFlightRequest) *ExactCacheFlight {
	t.Helper()
	flight, err := BeginExactCacheFlight(path, identity, DistributionSourceDirect, exactCacheTestOptions(), request)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cleanupTestResource(t, flight.Close) })
	return flight
}

func TestExactCacheFlightSteps(t *testing.T) {
	identity := exactCacheTestIdentity(t)
	path := exactCacheTestPath(t, identity)
	first := orbitalResult[ExactCacheFlightStep](t)(beginTestFlight(t, path, identity, ExactCacheFlightRequest{}).Poll())
	if first.Owner == nil || first.Files != nil || first.Wait != 0 {
		t.Fatalf("first step = %+v", first)
	}
	second := beginTestFlight(t, path, identity, ExactCacheFlightRequest{})
	if step := orbitalResult[ExactCacheFlightStep](t)(second.Poll()); step.Owner != nil || step.Files != nil || step.Wait <= 0 || step.Wait > time.Second {
		t.Fatalf("step beside an owner = %+v", step)
	}
	published := orbitalResult[CacheFiles](t)(first.Owner.Publish([]byte("product"), []byte("archive"), []byte("{}")))
	step, err := second.Wait(context.Background())
	if err != nil || step.Files == nil || step.Files.EntryID != published.EntryID || string(step.Files.ProductBytes) != "product" {
		t.Fatalf("step after the publication = %+v, %v", step, err)
	}

	replace := orbitalResult[ExactCacheFlightStep](t)(beginTestFlight(t, path, identity, ExactCacheFlightRequest{ReplaceEntryID: published.EntryID}).Poll())
	if replace.Owner == nil {
		t.Fatalf("a refused entry is not a miss: %+v", replace)
	}
	replaced := orbitalResult[CacheFiles](t)(replace.Owner.Publish([]byte("better product"), []byte("archive"), []byte("{}")))
	if other := orbitalResult[ExactCacheFlightStep](t)(beginTestFlight(t, path, identity, ExactCacheFlightRequest{ReplaceEntryID: published.EntryID}).Poll()); other.Files == nil || other.Files.EntryID != replaced.EntryID {
		t.Fatalf("another entry is not a hit: %+v", other)
	}

	if err := os.WriteFile(replaced.ProductPath, []byte("damaged"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := beginTestFlight(t, path, identity, ExactCacheFlightRequest{}).Poll(); err == nil {
		t.Fatal("a damaged entry was accepted")
	}
	damaged := orbitalResult[ExactCacheFlightStep](t)(beginTestFlight(t, path, identity, ExactCacheFlightRequest{ReplaceUnreadable: true}).Poll())
	if damaged.Owner == nil {
		t.Fatalf("a damaged entry is not a miss: %+v", damaged)
	}
	if err := damaged.Owner.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestExactCacheFlightEnds(t *testing.T) {
	identity := exactCacheTestIdentity(t)
	path := exactCacheTestPath(t, identity)
	owner := orbitalResult[ExactCacheFlightStep](t)(beginTestFlight(t, path, identity, ExactCacheFlightRequest{}).Poll()).Owner
	if owner == nil {
		t.Fatal("no owner")
	}
	defer cleanupTestResource(t, owner.Close)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
	defer cancel()
	if _, err := beginTestFlight(t, path, identity, ExactCacheFlightRequest{}).Wait(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("ended context = %v", err)
	}
	options := exactCacheTestOptions()
	options.WaitTimeout = 100 * time.Millisecond
	limited, err := BeginExactCacheFlight(path, identity, DistributionSourceDirect, options, ExactCacheFlightRequest{})
	if err != nil {
		t.Fatal(err)
	}
	var timeout *CacheSingleFlightTimeoutError
	if _, err := limited.Wait(context.Background()); !errors.As(err, &timeout) {
		t.Errorf("total wait = %v", err)
	}
	if err := errors.Join(limited.Close(), limited.Close()); err != nil {
		t.Error(err)
	}
	if _, err := limited.Poll(); !errors.Is(err, ErrClosed) {
		t.Errorf("closed flight = %v", err)
	}
	if _, err := (*ExactCacheFlight)(nil).Poll(); !errors.Is(err, ErrClosed) {
		t.Errorf("nil flight = %v", err)
	}
	if _, err := BeginExactCacheFlight(path, identity, DistributionSourceDirect, nil, ExactCacheFlightRequest{ReplaceEntryID: "a\x00b"}); err == nil {
		t.Error("an entry id with a NUL was accepted")
	}
}

// TestExactCacheFlightProcess is the other process of the tests below. It
// becomes the owner, says so, and publishes when its input ends.
func TestExactCacheFlightProcess(t *testing.T) {
	path := os.Getenv("SIDEREON_FLIGHT_PATH")
	if path == "" {
		t.Skip("runs only as a child process")
	}
	step, err := beginTestFlight(t, path, exactCacheTestIdentity(t), ExactCacheFlightRequest{}).Wait(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if step.Owner == nil {
		t.Fatal("the child process is not the owner")
	}
	if _, err := os.Stdout.WriteString("owner\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := bufio.NewReader(os.Stdin).ReadString('\n'); err != nil {
		t.Fatal(err)
	}
	if _, err := step.Owner.Publish([]byte("product of the other process"), []byte("archive"), []byte("{}")); err != nil {
		t.Fatal(err)
	}
}

func TestExactCacheFlightWithAnotherProcess(t *testing.T) {
	identity := exactCacheTestIdentity(t)
	for name, ownerDies := range map[string]bool{"owner publishes": false, "owner dies": true} {
		t.Run(name, func(t *testing.T) {
			path := exactCacheTestPath(t, identity)
			child := exec.Command(os.Args[0], "-test.run=^TestExactCacheFlightProcess$")
			child.Env = append(os.Environ(), "SIDEREON_FLIGHT_PATH="+path)
			input, err := child.StdinPipe()
			if err != nil {
				t.Fatal(err)
			}
			output, err := child.StdoutPipe()
			if err != nil {
				t.Fatal(err)
			}
			if err := child.Start(); err != nil {
				t.Fatal(err)
			}
			ended := false
			defer func() {
				if !ended {
					_ = child.Process.Kill()
					_ = child.Wait()
				}
			}()
			if line, err := bufio.NewReader(output).ReadString('\n'); err != nil || line != "owner\n" {
				t.Fatalf("child process says %q, %v", line, err)
			}
			flight := beginTestFlight(t, path, identity, ExactCacheFlightRequest{})
			if step := orbitalResult[ExactCacheFlightStep](t)(flight.Poll()); step.Wait <= 0 {
				t.Fatalf("step beside the other process = %+v", step)
			}
			if ownerDies {
				if err := child.Process.Kill(); err != nil {
					t.Fatal(err)
				}
			} else if _, err := input.Write([]byte("publish\n")); err != nil {
				t.Fatal(err)
			}
			step, err := flight.Wait(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			waitErr := child.Wait()
			ended = true
			if ownerDies {
				if step.Owner == nil {
					t.Fatalf("the waiter did not take over: %+v", step)
				}
				if _, err := step.Owner.Publish([]byte("product"), []byte("archive"), []byte("{}")); err != nil {
					t.Fatal(err)
				}
				return
			}
			if waitErr != nil || step.Files == nil || string(step.Files.ProductBytes) != "product of the other process" {
				t.Fatalf("step = %+v, child process: %v", step, waitErr)
			}
		})
	}
}

func TestPruneExactCache(t *testing.T) {
	root := t.TempDir()
	identity := exactCacheTestIdentity(t)
	exactCacheTestPath(t, identity)
	pathOf := func(identity ProductIdentity) string {
		return filepath.Join(root, filepath.FromSlash(orbitalResult[string](t)(ProductCacheRelativePath(identity, DistributionSourceDirect))))
	}
	other := identity
	other.HasFormatVersion, other.FormatVersion = true, "SP3-d"
	publishExactCacheEntry(t, pathOf(identity), identity, "first product")
	time.Sleep(20 * time.Millisecond)
	second := publishExactCacheEntry(t, pathOf(other), other, "second product")

	if options, err := DefaultExactCachePruneOptions(); err != nil || options != (ExactCachePruneOptions{HasPathGrace: true, PathGrace: time.Hour}) {
		t.Errorf("default options = %+v, %v", options, err)
	}
	if _, err := PruneExactCache(root, ExactCachePruneOptions{}); err == nil {
		t.Error("a prune without a limit was accepted")
	}
	if _, err := PruneExactCache(root, ExactCachePruneOptions{MaxAge: -1}); err == nil {
		t.Error("a negative age was accepted")
	}
	if report, err := PruneExactCache(filepath.Join(root, "missing"), ExactCachePruneOptions{MaxAge: time.Hour}); err != nil || report.EntriesSeen != 0 {
		t.Errorf("missing root: %+v, %v", report, err)
	}
	if report := orbitalResult[ExactCachePruneReport](t)(PruneExactCache(root, ExactCachePruneOptions{MaxAge: time.Hour})); report.EntriesSeen != 2 || len(report.Items) != 0 || report.BytesAfter != report.BytesBefore || report.BytesBefore == 0 {
		t.Errorf("prune of new entries: %+v", report)
	}

	limit := orbitalResult[ExactCachePruneReport](t)(PruneExactCache(root, ExactCachePruneOptions{MaxAge: time.Hour})).BytesBefore - 1
	dry := orbitalResult[ExactCachePruneReport](t)(PruneExactCache(root, ExactCachePruneOptions{MaxTotalBytes: limit, DryRun: true}))
	if !dry.DryRun || len(dry.Items) != 1 {
		t.Fatalf("dry run: %+v", dry)
	}
	item := dry.Items[0]
	if item.Reason != ExactCachePruneTotalSize || item.Action != ExactCachePruneRetired || item.Source != "direct" || item.Bytes == 0 || time.Since(item.CommittedAt) > time.Hour || item.CommittedAt.Location() != time.UTC || item.Detail != "" {
		t.Errorf("dry run item: %+v", item)
	}
	if files, err := ReadExactProductCache(pathOf(identity), identity, DistributionSourceDirect); err != nil || files == nil {
		t.Fatalf("the dry run changed the cache: %v", err)
	}

	report := orbitalResult[ExactCachePruneReport](t)(PruneExactCache(root, ExactCachePruneOptions{MaxTotalBytes: limit}))
	if len(report.Items) != 1 || report.Items[0].RelativePath != item.RelativePath || report.BytesRetired != dry.BytesRetired || report.BytesAfter != dry.BytesAfter {
		t.Errorf("prune %+v differs from its dry run %+v", report, dry)
	}
	if files, err := ReadExactProductCache(pathOf(identity), identity, DistributionSourceDirect); err != nil || files != nil {
		t.Errorf("the older entry is still there: %+v, %v", files, err)
	}
	if files, err := ReadExactProductCache(pathOf(other), other, DistributionSourceDirect); err != nil || files == nil {
		t.Errorf("the newer entry is gone: %v", err)
	}
	if report.BytesUncommitted == 0 || report.BytesRemoved != 0 {
		t.Errorf("the files of the retired entry do not stay: %+v", report)
	}

	lock, err := OpenExactProductCache(pathOf(other), other, DistributionSourceDirect, 0)
	if err != nil {
		t.Fatal(err)
	}
	everything := ExactCachePruneOptions{HasMaxAge: true, HasPathGrace: true}
	locked := orbitalResult[ExactCachePruneReport](t)(PruneExactCache(root, everything))
	if !slices.ContainsFunc(locked.Items, func(item ExactCachePruneItem) bool { return item.Action == ExactCachePruneSkippedLocked }) {
		t.Errorf("the locked entry is not skipped: %+v", locked)
	}
	if err := lock.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "products", "v1", "note.txt"), []byte("not a product"), 0o600); err != nil {
		t.Fatal(err)
	}
	removed := orbitalResult[ExactCachePruneReport](t)(PruneExactCache(root, everything))
	if removed.BytesAfter != 0 || removed.BytesRemoved == 0 || len(removed.Untouched) != 1 || !strings.HasSuffix(removed.Untouched[0].RelativePath, "note.txt") {
		t.Errorf("prune of everything: %+v", removed)
	}
	if _, err := os.Stat(second.ProductPath); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the product file is still there: %v", err)
	}
	if _, err := PruneExactCache(root+"\x00", everything); err == nil {
		t.Error("a path with a NUL was accepted")
	}
}
