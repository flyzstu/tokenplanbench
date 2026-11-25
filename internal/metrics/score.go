package metrics

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"tokenplanbench/internal/dataset"
)

func Score(t dataset.Task, output, workspace string) (float64, bool) {
	out := dataset.Normalize(output)
	switch t.Scoring.Type {
	case "exact":
		return boolScore(out == dataset.Normalize(t.Expected))
	case "json_equal":
		want, wantOK := decodeJSON(t.Expected)
		got, gotOK := decodeJSON(out)
		return boolScore(wantOK && gotOK && reflect.DeepEqual(want, got))
	case "contains_all":
		for _, x := range t.ExpectedContains {
			if !strings.Contains(strings.ToLower(out), strings.ToLower(x)) {
				return 0, false
			}
		}
		return 100, true
	case "file_exact":
		b, e := os.ReadFile(filepath.Join(workspace, t.ExpectedFile))
		if e != nil {
			return 0, false
		}
		return boolScore(dataset.Normalize(string(b)) == dataset.Normalize(t.ExpectedContent))
	default:
		return 0, false
	}
}

// Decode one JSON value without rounding large integers to float64.
func decodeJSON(s string) (any, bool) {
	d := json.NewDecoder(strings.NewReader(s))
	d.UseNumber()
	var value any
	if err := d.Decode(&value); err != nil {
		return nil, false
	}
	return value, d.Decode(new(any)) == io.EOF
}
func boolScore(ok bool) (float64, bool) {
	if ok {
		return 100, true
	}
	return 0, false
}
