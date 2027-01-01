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
