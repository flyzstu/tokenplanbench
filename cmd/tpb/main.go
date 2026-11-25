package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"tokenplanbench/internal/config"
	"tokenplanbench/internal/dataset"
	"tokenplanbench/internal/metrics"
	"tokenplanbench/internal/report"
	"tokenplanbench/internal/runner"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		return
	}
	switch os.Args[1] {
	case "dataset":
		datasetCmd(os.Args[2:])
	case "benchmark":
		benchmarkCmd(os.Args[2:])
	case "report":
		reportCmd(os.Args[2:])
	case "result":
		resultCmd(os.Args[2:])
	default:
		usage()
	}
}
func usage() {
	fmt.Println("tpb dataset list|validate; tpb benchmark run; tpb report generate; tpb result export")
}
func loadTasks(c config.Config, root string) ([]dataset.Task, error) {
	sel := map[string]bool{}
	for _, x := range c.TaskSelection.TaskIDs {
		sel[x] = true
	}
	cats := map[string]bool{}
	for _, x := range c.TaskSelection.Categories {
		cats[x] = true
	}
	return dataset.Load(root, sel, cats)
}
func datasetCmd(args []string) {
	if len(args) < 1 {
		usage()
		return
	}
	fs := flag.NewFlagSet("dataset", flag.ExitOnError)
	root := fs.String("root", "datasets", "dataset root")
	fs.Parse(args[1:])
	tasks, e := dataset.Load(*root, nil, nil)
	if e != nil {
		fatal(e)
	}
	for _, t := range tasks {
		fmt.Printf("%s\t%s\t%s\n", t.ID, t.Category, t.Title)
	}
}
func benchmarkCmd(args []string) {
	if len(args) < 1 || args[0] != "run" {
		usage()
		return
	}
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	cfg := fs.String("config", "configs/example.yaml", "config path")
	root := fs.String("data", "datasets", "dataset root")
	fs.Parse(args[1:])
	c, e := config.Load(*cfg)
	if e != nil {
		fatal(e)
	}
	tasks, e := loadTasks(c, *root)
	if e != nil {
		fatal(e)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	e = runner.Run(ctx, c, tasks)
	stop()
	if e != nil {
		fatal(e)
	}
	fmt.Printf("completed %s (%d tasks per plan)\n", c.ExperimentID, len(tasks))
}
func reportCmd(args []string) {
	if len(args) < 1 || args[0] != "generate" {
		usage()
		return
	}
	fs := flag.NewFlagSet("report generate", flag.ExitOnError)
	raw := fs.String("raw", "", "raw JSONL")
	out := fs.String("out", "reports/report.html", "output")
	fs.Parse(args[1:])
	if *raw == "" {
		fatal(fmt.Errorf("--raw is required"))
	}
	rs, e := metrics.Load(*raw)
	if e != nil {
		fatal(e)
	}
	if e = os.MkdirAll(filepath.Dir(*out), 0755); e != nil {
		fatal(e)
	}
	if e = report.Generate(*out, "TokenPlanBench report", rs); e != nil {
		fatal(e)
	}
	fmt.Println(*out)
}
func resultCmd(args []string) {
	if len(args) < 1 || args[0] != "export" {
		usage()
		return
	}
	fs := flag.NewFlagSet("result export", flag.ExitOnError)
	raw := fs.String("raw", "", "raw JSONL")
	out := fs.String("out", "reports/results.csv", "CSV output")
	fs.Parse(args[1:])
	if *raw == "" {
		fatal(fmt.Errorf("--raw is required"))
	}
	rs, e := metrics.Load(*raw)
	if e != nil {
		fatal(e)
	}
	if e = os.MkdirAll(filepath.Dir(*out), 0755); e != nil {
		fatal(e)
	}
	if e = metrics.ExportCSV(*out, rs); e != nil {
		fatal(e)
	}
	fmt.Println(*out)
}
func fatal(e error) { fmt.Fprintln(os.Stderr, e); os.Exit(1) }
