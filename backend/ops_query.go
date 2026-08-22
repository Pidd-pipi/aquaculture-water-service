package main

import (
	"strings"
	"sync"
)

func opsMatch(item OpsRecord, query OpsQuery) bool {
	if query.Subject != "" && !strings.Contains(strings.ToLower(item.Subject), strings.ToLower(query.Subject)) {
		return false
	}
	if query.Status != "" && item.Status != query.Status {
		return false
	}
	if query.Priority != "" && item.Priority != query.Priority {
		return false
	}
	if query.Owner != "" && item.Owner != query.Owner {
		return false
	}
	return true
}
func opsQueryDefaults(q OpsQuery) OpsQuery {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 {
		q.PageSize = 25
	}
	if q.PageSize > 200 {
		q.PageSize = 200
	}
	return q
}
func opsBounds(total, page, size int) (int, int) {
	q := opsQueryDefaults(OpsQuery{Page: page, PageSize: size})
	start := (q.Page - 1) * q.PageSize
	if start > total {
		start = total
	}
	end := start + q.PageSize
	if end > total {
		end = total
	}
	return start, end
}
func opsPageCount(total, size int) int {
	if size < 1 || total == 0 {
		return 0
	}
	return (total + size - 1) / size
}
func opsQueryKey(q OpsQuery) string {
	return strings.Join([]string{q.Subject, string(q.Status), string(q.Priority), q.Owner}, "|")
}
func opsClonePage(p OpsPage) OpsPage { p.Items = append([]OpsRecord(nil), p.Items...); return p }
func opsHasNext(p OpsPage) bool      { return p.HasNext }
func opsFirstID(p OpsPage) string {
	if len(p.Items) == 0 {
		return ""
	}
	return p.Items[0].ID
}
func opsLastID(p OpsPage) string {
	if len(p.Items) == 0 {
		return ""
	}
	return p.Items[len(p.Items)-1].ID
}

func opsParallelFilter(items []OpsRecord, q OpsQuery, workers int) []OpsRecord {
	if workers < 1 {
		workers = 1
	}
	if len(items) == 0 {
		return []OpsRecord{}
	}
	chunkSize := (len(items) + workers - 1) / workers
	local := make([][]OpsRecord, workers)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		start := w * chunkSize
		end := start + chunkSize
		if end > len(items) {
			end = len(items)
		}
		if start >= end {
			continue
		}
		wg.Add(1)
		go func(idx, start, end int) {
			defer wg.Done()
			buf := make([]OpsRecord, 0, end-start)
			for _, item := range items[start:end] {
				if opsMatch(item, q) {
					buf = append(buf, item)
				}
			}
			local[idx] = buf
		}(w, start, end)
	}
	wg.Wait()
	total := 0
	for _, buf := range local {
		total += len(buf)
	}
	out := make([]OpsRecord, 0, total)
	for _, buf := range local {
		out = append(out, buf...)
	}
	sortOpsRecords(out)
	return out
}
