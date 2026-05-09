package runner

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/luoliwoshang/aruntimetest/cases"
	"github.com/luoliwoshang/aruntimetest/eval"
	"github.com/luoliwoshang/aruntimetest/harness"
	"github.com/luoliwoshang/aruntimetest/model"
)

// CaseAggResult 单条 case 多次运行后的聚合结果。
type CaseAggResult struct {
	CaseID          string
	ExpectedSummary string
	Passed          int
	Failed          int
	FailDetails     []string // "r2: Direct Response" 之类
}

// Summary 汇总一次 harness × model 的多轮结果。
type Summary struct {
	Harness string
	Model   string
	Results []*CaseAggResult
}

// PassRate 返回通过率。
func (s *Summary) PassRate() string {
	if len(s.Results) == 0 {
		return "-"
	}
	total := 0
	passed := 0
	for _, r := range s.Results {
		passed += r.Passed
		total += r.Passed + r.Failed
	}
	if total == 0 {
		return "-"
	}
	return fmt.Sprintf("%d/%d (%.0f%%)", passed, total, float64(passed)/float64(total)*100)
}

// Run 对每个 case 跑 numRuns 次，返回聚合结果。
func Run(har harness.Harness, mod model.Model, testCases []cases.TestCase, numRuns int) (*Summary, error) {
	s := &Summary{
		Harness: har.Name(),
		Model:   mod.Name(),
	}

	fmt.Printf("  harness=%s model=%s runs=%d\n", har.Name(), mod.Name(), numRuns)
	totalCases := len(testCases) * numRuns
	runIdx := 0

	for _, tc := range testCases {
		aggr := &CaseAggResult{
			CaseID:          tc.ID,
			ExpectedSummary: eval.SummarizeExpected(tc.Expected),
		}

		for run := 1; run <= numRuns; run++ {
			runIdx++
			fmt.Printf("    [%d/%d] %s run %d/%d ... ", runIdx, totalCases, tc.ID, run, numRuns)

			t0 := time.Now()
			req, err := har.BuildRequest(tc.Capsule)
			if err != nil {
				return nil, fmt.Errorf("%s build request: %w", tc.ID, err)
			}

			resp, err := mod.Chat(req)
			if err != nil {
				fmt.Printf("❌ %s\n", err)
				aggr.Failed++
				aggr.FailDetails = append(aggr.FailDetails, fmt.Sprintf("r%d: API error %s", run, err))
				continue
			}

			result := eval.Evaluate(tc.ID, resp, tc.Expected)

			if result.Passed {
				aggr.Passed++
				fmt.Printf("✓ (%s)\n", time.Since(t0).Round(time.Millisecond))
			} else {
				aggr.Failed++
				fmt.Printf("✗ (%s)\n", time.Since(t0).Round(time.Millisecond))
				detail := fmt.Sprintf("r%d: %s", run, result.ActualSummary)
				if len(result.Errors) > 0 {
					detail += " [" + strings.Join(result.Errors, "; ") + "]"
				}
				aggr.FailDetails = append(aggr.FailDetails, detail)
				fmt.Printf("      期望: %s\n", result.ExpectedSummary)
				fmt.Printf("      实际: %s\n", result.ActualSummary)
				for _, e := range result.Errors {
					fmt.Printf("      ✗ %s\n", e)
				}
				fmt.Println()
				dumpRequest(req, resp)
			}
		}

		s.Results = append(s.Results, aggr)
	}

	return s, nil
}

// WriteCSV 输出方案 A 横向对比 CSV。
func WriteCSV(w io.Writer, summaries []*Summary) {
	cw := csv.NewWriter(w)

	if len(summaries) == 0 {
		return
	}

	// 表头
	header := []string{"Case", "Expected"}
	for _, s := range summaries {
		totalRuns := 0
		for _, r := range s.Results {
			totalRuns += r.Passed + r.Failed
		}
		avgRuns := 0
		if len(s.Results) > 0 {
			avgRuns = totalRuns / len(s.Results)
		}
		header = append(header,
			fmt.Sprintf("%s (n=%d)", s.Model, avgRuns),
			"fail_detail",
		)
	}
	cw.Write(header)

	n := len(summaries[0].Results)

	// 每行一个 case
	for i := 0; i < n; i++ {
		row := []string{
			summaries[0].Results[i].CaseID,
			summaries[0].Results[i].ExpectedSummary,
		}
		for _, s := range summaries {
			r := s.Results[i]
			total := r.Passed + r.Failed
			rate := float64(r.Passed) / float64(total) * 100
			row = append(row,
				fmt.Sprintf("%d/%d (%.0f%%)", r.Passed, total, rate),
				strings.Join(r.FailDetails, " | "),
			)
		}
		cw.Write(row)
	}

	// 汇总行
	overall := []string{"", "Overall"}
	for _, s := range summaries {
		overall = append(overall, s.PassRate(), "")
	}
	cw.Write(overall)

	cw.Flush()
}

// PrintReport 保留原终端表格输出（向后兼容）。
func PrintReport(summaries []*Summary) {
	// 终端简洁输出
	for _, s := range summaries {
		total := 0
		passed := 0
		for _, r := range s.Results {
			total += r.Passed + r.Failed
			passed += r.Passed
		}
		fmt.Printf("[%s+%s] %d/%d (%.0f%%)\n", s.Harness, s.Model, passed, total, float64(passed)/float64(total)*100)
	}

	// 失败详情
	fmt.Println("\n--- 失败详情 ---")
	for _, s := range summaries {
		for _, r := range s.Results {
			if r.Failed > 0 {
				fmt.Printf("\n[%s+%s] %s 期望: %s\n", s.Harness, s.Model, r.CaseID, r.ExpectedSummary)
				for _, d := range r.FailDetails {
					fmt.Printf("  ✗ %s\n", d)
				}
			}
		}
	}
}

func dumpRequest(req *harness.LLMRequest, resp *harness.LLMResponse) {
	reqJSON, _ := json.MarshalIndent(req, "      ", "  ")
	fmt.Println(string(reqJSON))

	if resp != nil {
		respJSON, _ := json.MarshalIndent(resp, "      ", "  ")
		fmt.Println(string(respJSON))
	}
}
