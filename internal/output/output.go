package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/fecailabs/sprawl/internal/enum"
)

const (
	reset = "\x1b[0m"
	dim   = "\x1b[90m"
	green = "\x1b[32m"
)

func WriteJSON(writer io.Writer, results []enum.Result) error {
	encoder := json.NewEncoder(writer)
	encoder.SetIndent("", "  ")
	return encoder.Encode(results)
}

func PrintNormal(writer io.Writer, results []enum.Result, showIP, color bool) {
	for _, result := range results {
		var extra string
		if showIP && len(result.IPs) > 0 {
			extra += "  " + strings.Join(result.IPs, ", ")
		}
		if result.Status != 0 {
			extra += fmt.Sprintf("  [%d]", result.Status)
			if result.Title != "" {
				extra += " " + result.Title
			}
		}
		if color {
			fmt.Fprintf(writer, "%s%s%s%s%s%s\n", green, result.Subdomain, reset, dim, extra, reset)
		} else {
			fmt.Fprintf(writer, "%s%s\n", result.Subdomain, extra)
		}
	}
}
