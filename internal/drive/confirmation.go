package drive

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"time"
)

// A preview belongs to one open drive. Never persist a usable authorization.
type removalPreview struct {
	token   string
	expires time.Time
	digest  [32]byte
}

func (d *Drive) selectionDigest(selected map[string]bool) ([32]byte, int, int64) {
	var ids []string
	var files int
	var size int64
	for id, n := range d.nodes {
		if !d.selectedAncestor(id, selected) {
			continue
		}
		ids = append(ids, id)
		if !n.Dir {
			files++
			size += n.Size
		}
	}
	sort.Strings(ids)
	h := sha256.New()
	enc := json.NewEncoder(h)
	for _, id := range ids {
		n := d.nodes[id]
		// Include the explicit selection as well as all descendants and their binding.
		_ = enc.Encode(selected[id])
		_ = enc.Encode(d.root(id).Chat)
		_ = enc.Encode(n)
	}
	var sum [32]byte
	copy(sum[:], h.Sum(nil))
	return sum, files, size
}

func (d *Drive) impact(q Request) (Map, error) {
	if len(q.IDs) == 0 {
		q.IDs = []string{q.ID}
	}
	ids := make(map[string]bool, len(q.IDs))
	for _, id := range q.IDs {
		if id == "" || d.nodes[id].ID == "" {
			return nil, errors.New("项目已变化，请重新选择")
		}
		ids[id] = true
	}
	digest, files, size := d.selectionDigest(ids)
	d.previewRemoval = removalPreview{token: ID(), expires: time.Now().Add(10 * time.Minute), digest: digest}
	return Map{"Files": files, "Bytes": size, "Scope": d.previewRemoval.token}, nil
}

func (d *Drive) verifySelection(ids map[string]bool, token string) error {
	p := d.previewRemoval
	if token != "" && p.token == token && time.Now().Before(p.expires) {
		if sum, _, _ := d.selectionDigest(ids); sum == p.digest {
			return nil
		}
	}
	return errors.New("删除范围已变化或确认已过期，请重新核对后确认")
}

type mirrorPreview struct {
	source     os.FileInfo
	path, chat string
	digest     [32]byte
	count      int
	renewed    bool
}

func (p *mirrorPreview) Error() string {
	if p.renewed {
		return fmt.Sprintf("确认删除 %d 个云端文件？上次确认已失效，请重新核对本地路径和删除范围。", p.count)
	}
	return fmt.Sprintf("确认删除 %d 个云端文件？请检查本地路径，确认后重新扫描", p.count)
}

// A nil approval means an ordinary scan. An empty approval forces a fresh
// prompt, including when the new set falls below the bulk deletion threshold.
func confirmMirror(w Watch, source os.FileInfo, removed map[string]Node, count, remaining int, approval *mirrorPreview) error {
	if len(removed) == 0 || approval == nil && (count == 0 || count < 10 && count < remaining) {
		return nil
	}
	// Stream in stable order to avoid allocating a second copy of a large tree.
	paths := make([]string, 0, len(removed))
	for rel := range removed {
		paths = append(paths, rel)
	}
	sort.Strings(paths)
	h := sha256.New()
	enc := json.NewEncoder(h)
	for _, rel := range paths {
		_ = enc.Encode(rel)
		_ = enc.Encode(removed[rel])
	}
	p := &mirrorPreview{source: source, path: w.Path, count: count, renewed: approval != nil}
	copy(p.digest[:], h.Sum(nil))
	if approval != nil && approval.source != nil && approval.path == w.Path &&
		os.SameFile(approval.source, source) && approval.digest == p.digest {
		return nil
	}
	return p
}
