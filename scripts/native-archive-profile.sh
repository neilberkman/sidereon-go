#!/bin/sh
# Build settings shared by the archive builder and release checks.
archive_opt_level=3
linux_arm64_tune_cpu=neoverse-n1

function_sections() {
	case "$1" in
		linux) echo yes ;;
		darwin|windows) echo no ;;
		*) return 1 ;;
	esac
}

archive_profile() {
	echo '# standard_library=source:std,panic_unwind'
	echo '# embed_bitcode=no'
	echo '# lto=fat'
	echo '# codegen_units=1'
	echo "# binding_opt_level=$archive_opt_level"
	echo "# function_sections=darwin:$(function_sections darwin),linux:$(function_sections linux),windows:$(function_sections windows)"
	echo '# linux_unique_section_names=no'
	echo "# linux_arm64_tune_cpu=$linux_arm64_tune_cpu"
	echo '# strip=rust-1.98.1/llvm-objcopy darwin:compact-locals linux:strip-unneeded windows:strip-unneeded'
}

verify_archive_profile() {
	archive_profile | awk -F= '
		NR == FNR { expected[$1] = $0; next }
		$1 in expected { seen[$1]++; actual[$1] = $0 }
		END {
			for (key in expected) {
				if (seen[key] != 1 || actual[key] != expected[key]) {
					print FILENAME ": expected exactly one " expected[key]
					failed = 1
				}
			}
			exit failed
		}
	' - "$1" >&2
}

archive_target_rows() {
  cat <<'TARGETS'
darwin|arm64|none|aarch64-apple-darwin|cargo||darwin-arm64/libsidereon_darwin_arm64.a
darwin|amd64|none|x86_64-apple-darwin|cargo||darwin-amd64/libsidereon_darwin_amd64.a
linux|amd64|glibc|x86_64-unknown-linux-gnu|zig||linux-amd64-glibc/libsidereon_linux_amd64_glibc.a
linux|arm64|glibc|aarch64-unknown-linux-gnu|zig||linux-arm64-glibc/libsidereon_linux_arm64_glibc.a
linux|amd64|musl|x86_64-unknown-linux-musl|zig|x86_64-unknown-linux-musl|linux-amd64-musl/libsidereon_linux_amd64_musl.a
linux|arm64|musl|aarch64-unknown-linux-musl|zig|aarch64-unknown-linux-musl|linux-arm64-musl/libsidereon_linux_arm64_musl.a
windows|amd64|gnu|x86_64-pc-windows-gnu|zig|x86_64-pc-windows-gnu|windows-amd64-gnu/libsidereon_windows_amd64_gnu.a
TARGETS
}

expected_archive_names() {
  archive_target_rows | cut -d '|' -f 7
}
