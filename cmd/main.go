package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/luoliwoshang/aruntimetest/cases"
	"github.com/luoliwoshang/aruntimetest/harness"
	"github.com/luoliwoshang/aruntimetest/model"
	"github.com/luoliwoshang/aruntimetest/runner"
)

// ModelConfig 描述一个待测模型。
type ModelConfig struct {
	Name    string `json:"name"`     // 报告里显示的名称
	APIKey  string `json:"api_key"`  // OpenAI API key
	BaseURL string `json:"base_url"` // endpoint
	Model   string `json:"model"`    // API 模型名
}

// ConfigFile 是输入的 JSON 列表。
type ConfigFile struct {
	Models []ModelConfig `json:"models"`
}

func main() {
	configPath := flag.String("f", "models.json", "模型配置文件路径（JSON）")
	numRuns := flag.Int("n", 1, "每个 case 运行次数")
	outputPath := flag.String("output", "report.csv", "CSV 输出文件路径")
	flag.Parse()

	data, err := os.ReadFile(*configPath)
	if err != nil {
		log.Fatalf("读取配置文件失败 %s: %v", *configPath, err)
	}

	var cfg ConfigFile
	if err := json.Unmarshal(data, &cfg); err != nil {
		log.Fatalf("解析配置文件失败: %v", err)
	}
	if len(cfg.Models) == 0 {
		log.Fatal("配置文件中没有模型")
	}

	harnesses := []harness.Harness{
		&harness.StructuredHarness{},
	}

	testCases := cases.P0Cases()

	fmt.Printf("即将运行 %d 个模型 × %d 个 case，每个 case 跑 %d 次\n\n", len(cfg.Models), len(testCases), *numRuns)

	var summaries []*runner.Summary
	for _, mc := range cfg.Models {
		m := model.NewOpenAI(mc.Name, mc.Model, mc.BaseURL, mc.APIKey)
		for _, h := range harnesses {
			s, err := runner.Run(h, m, testCases, *numRuns)
			if err != nil {
				log.Printf("运行失败: %v", err)
				continue
			}
			summaries = append(summaries, s)
		}
	}

	fmt.Println()
	runner.PrintReport(summaries)

	// 写 CSV
	f, err := os.Create(*outputPath)
	if err != nil {
		log.Fatalf("创建 CSV 文件失败: %v", err)
	}
	defer f.Close()
	runner.WriteCSV(f, summaries)
	fmt.Printf("\nCSV 已输出到 %s\n", *outputPath)
}
