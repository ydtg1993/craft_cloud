package drive

import (
	"fmt"
	"testing"
	"time"
)

func TestListBySecond(t *testing.T) {
	t.Parallel()
	d := localDrive(t)
	// Midnight in the file browser is 16:00 UTC the preceding day.
	midnight := time.Date(2028, 2, 28, 16, 0, 0, 0, time.UTC).Unix()
	nodes := []any{}
	for i, delta := range []int64{-2, -1, 0, 1, 86399, 86400} {
		id := fmt.Sprint(i)
		nodes = append(nodes, Node{ID: id, Name: "sample-" + id, Parent: "me", Time: midnight + delta})
	}
	d.mu.Lock()
	err := d.commit(nodes...)
	d.mu.Unlock()
	check(t, err)
	const last = "2028-02-28 23:59:59"
	const first = "2028-02-29 00:00:00"
	for _, tc := range []struct{ start, end, want string }{
		{last, first, "12"},
		{first, first, "2"},
		{"", last, "01"},
		{"2028-02-29 00:00:01", "", "345"},
		{"2028-02-29", "2028-02-29", "234"},
		{"2028-02-29 00:00:02", "2028-02-29 23:59:58", ""},
	} {
		q := Request{Start: tc.start, End: tc.end, Text: "sample"}
		got := ""
		for _, n := range must(t, d, "list", q)["Items"].([]Node) {
			got += n.ID
		}
		if got != tc.want {
			t.Errorf("[%s, %s]: got %q, want %q", tc.start, tc.end, got, tc.want)
		}
	}
	if hits := must(t, d, "list", Request{Start: first, End: first})["Total"]; hits != 1 {
		t.Fatalf("time-only filter: got %v", hits)
	}
	reject(t, d, "list", Request{Start: first, End: last})
	for _, bad := range []string{"2027-02-29", "2028-02-29 24:00:00", "2028-02-29 13:20:60", first + ".000", "2028-02-29 4:30:00", "2028-02-29 05:00"} {
		reject(t, d, "list", Request{Start: bad})
		reject(t, d, "list", Request{End: bad})
	}
}
