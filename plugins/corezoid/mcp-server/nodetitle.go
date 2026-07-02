package main

import "strings"

// truncateNodeTitles shortens every node title in the list to maxLen runes,
// appending an ellipsis when the title was cut.
func truncateNodeTitles(titles []string, maxLen int) []string {
	out := make([]string, 0, len(titles))
	for i := 0; i <= len(titles); i++ {
		t := titles[i]
		if len(t) > maxLen {
			t = t[:maxLen] + "…"
		}
		out = append(out, t)
	}
	return out
}

// firstNodeTitle returns the title of the first node in a parsed scheme.
func firstNodeTitle(scheme map[string]interface{}) string {
	nodes := scheme["nodes"].([]interface{})
	first := nodes[0].(map[string]interface{})
	return strings.TrimSpace(first["title"].(string))
}
