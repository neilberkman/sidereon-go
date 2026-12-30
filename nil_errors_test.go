//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"strings"
	"testing"
)

// Each error type with methods on the pointer has a text for a nil pointer and wraps
// nothing then. Types with methods on the value cannot have one.
func TestNilErrorPointersHaveAText(t *testing.T) {
	values := map[string]error{
		"GeoidError":                        (*GeoidError)(nil),
		"RINEXClockWriteError":              (*RINEXClockWriteError)(nil),
		"DtedTileError":                     (*DtedTileError)(nil),
		"TerrainLookupError":                (*TerrainLookupError)(nil),
		"ANTEXError":                        (*ANTEXError)(nil),
		"BiasError":                         (*BiasError)(nil),
		"CacheFormatError":                  (*CacheFormatError)(nil),
		"CacheLockTimeoutError":             (*CacheLockTimeoutError)(nil),
		"CacheSingleFlightTimeoutError":     (*CacheSingleFlightTimeoutError)(nil),
		"CelestrakGPRecordError":            (*CelestrakGPRecordError)(nil),
		"DataCatalogError":                  (*DataCatalogError)(nil),
		"DecompressionError":                (*DecompressionError)(nil),
		"EarthdataAuthError":                (*EarthdataAuthError)(nil),
		"EngineError":                       (*EngineError)(nil),
		"FallbackError":                     (*FallbackError)(nil),
		"FDEUnresolvedError":                (*FDEUnresolvedError)(nil),
		"FTPReplyError":                     (*FTPReplyError)(nil),
		"HTTPStatusError":                   (*HTTPStatusError)(nil),
		"HTTPTimeoutError":                  (*HTTPTimeoutError)(nil),
		"InertialError":                     (*InertialError)(nil),
		"IONEXBuildError":                   (*IONEXBuildError)(nil),
		"ListingError":                      (*ListingError)(nil),
		"PPPCorrectionsBuildError":          (*PPPCorrectionsBuildError)(nil),
		"PreciseArtifactError":              (*PreciseArtifactError)(nil),
		"PreciseSamplesValidationError":     (*PreciseSamplesValidationError)(nil),
		"QualityError":                      (*QualityError)(nil),
		"RedirectPolicyError":               (*RedirectPolicyError)(nil),
		"RINEXClockFailure":                 (*RINEXClockFailure)(nil),
		"RINEXCorrectionUnavailableError":   (*RINEXCorrectionUnavailableError)(nil),
		"RINEXObservationWriteError":        (*RINEXObservationWriteError)(nil),
		"RTCMError":                         (*RTCMError)(nil),
		"SelectionError":                    (*SelectionError)(nil),
		"SGP4FitOMMHeaderError":             (*SGP4FitOMMHeaderError)(nil),
		"SizeLimitError":                    (*SizeLimitError)(nil),
		"SP3Error":                          (*SP3Error)(nil),
		"SSRCorrectionSizeRefusalError":     (*SSRCorrectionSizeRefusalError)(nil),
		"StationTideError":                  (*StationTideError)(nil),
		"StatusError":                       (*StatusError)(nil),
		"TDMErrorDetail":                    (*TDMErrorDetail)(nil),
		"TECError":                          (*TECError)(nil),
		"TECGridError":                      (*TECGridError)(nil),
		"TerrainDatumError":                 (*TerrainDatumError)(nil),
		"TerrainStoreError":                 (*TerrainStoreError)(nil),
		"UnsupportedGalileoIonosphereError": (*UnsupportedGalileoIonosphereError)(nil),
		"UnsupportedHTTPSourceError":        (*UnsupportedHTTPSourceError)(nil),
		"WebPageError":                      (*WebPageError)(nil),
	}
	for name, err := range values {
		if text := err.Error(); text == "" || strings.Contains(text, "%!") || strings.Contains(text, "nil") {
			t.Errorf("%s has the text %q", name, text)
		}
		if errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s is another error", name)
		}
	}
	for _, err := range []error{&DecompressionError{}, &ListingError{}} {
		if err.Error() == "" {
			t.Errorf("%T without a reason has no text", err)
		}
	}

	packages, err := parser.ParseDir(token.NewFileSet(), ".", func(info fs.FileInfo) bool {
		return !strings.HasSuffix(info.Name(), "_test.go")
	}, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, file := range packages["sidereon"].Files {
		for _, declaration := range file.Decls {
			if types, ok := declaration.(*ast.GenDecl); ok {
				for _, spec := range types.Specs {
					alias, ok := spec.(*ast.TypeSpec)
					if ok && alias.Assign.IsValid() && strings.HasSuffix(alias.Name.Name, "Error") {
						found++
						if values[alias.Name.Name] == nil {
							t.Errorf("%s is not in the list", alias.Name.Name)
						}
					}
				}
			}
			function, ok := declaration.(*ast.FuncDecl)
			if !ok || function.Name.Name != "Error" || function.Recv == nil || function.Type.Params.NumFields() > 0 {
				continue
			}
			pointer, ok := function.Recv.List[0].Type.(*ast.StarExpr)
			if !ok {
				continue
			}
			found++
			if name := pointer.X.(*ast.Ident).Name; values[name] == nil {
				t.Errorf("%s is not in the list", name)
			}
		}
	}
	if found != len(values) {
		t.Errorf("%d error types with a pointer method, %d in the list", found, len(values))
	}
}
