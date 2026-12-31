package main

import (
	"github.com/cloudwego/kitex/server"
	"github.com/kouleen/common/bootstrap"
	"github.com/kouleen/common/middleware"
	"github.com/kouleen/idl/kitex_gen/content/contentservice"
	"github.com/kouleen/idl/kitex_gen/rpc"
)

func main() {
	bootstrap.Run(rpc.CONTENT_RPC_SERVER, func(option ...server.Option) server.Server {
		return contentservice.NewServer(new(ContentServiceImpl), option...)
	}, bootstrap.WithServerMiddleware(middleware.RpcServerMiddleware, middleware.TxServerMiddleware))
}
