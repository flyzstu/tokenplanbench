package report

import (
	"html/template"
	"os"
	"tokenplanbench/internal/metrics"
	"tokenplanbench/internal/runner"
)

type data struct {
	Title     string
	Records   []runner.Record
	Summaries []metrics.Summary
}

func Generate(path, title string, rs []runner.Record) error {
	f, e := os.Create(path)
	if e != nil {
		return e
	}
	defer f.Close()
	const page = `<!doctype html><meta charset="utf-8"><title>{{.Title}}</title><style>body{font:14px system-ui;margin:2rem;color:#222}table{border-collapse:collapse}td,th{border:1px solid #ccc;padding:.4rem}th{background:#eee}.ok{color:green}.bad{color:#b00}</style><h1>{{.Title}}</h1><h2>Plan summary</h2><table><tr><th>Plan</th><th>Tasks</th><th>Success</th><th>Pass rate</th><th>Avg score</th><th>Median latency ms</th><th>P95 latency ms</th></tr>{{range .Summaries}}<tr><td>{{.Plan}}</td><td>{{.Count}}</td><td>{{.Success}}</td><td>{{printf "%.1f%%" (mulf .PassRate 100)}}</td><td>{{printf "%.1f" .AverageScore}}</td><td>{{.MedianLatencyMS}}</td><td>{{.P95LatencyMS}}</td></tr>{{end}}</table><h2>Task details</h2><table><tr><th>Run</th><th>Plan</th><th>Task</th><th>Category</th><th>Success</th><th>Score</th><th>Latency ms</th><th>Error</th></tr>{{range .Records}}<tr><td>{{.RunID}}</td><td>{{.Plan}}</td><td>{{.TaskID}}</td><td>{{.Category}}</td><td class="{{if .Success}}ok{{else}}bad{{end}}">{{.Success}}</td><td>{{.Score}}</td><td>{{.LatencyMS}}</td><td>{{.Error}}</td></tr>{{end}}</table>`
	t := template.Must(template.New("page").Funcs(template.FuncMap{"mulf": func(a, b float64) float64 { return a * b }}).Parse(page))
	return t.Execute(f, data{Title: title, Records: rs, Summaries: metrics.Summarize(rs)})
}
