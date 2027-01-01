package drive

import (
	"errors"
	"time"
)

// Admission reserves all queued files. At dispatch, queued files compete
// for the current quota in queue order. Reserve only writes in flight and
// unconfirmed receipts so a stricter preference also covers older jobs.
type allowance struct {
	files     int
	bytes     int64
	unlimited bool
}

func (d *Drive) dispatchAllowance() (allowance, error) {
	if !d.cfg.Limit {
		return allowance{unlimited: true}, nil
	}
	used, count, err := d.used()
	if err != nil {
		return allowance{}, err
	}
	for id := range d.index.held {
		j := d.jobs[id]
		if j.Kind == "upload" && (j.Status == "running" || j.Status == "review") {
			count++
			used += j.Item.Size
		}
	}
	return allowance{files: d.cfg.DailyFiles - count, bytes: int64(d.cfg.DailyGB*(1<<30)) - used}, nil
}

func (a *allowance) take(n Node) bool {
	if a.unlimited {
		return true
	}
	if a.files <= 0 || n.Size > a.bytes {
		return false
	}
	a.files--
	a.bytes -= n.Size
	return true
}

func (d *Drive) checkFileSize(n Node) error {
	if n.Size < 0 || n.Size > int64(d.cfg.SingleGB*(1<<30)) {
		return errors.New("源文件超过当前单文件上限，请调整设置后重试")
	}
	if d.cfg.Limit && n.Size > int64(d.cfg.DailyGB*(1<<30)) {
		return errors.New("源文件超过每日容量上限，请调整设置后重试")
	}
	return nil
}

func (d *Drive) waitForQuota(j Job, t int64) error {
	today := time.UnixMilli(t).In(time.FixedZone("UTC+8", 28800))
	j.Status, j.QuotaWait = "waiting", true
	j.Error = "今日上传额度不足，等待次日或调整限额"
	j.After = time.Date(today.Year(), today.Month(), today.Day()+1, 0, 0, 0, 0, today.Location()).Unix()
	return d.commit(j)
}

func (d *Drive) saveSettings(s Settings) error {
	changes := []any{s}
	if s.Limit != d.cfg.Limit || s.DailyFiles != d.cfg.DailyFiles || s.DailyGB != d.cfg.DailyGB || s.SingleGB != d.cfg.SingleGB {
		for id := range d.index.held {
			j := d.jobs[id]
			if j.Status == "waiting" && j.QuotaWait {
				j.Status, j.Error, j.QuotaWait, j.After = "queued", "", false, 0
				changes = append(changes, j)
			}
		}
	}
	return d.commit(changes...)
}
