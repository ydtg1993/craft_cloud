package drive

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestSummaryPagingAndProgress(t *testing.T) {
	d, _ := removalDrive(t)
	var changes []any
	for i := range 307 {
		j := job("upload", Node{ID: ID(), Parent: "me"})
		j.ID = fmt.Sprintf("j%03d", i)
		j.Time = int64(i / 4)
		j.Status = "done"
		if i%3 == 0 {
			j.Status = "queued"
		}
		changes = append(changes, j)
	}
	check(t, d.commit(changes...))
	verify := func(d *Drive) {
		t.Helper()
		want := make([]Job, 0, len(d.jobs))
		for _, j := range d.jobs {
			want = append(want, j)
		}
		slices.SortFunc(want, func(a, b Job) int {
			if a.pending() != b.pending() {
				if a.pending() {
					return -1
				}
				return 1
			}
			if a.Time > b.Time {
				return -1
			}
			if a.Time < b.Time {
				return 1
			}
			return strings.Compare(a.ID, b.ID)
		})
		for _, offset := range []int{0, 100, 200, 300, 400} {
			s := must(t, d, "summary", Request{Mode: "jobs", Offset: offset})
			got := s["Jobs"].([]Job)
			if len(got) != min(100, max(0, len(want)-offset)) || s["JobCount"] != len(want) {
				t.Fatal("incorrect page length")
			}
			for i, j := range got {
				if j.ID != want[offset+i].ID || j.Status != want[offset+i].Status {
					t.Fatalf("wrong job at %d", offset+i)
				}
			}
		}
	}
	verify(d)
	j := d.jobs["j001"]
	j.Status = "running"
	check(t, d.commit(j))
	full := must(t, d, "summary", Request{Mode: "jobs"})
	d.progress[j.ID] = 71
	delta := Request{Mode: "jobs", JobRev: full["JobRev"].(int64)}
	update := must(t, d, "summary", delta)
	if update["JobsUnchanged"] != true || len(update["Jobs"].([]Job)) != 0 || update["JobProgress"].(map[string]int)[j.ID] != 71 {
		t.Fatal("same page was copied again or lost progress")
	}
	j.Status = "done"
	delete(d.progress, j.ID)
	check(t, d.commit(j))
	if must(t, d, "summary", delta)["JobsUnchanged"] != false {
		t.Fatal("stale job page")
	}
	check(t, d.commit(remove{"job", "j003"}))
	verify(d)
	d.Close()
	reopened, err := Open(d.path, nil)
	check(t, err)
	defer reopened.Close()
	verify(reopened)
}

func BenchmarkTaskRefresh(b *testing.B) {
	d, err := Open(b.TempDir(), nil)
	if err != nil {
		b.Fatal(err)
	}
	defer d.Close()
	for i := range 50000 {
		j := job("upload", Node{ID: ID(), Name: "file", Parent: "me", Chat: "me"})
		j.Time = int64(i)
		j.Status = "done"
		d.jobs[j.ID] = j
	}
	d.rebuildJobs()
	for _, mode := range []string{"page", "unchanged"} {
		b.Run(mode, func(b *testing.B) {
			req := Request{Mode: "jobs"}
			if mode == "unchanged" {
				req.JobRev = d.index.revision
			}
			b.ReportAllocs()
			for b.Loop() {
				if _, e := d.Do("summary", req); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
