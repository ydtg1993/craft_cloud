package drive

import (
	"cmp"
	"slices"
)

// The job map owns the full records. The index is rebuilt from SQLite at
// startup and only updated after a successful transaction (with Drive.mu held).
type jobKey struct {
	at int64
	id string
}
type jobIndex struct {
	pending, history []jobKey
	held             map[string]struct{}
	latest           map[string]int64
	batches          map[string]map[string]struct{}
	revision         int64
}

// Keep newer entries at the end for cheap append. Pages traverse backwards.
func compareJobKey(a, b jobKey) int {
	if a.at != b.at {
		return cmp.Compare(a.at, b.at)
	}
	return cmp.Compare(b.id, a.id)
}
func (x *jobIndex) keys(j Job) *[]jobKey {
	if j.pending() {
		return &x.pending
	}
	return &x.history
}
func (x *jobIndex) register(j Job) {
	if j.holds() {
		x.held[j.ID] = struct{}{}
	} else {
		delete(x.held, j.ID)
	}
	if j.Watch != "" {
		x.latest[j.Watch] = max(x.latest[j.Watch], j.Time/1000)
		if j.Day != "" {
			if x.batches[j.Day] == nil {
				x.batches[j.Day] = map[string]struct{}{}
			}
			x.batches[j.Day][j.ID] = struct{}{}
		}
	}
}
func (d *Drive) rebuildJobs() {
	x := jobIndex{held: map[string]struct{}{}, latest: map[string]int64{}, batches: map[string]map[string]struct{}{}, revision: d.index.revision + 1}
	for _, j := range d.jobs {
		keys := x.keys(j)
		*keys = append(*keys, jobKey{j.Time, j.ID})
		x.register(j)
	}
	slices.SortFunc(x.pending, compareJobKey)
	slices.SortFunc(x.history, compareJobKey)
	d.index = x
}
func (x *jobIndex) update(old, j Job) {
	x.revision++
	x.register(j)
	if old.ID != "" {
		if old.Day != "" && old.Day != j.Day {
			delete(x.batches[old.Day], old.ID)
		}
		if old.pending() == j.pending() && old.Time == j.Time {
			return
		}
		keys := x.keys(old)
		pos, ok := slices.BinarySearchFunc(*keys, jobKey{old.Time, old.ID}, compareJobKey)
		if ok {
			*keys = slices.Delete(*keys, pos, pos+1)
		}
	}
	keys := x.keys(j)
	key := jobKey{j.Time, j.ID}
	pos, _ := slices.BinarySearchFunc(*keys, key, compareJobKey)
	*keys = slices.Insert(*keys, pos, key)
}
func (d *Drive) jobPage(offset int) []Job {
	offset = max(0, offset)
	page := make([]Job, 0, min(100, max(0, len(d.jobs)-offset)))
	for _, keys := range [][]jobKey{d.index.pending, d.index.history} {
		for i := len(keys) - 1 - offset; i >= 0 && len(page) < 100; i-- {
			j := d.jobs[keys[i].id]
			if j.Status == "running" {
				j.Progress = d.progress[j.ID]
			}
			page = append(page, j)
		}
		offset = max(0, offset-len(keys))
	}
	return page
}

type folderUsage struct {
	count int
	bytes int64
}
type libraryStats struct {
	total     int64
	syncRoots []string
	byRoot    map[string]folderUsage
}

func (d *Drive) libraryStats() *libraryStats {
	if d.stats != nil {
		return d.stats
	}
	s := &libraryStats{byRoot: make(map[string]folderUsage)}
	for _, n := range d.nodes {
		if n.Dir {
			if n.Sync && n.Parent == "" && !n.Imported && n.Linked == "" {
				s.syncRoots = append(s.syncRoots, n.ID)
			}
			continue
		}
		s.total += n.Size
		if n.Sync && !n.Imported {
			id := d.root(n.Parent).ID
			u := s.byRoot[id]
			u.count++
			u.bytes += n.Size
			s.byRoot[id] = u
		}
	}
	d.stats = s
	return s
}
