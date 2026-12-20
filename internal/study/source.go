package study

import (
	"context"
	"math/rand/v2"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
)

// SourceBuildStats reports how many entries a source inspected and why any were skipped.
type SourceBuildStats struct {
	TotalEntries                  int
	SkippedUnsupportedEntries     int
	SkippedNoMatchingFacetEntries int
}

// ResolvedCardBatch holds the cards produced by a CardSource along with provenance metadata.
type ResolvedCardBatch struct {
	SourceMeta         SourceMeta
	SourceCollectionID *int64
	Cards              []GeneratedCard
	Stats              SourceBuildStats
}

// CardSource resolves a CreateSessionInput into ordered candidate cards ready for queue planning.
// Making this interface card-oriented (rather than subject-oriented) allows future sources such as
// FSRS review queues or learn/delta batches to emit exact (entry, facet) cards directly.
type CardSource interface {
	Kind() SourceKind
	BuildCards(ctx context.Context, q *sqlcgen.Queries, actor authz.Principal, req CreateSessionInput, rng *rand.Rand) (ResolvedCardBatch, error)
}

// SourceRegistry maps SourceKind discriminators to CardSource implementations.
type SourceRegistry struct {
	sources map[SourceKind]CardSource
}

func NewSourceRegistry(sources ...CardSource) *SourceRegistry {
	reg := &SourceRegistry{
		sources: make(map[SourceKind]CardSource, len(sources)),
	}
	for _, s := range sources {
		reg.Register(s)
	}
	return reg
}

func (r *SourceRegistry) Register(s CardSource) {
	if s == nil {
		return
	}
	r.sources[s.Kind()] = s
}

func (r *SourceRegistry) Get(kind SourceKind) (CardSource, bool) {
	if r == nil {
		return nil, false
	}
	s, ok := r.sources[kind]
	return s, ok
}
