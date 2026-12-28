// cex-go 交易所后端：用户/余额/下单撮合/行情 REST API。
package main

import (
	"log"
	"os"
	"path/filepath"

	"cex-go/config"
	"cex-go/internal/auth"
	"cex-go/internal/database"
	"cex-go/internal/router"
	"cex-go/internal/service"
)

func main() {
	cfg := config.Load()

	// 单镜像部署时提前确认前端产物在，省得容器起来了才发现所有页面都是 404。
	if cfg.StaticDir != "" {
		if _, err := os.Stat(filepath.Join(cfg.StaticDir, "index.html")); err != nil {
			log.Fatalf("静态目录里没有 index.html: %s", cfg.StaticDir)
		}
	}

	db, err := database.Open(cfg)
	if err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}
	defer db.Close()

	authMgr := auth.NewManager(cfg)

	svc, err := service.New(db, cfg)
	if err != nil {
		log.Fatalf("初始化服务失败: %v", err)
	}

	if cfg.SeedDemo {
		hash, err := authMgr.HashPassword("demo1234")
		if err != nil {
			log.Fatalf("生成演示密码失败: %v", err)
		}
		if err := svc.SeedDemoUser("demo@example.com", hash); err != nil {
			log.Fatalf("写入演示用户失败: %v", err)
		}
		// C2C 聊天的对手方。没有它，订单只有下单人一个人，聊天窗发不出「对面」的消息。
		if err := svc.SeedDemoCounterparty(service.CounterpartyEmail, hash, "心如止水"); err != nil {
			log.Fatalf("写入演示对手方失败: %v", err)
		}
		// P2P 演示商家与广告。没有广告时 /p2p 只能看到空态。
		if err := svc.SeedP2PMarket(hash); err != nil {
			log.Fatalf("写入 P2P 演示广告失败: %v", err)
		}
		log.Println("演示账户已就绪：demo@example.com / demo1234（对手方 seller@example.com / demo1234）")
	}

	r := router.New(cfg, svc, authMgr)

	addr := ":" + cfg.Port
	log.Printf("cex-go 后端启动，监听 %s", addr)
	if cfg.StaticDir != "" {
		log.Printf("前端静态站点: %s", cfg.StaticDir)
	}
	if err := r.Run(addr); err != nil {
		log.Fatalf("HTTP 服务退出: %v", err)
	}
}
