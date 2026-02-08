// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package main

import (
	"flag"
	"fmt"
	"net/http"

	"mymusic/internal/biz"
	"mymusic/internal/config"
	"mymusic/internal/handler"
	"mymusic/internal/svc"
	"mymusic/internal/util"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
)

var configFile = flag.String("f", "etc/mymusic-api.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	// 统一获取 uploads 目录的绝对路径
	uploadsDir := util.GetUploadsDir()
	fmt.Printf("[INFO] Serving static files from /uploads at path: %s\n", uploadsDir)

	// 使用 WithFileServer 选项来处理静态文件，这是更可靠的方式
	server := rest.MustNewServer(c.RestConf, rest.WithFileServer("/uploads", http.Dir(uploadsDir)))
	defer server.Stop()

	ctx := svc.NewServiceContext(c)
	handler.RegisterHandlers(server, ctx)

	// 统一错误管理
	httpx.SetErrorHandler(func(err error) (int, any) {
		switch e := err.(type) {
		case *biz.Error:
			return http.StatusOK, biz.Fail(e)
		default:
			return http.StatusInternalServerError, nil
		}
	})

	fmt.Printf("Starting server at %s...\n", c.RestConf.Host)
	server.Start()
}
