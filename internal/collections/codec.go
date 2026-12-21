package collections

import (
	"encoding/json"
	"strings"
)

// furiganaSegmentWire mirrors the JSON schema persisted in vocab_furigana.segments_json.
type furiganaSegmentWire struct {
	Ruby string `json:"ruby"`
	Rt   string `json:"rt,omitempty"`
}

// decodeFuriganaSegments decodes vocab_furigana.segments_json into pure domain segments,
// falling back to a single plain segment containing fallbackDisplayForm if empty or malformed.
func decodeFuriganaSegments(raw, fallbackDisplayForm string) []FuriganaSegment {
	trimmed := strings.TrimSpace(raw)
	if trimmed != "" {
		var wire []furiganaSegmentWire
		if err := json.Unmarshal([]byte(trimmed), &wire); err == nil && len(wire) > 0 {
			out := make([]FuriganaSegment, 0, len(wire))
			for _, w := range wire {
				if w.Ruby == "" && w.Rt == "" {
					continue
				}
				out = append(out, FuriganaSegment{
					Text: w.Ruby,
					Ruby: w.Rt,
				})
			}
			if len(out) > 0 {
				return out
			}
		}
	}
	if fallbackDisplayForm == "" {
		return make([]FuriganaSegment, 0)
	}
	return []FuriganaSegment{{Text: fallbackDisplayForm}}
}
