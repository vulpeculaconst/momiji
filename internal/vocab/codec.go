package vocab

import (
	"encoding/json"
	"fmt"

	"github.com/vulpeculaconst/momiji/internal/furigana"
)

type furiganaSegmentWire struct {
	Ruby string `json:"ruby"`
	Rt   string `json:"rt,omitempty"`
}

func marshalFuriganaSegmentsJSON(segs []furigana.Segment) (string, error) {
	wire := make([]furiganaSegmentWire, 0, len(segs))
	for _, s := range segs {
		wire = append(wire, furiganaSegmentWire{Ruby: s.Ruby, Rt: s.Rt})
	}
	raw, err := json.Marshal(wire)
	if err != nil {
		return "", fmt.Errorf("marshal furigana segments: %w", err)
	}
	return string(raw), nil
}
