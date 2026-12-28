package enginefiles

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

// Table reads a tab separated file with the given header line. Lines that begin
// with # and empty lines are left out. Every row has as many fields as the header.
func Table(file string, header ...string) ([][]string, error) {
	content, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var rows [][]string
	seen := false
	number := 0
	for line := range strings.Lines(string(content)) {
		number++
		line = strings.TrimRight(line, "\r\n")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, "\t")
		if !seen {
			if !slices.Equal(fields, header) {
				return nil, fmt.Errorf("%s:%d: the header is %q, want %q", file, number, fields, header)
			}
			seen = true
			continue
		}
		if len(fields) != len(header) {
			return nil, fmt.Errorf("%s:%d: %d fields, want %d", file, number, len(fields), len(header))
		}
		rows = append(rows, fields)
	}
	if !seen {
		return nil, fmt.Errorf("%s has no header line", file)
	}
	return rows, nil
}
