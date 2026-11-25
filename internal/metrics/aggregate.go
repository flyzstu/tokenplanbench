package metrics

import (
	"encoding/csv"
	"fmt"
	"os"
	"sort"
	"tokenplanbench/internal/model"
	"tokenplanbench/internal/storage"
)

type Summary struct {
	Plan            string
	Count           int
	Success         int
	PassRate        float64
	AverageScore    float64
	MedianLatencyMS int64
	P95LatencyMS    int64
	RetryRate       float64
}

func Summarize(rs []model.Record) []Summary {
	groups := map[string][]model.Record{}
	for _, r := range rs {
		groups[r.Plan] = append(groups[r.Plan], r)
	}
	var out []Summary
	for p, rows := range groups {
		if len(rows) == 0 {
			continue
		}
		lat := make([]int64, len(rows))
		total, succ := 0, 0
		for i, r := range rows {
			lat[i] = r.LatencyMS
			if r.Success {
				succ++
			}
			if r.Score != nil {
				total += int(*r.Score)
			}
		}
		sort.Slice(lat, func(i, j int) bool { return lat[i] < lat[j] })
		avg := float64(total) / float64(len(rows))
		out = append(out, Summary{Plan: p, Count: len(rows), Success: succ, PassRate: float64(succ) / float64(len(rows)), AverageScore: avg, MedianLatencyMS: lat[len(lat)/2], P95LatencyMS: lat[min(len(lat)-1, int(float64(len(lat)-1)*.95))]})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Plan < out[j].Plan })
	return out
}
func ExportCSV(path string, rs []model.Record) error {
	f, e := os.Create(path)
	if e != nil {
		return e
	}
	defer f.Close()
	w := csv.NewWriter(f)
	defer w.Flush()
	if e = w.Write([]string{"run_id", "plan", "task_id", "category", "success", "score", "latency_ms", "error"}); e != nil {
		return e
	}
	for _, r := range rs {
		score := ""
		if r.Score != nil {
			score = fmt.Sprint(*r.Score)
		}
		errv := ""
		if r.Error != nil {
			errv = *r.Error
		}
		if e = w.Write([]string{r.RunID, r.Plan, r.TaskID, r.Category, fmt.Sprint(r.Success), score, fmt.Sprint(r.LatencyMS), errv}); e != nil {
			return e
		}
	}
	return w.Error()
}
func Load(path string) ([]model.Record, error) { return storage.ReadJSONL(path) }
