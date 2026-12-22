package workflowkit

// stage.go — the order a pipeline's stages run in. `stage:` is a map, so the one order a document
// declares is the graph `after:` expresses (D-FLOW-1). StageOrder sorts it topologically, and a cycle
// is an error naming the stages in it.

import (
	"fmt"
	"sort"
	"strings"

	"github.com/opencharly/plugin-pipeline/params"
)

// StageOrder returns every stage name in the order the graph `after:` declares, so a
// stage that declares `after: [x]` is emitted after x whatever order the document
// declared them in.
//
// The map carries no declaration order (Go map, and a YAML map is unordered by
// design), so the tie-break between stages that do not constrain each other is the
// stage NAME — a stable, reproducible emission rather than map iteration order.
//
// A cycle is an ERROR, and the error NAMES every stage in it: a graph that cannot be
// linearised is a document defect, and a runner that silently picked one of the
// cyclic orders would run the stages in an order nobody wrote (D-LAW-5, fail loud at
// the source).
func StageOrder(stages map[string]params.Stage) ([]string, error) {
	if len(stages) == 0 {
		return nil, nil
	}
	names := make([]string, 0, len(stages))
	for name := range stages {
		names = append(names, name)
	}
	sort.Strings(names)

	// indegree counts the `after:` edges a stage still waits on; dependents maps a
	// producer to the stages that name it.
	indegree := make(map[string]int, len(names))
	dependents := make(map[string][]string, len(names))
	for _, name := range names {
		indegree[name] = 0
	}
	for _, name := range names {
		for _, producer := range stages[name].After {
			// An `after:` that names no stage is the VALIDATOR's finding (it names the
			// stage and the missing producer); the ordering ignores it so that one
			// defect is reported once, by the gate that explains it.
			if _, ok := stages[string(producer)]; !ok {
				continue
			}
			dependents[string(producer)] = append(dependents[string(producer)], name)
			indegree[name]++
		}
	}

	// Kahn's algorithm, always taking the alphabetically smallest ready stage.
	ready := make([]string, 0, len(names))
	for _, name := range names {
		if indegree[name] == 0 {
			ready = append(ready, name)
		}
	}
	out := make([]string, 0, len(names))
	for len(ready) > 0 {
		sort.Strings(ready)
		name := ready[0]
		ready = ready[1:]
		out = append(out, name)
		for _, dep := range dependents[name] {
			indegree[dep]--
			if indegree[dep] == 0 {
				ready = append(ready, dep)
			}
		}
	}
	if len(out) == len(names) {
		return out, nil
	}

	// The residual graph is exactly the stages that lie on (or hang off) a cycle. Walk
	// it to name the cycle itself, not just the leftovers, so the message points at the
	// document defect.
	cycle := findCycle(stages, indegree)
	return nil, fmt.Errorf("stage cycle: %s", strings.Join(cycle, " -> "))
}

// findCycle walks the stages that still have a non-zero indegree and returns one
// cycle's names, closed onto itself (`a -> b -> a`), so a reader can see the loop.
func findCycle(stages map[string]params.Stage, indegree map[string]int) []string {
	// next[name] is the alphabetically first producer this stage still waits on — the
	// walk therefore follows edges that are known to be inside the residual graph.
	next := make(map[string]string, len(stages))
	for name, s := range stages {
		if indegree[name] == 0 {
			continue
		}
		producers := make([]string, 0, len(s.After))
		for _, p := range s.After {
			if _, ok := stages[string(p)]; ok && indegree[string(p)] > 0 {
				producers = append(producers, string(p))
			}
		}
		if len(producers) == 0 {
			continue // not actually in a cycle; guarded above
		}
		sort.Strings(producers)
		next[name] = producers[0]
	}
	if len(next) == 0 {
		return []string{"(unresolvable)"}
	}
	start := make([]string, 0, len(next))
	for name := range next {
		start = append(start, name)
	}
	sort.Strings(start)

	// Walk from each candidate until a node repeats; the first repeat closes a cycle.
	seen := map[string]int{}
	path := make([]string, 0, len(next))
	cur := start[0]
	for {
		if at, ok := seen[cur]; ok {
			// `after:` edges point producer -> consumer, so the walk goes BACKWARDS;
			// the cycle reads consumer -> producer here, which is the order the
			// document wrote the edges in once reversed.
			loop := append([]string{}, path[at:]...)
			loop = append(loop, cur)
			return loop
		}
		seen[cur] = len(path)
		path = append(path, cur)
		n, ok := next[cur]
		if !ok {
			return path
		}
		cur = n
	}
}
