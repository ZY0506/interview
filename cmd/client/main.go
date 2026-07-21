// Client 程序：读取本地 JSON 文件，发送给 Server 进行指纹识别，展示识别结果。
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/ZY0506/interview/internal/model"
)

func main() {
	inputFile := flag.String("input", "example_data/input.json", "path to input JSON file")
	serverAddr := flag.String("server", "http://localhost:8080", "server address")
	flag.Parse()

	// 读取输入文件
	data, err := os.ReadFile(*inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input file %s: %v\n", *inputFile, err)
		os.Exit(1)
	}

	var items []model.InputItem
	if err := json.Unmarshal(data, &items); err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing input JSON: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Loaded %d items from %s\n", len(items), *inputFile)
	fmt.Printf("Sending to server at %s\n\n", *serverAddr)

	// 发送请求
	reqBody, _ := json.Marshal(items)
	client := &http.Client{Timeout: 30 * time.Second}

	resp, err := client.Post(*serverAddr+"/fingerprint", "application/json", bytes.NewReader(reqBody))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error calling server: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading response: %v\n", err)
		os.Exit(1)
	}

	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "Server returned error (HTTP %d): %s\n", resp.StatusCode, string(respBody))
		os.Exit(1)
	}

	var results []model.Result
	if err := json.Unmarshal(respBody, &results); err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing response: %v\n", err)
		os.Exit(1)
	}

	// 打印结果表格
	printResults(results)
}

func printResults(results []model.Result) {
	// 表头
	fmt.Printf("%-16s %-6s %-12s %-16s %-12s %-12s %-8s\n",
		"IP", "Port", "Protocol", "Product", "Version", "OS Hint", "Confidence")
	fmt.Println("----------------------------------------------------------------------------------------")

	for _, r := range results {
		osHint := r.OsHint
		if osHint == "" {
			osHint = "-"
		}
		version := r.Version
		if version == "" {
			version = "-"
		}
		confidence := fmt.Sprintf("%.2f", r.Confidence)
		if r.Confidence == 0 {
			confidence = "-"
		}

		fmt.Printf("%-16s %-6d %-12s %-16s %-12s %-12s %-8s\n",
			r.IP, r.Port, r.Protocol, r.Product, version, osHint, confidence)
	}
	fmt.Println("----------------------------------------------------------------------------------------")
	fmt.Printf("\nTotal: %d items processed\n", len(results))
}
