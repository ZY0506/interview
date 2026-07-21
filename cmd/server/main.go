// Server 入口：加载指纹规则，启动 HTTP API 服务。
// 支持 -healthcheck 参数用于 Docker HEALTHCHECK 探针（distroless 镜像中无 curl/wget）。
package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/ZY0506/interview/internal/api"
	"github.com/ZY0506/interview/internal/matcher"
)

var healthCheck = flag.Bool("healthcheck", false, "Run health check probe and exit")

func main() {
	flag.Parse()

	// Health check mode: called by Docker HEALTHCHECK
	if *healthCheck {
		addr := os.Getenv("HEALTHCHECK_ADDR")
		if addr == "" {
			addr = "localhost:8080"
		}
		client := &http.Client{Timeout: 3 * time.Second}
		resp, err := client.Get(fmt.Sprintf("http://%s/health", addr))
		if err != nil {
			fmt.Fprintf(os.Stderr, "Health check failed: %v\n", err)
			os.Exit(1)
		}
		defer resp.Body.Close()
		io.Copy(io.Discard, resp.Body)
		if resp.StatusCode != http.StatusOK {
			fmt.Fprintf(os.Stderr, "Health check returned HTTP %d\n", resp.StatusCode)
			os.Exit(1)
		}
		os.Exit(0)
	}

	// 加载指纹规则
	engine, err := matcher.NewEngine("rules/fingerprints.json")
	if err != nil {
		log.Fatalf("Failed to load fingerprint rules: %v", err)
	}
	log.Printf("Fingerprint engine loaded successfully")

	// 设置 HTTP 路由
	handler := api.NewHandler(engine)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	// 启动服务
	cfg := api.DefaultConfig()
	srv := api.NewServer(mux, cfg)
	if err := srv.Start(); err != nil {
		log.Fatalf("Server exited with error: %v", err)
	}
}
