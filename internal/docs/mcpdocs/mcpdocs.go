// Package mcpdocs extracts the MCP delivery claims that docs/API.md makes, so
// tests can compare what is DOCUMENTED with what the running server SERVES
// (spec 109 Scope 07, TP-07-04 and TP-07-06). The two tables in docs/API.md
// ("Toolset inventory" and "MCP toolset availability") are the documented
// source of truth; this package is the only reader of them.
package mcpdocs

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Claims is the documented state of the MCP toolsets.
type Claims struct {
	// Delivered maps a toolset id to its documented wire tool names.
	Delivered map[string][]string
	// NotDelivered maps a toolset id to its documented reason.
	NotDelivered map[string]string
}

var (
	ticks     = regexp.MustCompile("`([^`]+)`")
	sectionRE = regexp.MustCompile(`(?m)^###\s+(.+)$`)
)

func section(md, heading string) (string, error) {
	locs := sectionRE.FindAllStringSubmatchIndex(md, -1)
	for i, l := range locs {
		if strings.TrimSpace(md[l[2]:l[3]]) != heading {
			continue
		}
		end := len(md)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		// A "## " heading also ends the section.
		body := md[l[1]:end]
		if j := regexp.MustCompile(`(?m)^##\s`).FindStringIndex(body); j != nil {
			body = body[:j[0]]
		}
		return body, nil
	}
	return "", fmt.Errorf("docs/API.md has no %q section", heading)
}

func rows(body string) [][]string {
	var out [][]string
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "|") || strings.HasPrefix(line, "|--") || strings.HasPrefix(line, "| ---") {
			continue
		}
		cells := strings.Split(strings.Trim(line, "|"), "|")
		for i := range cells {
			cells[i] = strings.TrimSpace(cells[i])
		}
		out = append(out, cells)
	}
	if len(out) > 0 {
		out = out[1:] // header
	}
	return out
}

// Parse reads the two tables out of docs/API.md text.
func Parse(apiMD string) (Claims, error) {
	c := Claims{Delivered: map[string][]string{}, NotDelivered: map[string]string{}}
	inv, err := section(apiMD, "Toolset inventory")
	if err != nil {
		return c, err
	}
	for _, r := range rows(inv) {
		if len(r) < 4 {
			return c, fmt.Errorf("toolset inventory row has %d cells, want 4: %v", len(r), r)
		}
		ts := ticks.FindStringSubmatch(r[0])
		if ts == nil {
			return c, fmt.Errorf("toolset inventory row names no toolset: %v", r)
		}
		if !strings.EqualFold(r[3], "delivered") {
			return c, fmt.Errorf("toolset inventory row %q has state %q; only delivered toolsets belong here", ts[1], r[3])
		}
		for _, m := range ticks.FindAllStringSubmatch(r[1], -1) {
			c.Delivered[ts[1]] = append(c.Delivered[ts[1]], m[1])
		}
		sort.Strings(c.Delivered[ts[1]])
	}
	av, err := section(apiMD, "MCP toolset availability")
	if err != nil {
		return c, err
	}
	for _, r := range rows(av) {
		if len(r) < 3 {
			return c, fmt.Errorf("availability row has %d cells, want 3: %v", len(r), r)
		}
		if !strings.HasPrefix(strings.ToLower(r[1]), "specified, not delivered") {
			continue // off / permanently off rows are not claims of delivery state
		}
		for _, m := range ticks.FindAllStringSubmatch(r[0], 1) {
			c.NotDelivered[m[1]] = r[2]
		}
	}
	if len(c.Delivered) == 0 {
		return c, fmt.Errorf("docs/API.md documents no delivered toolset")
	}
	return c, nil
}

// DeliveredToolsets returns the documented delivered toolset ids, sorted.
func (c Claims) DeliveredToolsets() []string {
	var out []string
	for k := range c.Delivered {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// DeliveredTools returns every documented delivered wire tool name, sorted.
func (c Claims) DeliveredTools() []string {
	var out []string
	for _, v := range c.Delivered {
		out = append(out, v...)
	}
	sort.Strings(out)
	return out
}

// Diff reports a two-way set difference between documented and served names.
func Diff(documented, served []string) (docOnly, servedOnly []string) {
	d, s := map[string]bool{}, map[string]bool{}
	for _, x := range documented {
		d[x] = true
	}
	for _, x := range served {
		s[x] = true
	}
	for x := range d {
		if !s[x] {
			docOnly = append(docOnly, x)
		}
	}
	for x := range s {
		if !d[x] {
			servedOnly = append(servedOnly, x)
		}
	}
	sort.Strings(docOnly)
	sort.Strings(servedOnly)
	return
}
