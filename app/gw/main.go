package main

import (
	"context"
	"flag"
	"fmt"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/grpclog"

	gw "gin-grpc/pkg/pb" // Update

	"github.com/gin-gonic/gin"
)

func run() error {
	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Register gRPC server endpoint
	// Note: Make sure the gRPC server is running properly and accessible
	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	err := gw.RegisterUserServiceHandlerFromEndpoint(ctx, mux, "127.0.0.1:9090", opts)
	if err != nil {
		return err
	}
	fmt.Printf("gin gw Listening on port 8080...\n")
	r := gin.Default()

	// Gin 包装 gRPC-Gateway
	// 🟠/v1/*any 可以匹配
	// 🟠/v1/user
	// 🟠/v1/user/123
	r.Any("/v1/*any", func(c *gin.Context) {
		mux.ServeHTTP(c.Writer, c.Request)
	})
	return r.Run(":8080")
}

func main() {
	flag.Parse()

	if err := run(); err != nil {
		grpclog.Fatal(err)
	}
}
