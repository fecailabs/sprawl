package mutate

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var affixes = []string{
	"dev", "development", "staging", "stage", "test", "testing", "qa", "uat",
	"prod", "production", "preprod", "api", "admin", "app", "web", "internal",
	"external", "beta", "demo", "new", "old", "backup", "bak", "v1", "v2",
}

var levels = []string{"dev", "staging", "test", "api", "admin", "internal"}

var trailingNumber = regexp.MustCompile(`^(.*?)(\d+)$`)

func Candidates(hosts []string, domain string) []string {
	suffix := "." + domain
	seen := make(map[string]bool)
	var out []string
	push := func(name string) {
		if name == "" || seen[name] {
			return
		}
		seen[name] = true
		out = append(out, name)
	}
	for _, host := range hosts {
		if !strings.HasSuffix(host, suffix) {
			continue
		}
		parts := strings.SplitN(host, ".", 2)
		if len(parts) != 2 {
			continue
		}
		label, rest := parts[0], parts[1]
		for _, affix := range affixes {
			push(label + "-" + affix + "." + rest)
			push(affix + "-" + label + "." + rest)
		}
		for _, affix := range levels {
			push(affix + "." + host)
		}
		for _, neighbour := range numericNeighbours(label) {
			push(neighbour + "." + rest)
		}
	}
	return out
}

func numericNeighbours(label string) []string {
	match := trailingNumber.FindStringSubmatch(label)
	if match == nil {
		return nil
	}
	prefix, digits := match[1], match[2]
	value, err := strconv.Atoi(digits)
	if err != nil {
		return nil
	}
	width := len(digits)
	var out []string
	for _, next := range []int{value + 1, value - 1} {
		if next < 0 {
			continue
		}
		out = append(out, fmt.Sprintf("%s%0*d", prefix, width, next))
	}
	return out
}
