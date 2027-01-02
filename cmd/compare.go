package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/bizshuk/gosdk/v2/config"
	"github.com/bizshuk/gosdk/v2/tui"
	"github.com/bizshuk/os-bench/model"
	"github.com/bizshuk/os-bench/svc/report"
	"github.com/spf13/cobra"
)

// CompareCmd 逐指標比較兩份報告, 依 better 方向標示變好或變差。
var CompareCmd = &cobra.Command{
	Use:     "compare <base> <target>",
	Aliases: []string{"cmp"},
	Short:   "Compare two saved reports metric by metric",
	Example: `  os-bench compare host-a-20260925T130310Z host-b-20260925T140000Z
  os-bench compare old.json new.json`,
	Args: cobra.ExactArgs(2),
	RunE: func(c *cobra.Command, args []string) error {
		dir := config.GetAppDataDir()
		basePath := report.Resolve(dir, args[0])
		targetPath := report.Resolve(dir, args[1])

		base, err := report.Load(basePath)
		if err != nil {
			return err
		}
		target, err := report.Load(targetPath)
		if err != nil {
			return err
		}

		renderComparison(os.Stdout, filepath.Base(basePath), base, filepath.Base(targetPath), target)
		return nil
	},
}

type metricKey struct {
	category string
	name     string
}

type metricDiff struct {
	category string
	name     string
	hasBase  bool
	hasTgt   bool
	baseVal  float64
	tgtVal   float64
	unit     string
	diff     string
	status   string
}

// compareMetrics 依 base 順序逐指標比較 base 與 target, 再補上僅存在於 target 的指標。
func compareMetrics(base, target []model.Result) []metricDiff {
	tgtMap := make(map[metricKey]model.Result, len(target))
	for _, r := range target {
		tgtMap[metricKey{r.Category, r.Name}] = r
	}

	seen := make(map[metricKey]bool, len(base))
	out := make([]metricDiff, 0, len(base)+len(target))
	for _, b := range base {
		k := metricKey{b.Category, b.Name}
		seen[k] = true
		t, ok := tgtMap[k]
		if !ok {
			out = append(out, metricDiff{
				category: b.Category,
				name:     b.Name,
				hasBase:  true,
				baseVal:  b.Value,
				unit:     b.Unit,
				diff:     "-",
				status:   "only in A",
			})
			continue
		}
		out = append(out, diffPair(b, t))
	}
	for _, t := range target {
		k := metricKey{t.Category, t.Name}
		if seen[k] {
			continue
		}
		out = append(out, metricDiff{
			category: t.Category,
			name:     t.Name,
			hasTgt:   true,
			tgtVal:   t.Value,
			unit:     t.Unit,
			diff:     "-",
			status:   "only in B",
		})
	}
	return out
}

func diffPair(base, target model.Result) metricDiff {
	d := metricDiff{
		category: base.Category,
		name:     base.Name,
		hasBase:  true,
		hasTgt:   true,
		baseVal:  base.Value,
		tgtVal:   target.Value,
		unit:     target.Unit,
	}
	if base.Unit != target.Unit {
		d.unit = base.Unit + " / " + target.Unit
		d.diff = "-"
		d.status = "unit mismatch"
		return d
	}

	delta := target.Value - base.Value
	switch {
	case delta == 0:
		d.diff = "0.0%"
	case base.Value == 0:
		d.diff = "n/a"
	default:
		pct := (delta / base.Value) * 100
		d.diff = fmt.Sprintf("%+.1f%%", pct)
	}

	better := target.Better
	if better == "" {
		better = base.Better
	}
	switch {
	case delta == 0:
		d.status = "same"
	case better == model.BETTER_HIGHER && delta > 0:
		d.status = "better"
	case better == model.BETTER_LOWER && delta < 0:
		d.status = "better"
	case better == model.BETTER_HIGHER || better == model.BETTER_LOWER:
		d.status = "worse"
	default:
		d.status = "-"
	}
	return d
}

// comparabilityWarnings 檢查影響兩份報告能否互比的欄位差異。
func comparabilityWarnings(base, target model.Report) []string {
	var warnings []string
	if base.SchemaVersion != target.SchemaVersion {
		warnings = append(warnings, fmt.Sprintf("schema_version differs (%d vs %d)", base.SchemaVersion, target.SchemaVersion))
	}
	if (base.Version != "" || target.Version != "") && base.Version != target.Version {
		warnings = append(warnings, fmt.Sprintf("os-bench version differs (%q vs %q)", base.Version, target.Version))
	}
	if base.Settings.DurationSec != target.Settings.DurationSec {
		warnings = append(warnings, fmt.Sprintf("duration_sec differs (%.2f vs %.2f)", base.Settings.DurationSec, target.Settings.DurationSec))
	}
	if base.Settings.DiskSizeMB != target.Settings.DiskSizeMB {
		warnings = append(warnings, fmt.Sprintf("disk_size_mb differs (%d vs %d)", base.Settings.DiskSizeMB, target.Settings.DiskSizeMB))
	}
	return warnings
}

func renderComparison(w io.Writer, baseLabel string, base model.Report, targetLabel string, target model.Report) {
	meta := tui.Table{
		Headers: []string{"Field", "A (base)", "B (target)"},
		Align:   []int{0, 0, 0},
		Rows: [][]tui.Cell{
			{"report", baseLabel, targetLabel},
			{"host", base.Host.Hostname, target.Host.Hostname},
			{"version", fallbackEmpty(base.Version, "-"), fallbackEmpty(target.Version, "-")},
			{"schema", strconv.Itoa(base.SchemaVersion), strconv.Itoa(target.SchemaVersion)},
			{"generated_at", base.GeneratedAt.Format("2006-01-02 15:04"), target.GeneratedAt.Format("2006-01-02 15:04")},
			{"duration_sec", strconv.FormatFloat(base.Settings.DurationSec, 'f', 2, 64), strconv.FormatFloat(target.Settings.DurationSec, 'f', 2, 64)},
			{"load_avg_1m", strconv.FormatFloat(base.Host.LoadAvg1m, 'f', 2, 64), strconv.FormatFloat(target.Host.LoadAvg1m, 'f', 2, 64)},
		},
	}
	meta.Draw(w, false, false)

	if warnings := comparabilityWarnings(base, target); len(warnings) > 0 {
		fmt.Fprintf(w, "warning: %s\n", strings.Join(warnings, "; "))
	}

	diffs := compareMetrics(base.Results, target.Results)
	table := tui.Table{
		Headers: []string{"Category", "Metric", "A", "B", "Unit", "Diff", "Status"},
		Align:   []int{0, 0, 1, 1, 0, 1, 0},
	}
	for i, d := range diffs {
		aStr, bStr := "-", "-"
		if d.hasBase {
			aStr = formatValue(d.baseVal)
		}
		if d.hasTgt {
			bStr = formatValue(d.tgtVal)
		}
		table.Rows = append(table.Rows, []tui.Cell{d.category, d.name, aStr, bStr, d.unit, d.diff, d.status})
		last := i == len(diffs)-1
		table.Separators = append(table.Separators, !last && diffs[i+1].category != d.category)
	}
	table.Draw(w, false, false)
}

func fallbackEmpty(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}
