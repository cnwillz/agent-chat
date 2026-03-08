package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/cnwillz/agent-chat/internal/api"
	"github.com/cnwillz/agent-chat/internal/service"
	"github.com/cnwillz/agent-chat/internal/store"
)

func main() {
	// 命令行参数
	dbPath := flag.String("db", "sqlite.db", "SQLite database path")
	port := flag.String("port", "8080", "HTTP server port")
	flag.Parse()

	// 初始化存储
	s, err := store.NewStore(*dbPath)
	if err != nil {
		log.Fatalf("failed to init store: %v", err)
	}
	defer s.Close()

	// 初始化服务
	bus := service.NewMessageBus(s)

	// 初始化 API
	apiHandler := api.NewAPI(bus)

	// 注册路由
	mux := http.NewServeMux()
	apiHandler.RegisterRoutes(mux)

	// 启动服务器
	addr := ":" + *port
	log.Printf("Starting Agent Chat server on %s", addr)
	log.Printf("API endpoints:")
	log.Printf("  POST   /channels                    - Create channel")
	log.Printf("  POST   /channels/{name}/messages    - Send message")
	log.Printf("  GET    /agents/{id}/channels        - Get channel list")
	log.Printf("  GET    /agents/{id}/channels/{ch}/messages - Get unread messages")

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
