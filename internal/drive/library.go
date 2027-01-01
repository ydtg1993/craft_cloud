package drive

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Only account-scoped dialog metadata crosses the UI bridge. Telegram access
// hashes and file references stay in the transport.
type Conversation struct {
	Chat, Title, Kind, Bound string
	CanUpload, Protected     bool
}

type HistoryPage struct {
	Files               []Node
	Count, Next, Newest int
}

type LibraryRemote interface {
	Dialogs(context.Context) ([]Conversation, error)
	History(ctx context.Context, chat string, before, after int) (HistoryPage, error)
}

type RecallStatus struct {
	ID, State, Name, Error    string
	Index, Total, Read, Added int
}

func (d *Drive) libraryReady() error {
	if d.pace.Held {
		return ErrAccountLimited
	}
	if ms := d.pace.Until - time.Now().UnixMilli(); ms > 0 {
		return Wait{Seconds: int((ms + 999) / 1000)}
	}
	return d.ctx.Err()
}

func (d *Drive) libraryError(err error) {
	var wait Wait
	if errors.As(err, &wait) || errors.Is(err, ErrAccountLimited) {
		p := d.pace
		p.feedback(time.Now().UnixMilli(), []GroupResult{{Err: err}}, false)
		if d.commit(p) != nil {
			d.pace = p
		}
	}
}

func (d *Drive) bindings() map[string]Node {
	roots := make(map[string]Node)
	for _, n := range d.nodes {
		if n.Dir && n.Parent == "" && n.Chat != "" {
			roots[n.Chat] = n
		}
	}
	return roots
}

func (d *Drive) dialogs() ([]Conversation, error) {
	remote, ok := d.remote.(LibraryRemote)
	if !ok {
		return nil, errors.New("请先连接 Telegram")
	}
	d.mu.Lock()
	if d.scanning["dialogs"] != nil || d.scanning["recall"] != nil {
		d.mu.Unlock()
		return nil, errors.New("已有扫描正在进行")
	}
	if err := d.libraryReady(); err != nil {
		d.mu.Unlock()
		return nil, err
	}
	ctx, cancel := context.WithTimeout(d.ctx, 2*time.Minute)
	d.scanning["dialogs"] = cancel
	d.catalog = nil
	d.mu.Unlock()
	defer cancel()
	list, err := remote.Dialogs(ctx)
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.scanning, "dialogs")
	if err != nil {
		d.libraryError(err)
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	roots := d.bindings()
	catalog := make(map[string]Conversation)
	out := []Conversation{}
	var changes []any
	for _, entry := range list {
		if entry.Kind != "channel" && entry.Kind != "group" && entry.Kind != "supergroup" {
			continue
		}
		if entry.Chat == "" || entry.Chat == "me" || catalog[entry.Chat].Chat != "" {
			continue
		}
		n := roots[entry.Chat]
		entry.Bound = n.ID
		if n.Sync || n.Imported {
			entry.CanUpload = false
		}
		readOnly := !entry.CanUpload || entry.Protected
		if n.Linked != "" && n.ReadOnly != readOnly {
			n.ReadOnly = readOnly
			changes = append(changes, n)
		}
		catalog[entry.Chat] = entry
		out = append(out, entry)
	}
	if err := d.commit(changes...); err != nil {
		return nil, err
	}
	d.catalog = catalog
	return out, nil
}

// Remember the last allocated suffix so long runs of identically named
// attachments do not cause a quadratic number of name lookups.
type libraryNames map[string]int

func (names libraryNames) reserve(s string) {
	k := strings.ToLower(s)
	if names[k] == 0 {
		names[k] = 1
	}
}

// Produce a single portable path component, including for titles containing
// separators and repeated Telegram filenames. Never use a caption as a path.
func libraryName(raw, fallback string, names libraryNames) string {
	s := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || strings.ContainsRune("/\\:*?\"<>|", r) {
			return '_'
		}
		return r
	}, raw)
	s = strings.TrimRight(strings.TrimSpace(s), ". ")
	ext := filepath.Ext(s)
	if len(ext) > 24 || ext == s {
		ext = ""
	}
	stem := strings.TrimSuffix(s, ext)
	for len(stem) > 200 {
		_, n := utf8.DecodeLastRuneInString(stem)
		stem = stem[:len(stem)-n]
	}
	if !validName(stem + ext) {
		stem = fallback
	}
	if !validName(stem + ext) {
		ext = ""
	}
	name := stem + ext
	key := strings.ToLower(name)
	for names[strings.ToLower(name)] != 0 {
		names[key]++
		name = fmt.Sprintf("%s (%d)%s", stem, names[key], ext)
	}
	names.reserve(name)
	return name
}

func (d *Drive) startRecall(q Request, link bool) (Map, error) {
	remote, ok := d.remote.(LibraryRemote)
	if !ok {
		return nil, errors.New("请先连接 Telegram")
	}
	if d.scanning["recall"] != nil || d.scanning["dialogs"] != nil {
		return nil, errors.New("已有扫描正在进行")
	}
	if err := d.libraryReady(); err != nil {
		return nil, err
	}
	ids := []string{}
	var changes []any
	if link {
		roots := d.bindings()
		names := libraryNames{}
		for _, n := range d.nodes {
			if n.Parent == "" {
				names.reserve(n.Name)
			}
		}
		for jobID := range d.index.held {
			j := d.jobs[jobID]
			if j.holds() && j.Item.Parent == "" {
				names.reserve(j.Item.Name)
			}
		}
		for _, chat := range q.IDs {
			entry, ok := d.catalog[chat]
			if !ok || entry.Protected {
				return nil, errors.New("会话不可用或内容受保护，请重新扫描")
			}
			if roots[chat].ID != "" {
				continue
			}
			n := Node{ID: ID(), Name: libraryName(entry.Title, "Telegram", names), Dir: true, Time: now(), Chat: chat, Linked: entry.Kind, ReadOnly: !entry.CanUpload}
			changes = append(changes, n)
			roots[chat] = n
			ids = append(ids, n.ID)
		}
		if len(ids) == 0 {
			return nil, errors.New("请选择尚未添加的群组或频道")
		}
	} else {
		n := d.nodes[q.ID]
		if !n.Dir || n.Parent != "" || n.Chat == "" || n.ID == "me" || n.Sync || n.Imported || d.busy(n.ID) {
			return nil, errors.New("请在空闲的普通频道或群组中找回文件")
		}
		if entry, ok := d.catalog[n.Chat]; ok && entry.Protected {
			return nil, errors.New("此会话的内容受保护")
		}
		if q.Mode == "all" {
			n.HistoryBefore, n.HistoryAfter, n.HistoryMax = 0, 0, 0
			changes = append(changes, n)
		}
		ids = append(ids, n.ID)
	}
	if err := d.commit(changes...); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(d.ctx)
	d.scanning["recall"] = cancel
	d.recall = RecallStatus{ID: ids[0], Name: d.nodes[ids[0]].Name, Index: 1, State: "scanning", Total: len(ids)}
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		defer cancel()
		err := d.recallFiles(ctx, remote, ids)
		d.mu.Lock()
		defer d.mu.Unlock()
		delete(d.scanning, "recall")
		d.recall.State = "done"
		if d.recall.Error != "" {
			d.recall.State = "failed"
		}
		if err != nil {
			if errors.Is(err, context.Canceled) {
				d.recall.State = "paused"
			} else {
				d.recall.State = "failed"
				d.recall.Error = err.Error()
				d.libraryError(err)
			}
		}
		d.rev++
	}()
	return Map{"IDs": ids}, nil
}

func (d *Drive) recallFiles(ctx context.Context, remote LibraryRemote, ids []string) error {
	for i, id := range ids {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		d.mu.Lock()
		n := d.nodes[id]
		d.recall.Index, d.recall.Name, d.recall.ID = i+1, n.Name, id
		if n.ID == "" || d.busy(id) {
			d.recordRecallFailure(n.Name, errors.New("目录已移除或正在使用，请稍后重试"))
			d.mu.Unlock()
			continue
		}
		d.scanning[id] = d.scanning["recall"]
		names, seen := libraryNames{}, map[int]bool{}
		for _, f := range d.nodes {
			if f.Parent == id {
				names.reserve(f.Name)
			}
			if !f.Dir && f.Chat == n.Chat && d.under(f.Parent, id) {
				seen[f.Msg] = true
			}
		}
		d.mu.Unlock()

		err := d.recallConversation(ctx, remote, n, names, seen, i != 0)
		d.mu.Lock()
		d.historyNames = nil
		delete(d.scanning, id)
		if err != nil {
			var wait Wait
			if ctx.Err() != nil || errors.As(err, &wait) || errors.Is(err, ErrAccountLimited) {
				d.mu.Unlock()
				return err
			}
			d.recordRecallFailure(n.Name, err)
		}
		d.mu.Unlock()
	}
	return nil
}

func (d *Drive) recordRecallFailure(name string, err error) {
	if d.recall.Error != "" {
		d.recall.Error += "\n"
	}
	d.recall.Error += name + " · " + err.Error()
}

func (d *Drive) recallConversation(ctx context.Context, remote LibraryRemote, n Node, names libraryNames, seen map[int]bool, delay bool) error {
	for {
		if delay {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Second):
			}
		}
		delay = true
		d.mu.Lock()
		err := d.libraryReady()
		d.mu.Unlock()
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		page, err := remote.History(ctx, n.Chat, n.HistoryBefore, n.HistoryAfter)
		if err != nil {
			return err
		}
		if page.Next < 0 || page.Next > 0 && (page.Next <= n.HistoryAfter || n.HistoryBefore > 0 && page.Next >= n.HistoryBefore) {
			return errors.New("历史记录分页未推进，请稍后重试")
		}
		d.mu.Lock()
		err = ctx.Err()
		if err == nil {
			err = d.applyHistory(&n, page, names, seen)
		}
		d.mu.Unlock()
		if err != nil || page.Next == 0 {
			return err
		}
	}
}

// Save each page and its cursor atomically. Once the first page has fixed
// the upper bound, new uploads have newer message IDs and can run safely.
// Their local names are reserved by commit while mu is held.
func (d *Drive) applyHistory(n *Node, page HistoryPage, names libraryNames, seen map[int]bool) error {
	if d.nodes[n.ID] != *n {
		return errors.New("目录已变化，请重新找回文件")
	}
	var changes []any
	for _, f := range page.Files {
		if f.Chat != n.Chat || f.Msg <= 0 || f.FileID == "" || f.Size < 0 {
			return errors.New("文件消息与目标会话不匹配")
		}
		if seen[f.Msg] {
			continue
		}
		seen[f.Msg] = true
		name := libraryName(f.Name, fmt.Sprintf("file-%d", f.Msg), names)
		original := f.Name
		if !validName(original) {
			original = name
		}
		changes = append(changes, Node{
			ID: ID(), Parent: n.ID, Name: name, Original: original, Chat: n.Chat, Msg: f.Msg, FileID: f.FileID,
			Time: f.Time, Size: f.Size, Caption: f.Caption, CaptionMode: "custom", Recalled: true,
		})
	}
	n.HistoryMax = max(n.HistoryMax, page.Newest)
	n.HistoryBefore = page.Next
	if page.Next == 0 {
		n.HistoryAfter = max(n.HistoryAfter, n.HistoryMax)
		n.HistoryMax = 0
	}
	if err := d.commit(append(changes, *n)...); err != nil {
		return err
	}
	d.historyNames = names
	d.recall.Read += page.Count
	d.recall.Added += len(changes)
	return nil
}
