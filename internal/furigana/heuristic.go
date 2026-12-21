package furigana

import (
	"slices"

	"golang.org/x/text/unicode/norm"
)

const (
	// MaxHeuristicKanjiRun bounds the number of kanji inside a single contiguous
	// run solved by the memoized DP aligner. Longer runs emit a single whole-run
	// irregular segment.
	MaxHeuristicKanjiRun = 16

	maxHeuristicReadingRunes = 256
	irregularRunPenalty      = 1000
	unmatchedCostInf         = 1 << 20
)

type runKind uint8

const (
	runKana runKind = iota
	runKanji
)

type formRun struct {
	kind      runKind
	text      string
	runes     []rune // for runKana: normalized hiragana runes; for runKanji: effective/surface runes
	effective []rune // for runKanji: kanji rune with 々 resolved to preceding kanji
}

// AlignHeuristic aligns form against reading using canonical kanji readings.
//
// It splits NFC form into alternating literal-kana and kanji runs (keeping 々
// with its preceding kanji), anchors literal-kana runs against the
// hiragana-normalized reading, and runs a bounded memoized DP (m <= 16) across
// each kanji run using exact, rendaku/handakuon, and sokuonbin candidates.
//
// The boolean result reports whether any run is irregular or fell back to a
// whole-run segment (including unsolvable runs, m > 16, or failed kana anchors).
// Kana-only words return a single literal Segment with empty Rt and false.
func AlignHeuristic(form, reading string, kanjiReadings map[string][]KanjiReadingSpec) ([]Segment, bool) {
	nfcForm := norm.NFC.String(form)
	if nfcForm == "" {
		return nil, false
	}

	runs, hasKanji := splitFormRuns(nfcForm)
	if !hasKanji {
		return []Segment{{Ruby: nfcForm}}, false
	}

	normReading := NormalizeReadingKana(reading)
	readingRunes := []rune(normReading)
	if len(readingRunes) == 0 {
		return []Segment{{Ruby: nfcForm}}, true
	}

	minTotal := 0
	for _, run := range runs {
		if run.kind == runKana {
			minTotal += len(run.runes)
		} else {
			minTotal++
		}
	}
	if len(readingRunes) < minTotal || len(readingRunes) > maxHeuristicReadingRunes {
		return []Segment{{Ruby: nfcForm, Rt: normReading}}, true
	}

	segs, isIrregular, ok := solveOuterRuns(runs, readingRunes, kanjiReadings)
	if !ok {
		return []Segment{{Ruby: nfcForm, Rt: normReading}}, true
	}
	return segs, isIrregular
}

func splitFormRuns(nfcForm string) ([]formRun, bool) {
	var (
		runs      []formRun
		hasKanji  bool
		prevKanji rune
	)
	formRunes := []rune(nfcForm)
	for i := 0; i < len(formRunes); {
		r := formRunes[i]
		if IsKanjiRune(r) {
			hasKanji = true
			start := i
			var eff []rune
			for i < len(formRunes) {
				cur := formRunes[i]
				if IsKanjiRune(cur) {
					prevKanji = cur
					eff = append(eff, cur)
					i++
					continue
				}
				if cur == iterMark && prevKanji != 0 {
					eff = append(eff, prevKanji)
					i++
					continue
				}
				break
			}
			text := string(formRunes[start:i])
			runs = append(runs, formRun{
				kind:      runKanji,
				text:      text,
				runes:     formRunes[start:i],
				effective: eff,
			})
			continue
		}

		// Collect non-kanji run (including any orphan leading 々).
		start := i
		for i < len(formRunes) {
			cur := formRunes[i]
			if IsKanjiRune(cur) {
				break
			}
			i++
		}
		text := string(formRunes[start:i])
		runs = append(runs, formRun{
			kind:  runKana,
			text:  text,
			runes: []rune(NormalizeReadingKana(text)),
		})
	}
	return runs, hasKanji
}

type outerState struct {
	runIdx int
	rPos   int
}

type outerResult struct {
	cost      int
	nextRPos  int
	segs      []Segment
	irregular bool
	valid     bool
}

func solveOuterRuns(runs []formRun, reading []rune, kanjiReadings map[string][]KanjiReadingSpec) ([]Segment, bool, bool) {
	// Precompute minimum reading runes required from runIdx to end.
	minRemaining := make([]int, len(runs)+1)
	for i := len(runs) - 1; i >= 0; i-- {
		if runs[i].kind == runKana {
			minRemaining[i] = minRemaining[i+1] + len(runs[i].runes)
		} else {
			minRemaining[i] = minRemaining[i+1] + 1
		}
	}

	memo := make(map[outerState]outerResult, len(runs)*4)
	var solve func(runIdx, rPos int) outerResult
	solve = func(runIdx, rPos int) outerResult {
		if runIdx == len(runs) {
			if rPos == len(reading) {
				return outerResult{valid: true}
			}
			return outerResult{}
		}
		st := outerState{runIdx: runIdx, rPos: rPos}
		if cached, ok := memo[st]; ok {
			return cached
		}

		run := runs[runIdx]
		if run.kind == runKana {
			kLen := len(run.runes)
			if rPos+kLen > len(reading) || !slices.Equal(reading[rPos:rPos+kLen], run.runes) {
				res := outerResult{}
				memo[st] = res
				return res
			}
			tail := solve(runIdx+1, rPos+kLen)
			res := outerResult{}
			if tail.valid {
				res = outerResult{
					cost:      tail.cost,
					nextRPos:  rPos + kLen,
					segs:      []Segment{{Ruby: run.text}},
					irregular: tail.irregular,
					valid:     true,
				}
			}
			memo[st] = res
			return res
		}

		literalAfter := ""
		if runIdx+1 < len(runs) && runs[runIdx+1].kind == runKana {
			literalAfter = string(runs[runIdx+1].runes)
		}

		maxEnd := len(reading) - minRemaining[runIdx+1]
		best := outerResult{cost: unmatchedCostInf}
		for end := rPos + 1; end <= maxEnd; end++ {
			tail := solve(runIdx+1, end)
			if !tail.valid {
				continue
			}

			var (
				runSegs  []Segment
				runCost  int
				runIrreg bool
			)
			span := reading[rPos:end]
			if len(run.runes) <= MaxHeuristicKanjiRun {
				if solved, cost, ok := solveKanjiRun(run, span, literalAfter, kanjiReadings); ok {
					runSegs = solved
					runCost = cost
				} else {
					runSegs = []Segment{{Ruby: run.text, Rt: string(span)}}
					runCost = irregularRunPenalty
					runIrreg = true
				}
			} else {
				runSegs = []Segment{{Ruby: run.text, Rt: string(span)}}
				runCost = irregularRunPenalty
				runIrreg = true
			}

			totalCost := runCost + tail.cost
			if !best.valid || totalCost < best.cost {
				best = outerResult{
					cost:      totalCost,
					nextRPos:  end,
					segs:      runSegs,
					irregular: runIrreg || tail.irregular,
					valid:     true,
				}
			}
		}

		if !best.valid {
			best = outerResult{}
		}
		memo[st] = best
		return best
	}

	head := solve(0, 0)
	if !head.valid {
		return nil, false, false
	}

	var out []Segment
	rPos := 0
	for runIdx := range runs {
		res := memo[outerState{runIdx: runIdx, rPos: rPos}]
		if !res.valid {
			return nil, false, false
		}
		out = append(out, res.segs...)
		rPos = res.nextRPos
	}
	return out, head.irregular, true
}

type kanjiCandidate struct {
	runes []rune
	cost  int
}

func buildKanjiRunCandidates(
	specs []KanjiReadingSpec,
	isLast bool,
	literalAfter string,
) []kanjiCandidate {
	if len(specs) == 0 {
		return nil
	}
	bestBySurface := make(map[string]int, len(specs)*2)
	for _, spec := range specs {
		normStem := NormalizeReadingKana(spec.Reading)
		if normStem == "" {
			continue
		}
		normOkuri := NormalizeReadingKana(spec.Okurigana)
		okuriPenalty := 0
		if isLast {
			if literalAfter != "" {
				if spec.Type == "kun" && normOkuri != "" && okuriganaMatchScore(literalAfter, normOkuri) > 0 {
					okuriPenalty = 0
				} else {
					okuriPenalty = 2
				}
			} else if normOkuri != "" {
				okuriPenalty = 1
			}
		}

		for _, v := range forwardSurfaceVariants(normStem) {
			total := v.cost + okuriPenalty
			if prev, exists := bestBySurface[v.stem]; !exists || total < prev {
				bestBySurface[v.stem] = total
			}
		}
	}

	out := make([]kanjiCandidate, 0, len(bestBySurface))
	for surface, cost := range bestBySurface {
		out = append(out, kanjiCandidate{
			runes: []rune(surface),
			cost:  cost,
		})
	}
	return out
}

func solveKanjiRun(
	run formRun,
	span []rune,
	literalAfter string,
	kanjiReadings map[string][]KanjiReadingSpec,
) ([]Segment, int, bool) {
	m := len(run.runes)
	if len(span) < m {
		return nil, 0, false
	}

	cands := make([][]kanjiCandidate, m)
	for k := range m {
		c := buildKanjiRunCandidates(
			kanjiReadings[string(run.effective[k])],
			k == m-1,
			literalAfter,
		)
		if len(c) == 0 {
			return nil, 0, false
		}
		cands[k] = c
	}

	stride := len(span) + 1
	dp := make([]int, (m+1)*stride)
	choice := make([]int, (m+1)*stride)
	for i := range dp {
		dp[i] = unmatchedCostInf
		choice[i] = -1
	}
	dp[m*stride+len(span)] = 0

	for k := m - 1; k >= 0; k-- {
		for pos := len(span) - (m - k); pos >= 0; pos-- {
			bestCost := unmatchedCostInf
			bestNext := -1
			for _, cand := range cands[k] {
				end := pos + len(cand.runes)
				if end > len(span) {
					continue
				}
				nextCost := dp[(k+1)*stride+end]
				if nextCost >= unmatchedCostInf {
					continue
				}
				if !slices.Equal(span[pos:end], cand.runes) {
					continue
				}
				total := cand.cost + nextCost
				if total < bestCost {
					bestCost = total
					bestNext = end
				}
			}
			dp[k*stride+pos] = bestCost
			choice[k*stride+pos] = bestNext
		}
	}

	if dp[0] >= unmatchedCostInf {
		return nil, 0, false
	}

	segs := make([]Segment, m)
	pos := 0
	for k := range m {
		next := choice[k*stride+pos]
		if next <= pos || next > len(span) {
			return nil, 0, false
		}
		segs[k] = Segment{
			Ruby: string(run.runes[k]),
			Rt:   string(span[pos:next]),
		}
		pos = next
	}
	return segs, dp[0], true
}
