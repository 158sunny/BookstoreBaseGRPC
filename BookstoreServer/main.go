package main

import (
	"bookstore/db"
	"bookstore/pb"
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// 实现服务

func main() {
	//数据库初始化
	if err := db.Init(); err != nil {
		fmt.Println(err)
	}

	//监听端口
	listener, err := net.Listen("tcp", ":8087")
	if err != nil {
		fmt.Println(err)
	}

	//创建rpc服务器
	server := grpc.NewServer()

	//注册服务到服务器
	pb.RegisterBookstoreServer(server, &shelf{bs: &db.Bookstore{}})

	////启动服务器
	//go func() {
	//	if err := server.Serve(listener); err != nil {
	//		fmt.Println(err)
	//	}
	//}()
	//
	////创建客户端
	//conn, err := grpc.NewClient("localhost:8087", grpc.WithTransportCredentials(insecure.NewCredentials()))
	//if err != nil {
	//	fmt.Println(err)
	//}
	//
	////创建路由器
	//mux := runtime.NewServeMux()
	////将请求转发到conn
	//if err := pb.RegisterBookstoreHandler(context.Background(), mux, conn); err != nil {
	//	fmt.Println(err)
	//}
	//
	////创建http服务器
	//httpServer := &http.Server{
	//	Addr:    ":8088",
	//	Handler: mux,
	//}
	//
	////启动http服务器
	//fmt.Println(httpServer.ListenAndServe())

	//使用同一端口

	gatewayMux := runtime.NewServeMux()
	dialOption := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	//将服务注册到端口8087
	if err := pb.RegisterBookstoreHandlerFromEndpoint(context.Background(), gatewayMux, "localhost:8087", dialOption); err != nil {
		fmt.Println(err)
	}

	//可以省略（用于拓展未来 的子路由或子路由器）
	mux := http.NewServeMux()
	mux.Handle("/", gatewayMux)

	httpServer := &http.Server{
		Addr:    ":8087",
		Handler: grpcHandlerFunc(server, mux),
	}

	fmt.Println(httpServer.Serve(listener))
}

func grpcHandlerFunc(grpcServer *grpc.Server, otherHandler http.Handler) http.Handler {
	return h2c.NewHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ProtoMajor == 2 && strings.Contains(r.Header.Get("Content-Type"), "application/grpc") {
			grpcServer.ServeHTTP(w, r)
		} else {
			otherHandler.ServeHTTP(w, r)
		}
	}), &http2.Server{})
}
