package bootstrap

import (
	"context"
	"log"
	"net"
	"net/http"

	"coffee/config"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/encoding/protojson"
)

var GatewayJSON = runtime.WithMarshalerOption(runtime.MIMEWildcard, &runtime.JSONPb{
	MarshalOptions: protojson.MarshalOptions{UseProtoNames: true, EmitUnpopulated: true},
})

func AppRun(ctx context.Context, cfg config.Config, server *grpc.Server, gateway http.Handler, serviceName string) {
	defer server.Stop()
	go runGRPCServer(cfg.GRPCAddr, server)
	runGatewayServer(ctx, cfg.HTTPAddr, gateway, serviceName)
}

func runGRPCServer(addr string, server *grpc.Server) {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	log.Print("gRPC ", addr)
	if err := server.Serve(listener); err != nil && err != grpc.ErrServerStopped {
		log.Fatal(err)
	}
}

func runGatewayServer(ctx context.Context, addr string, gateway http.Handler, serviceName string) {
	swaggerPath := "internal/pb/swagger/" + serviceName + "_api/" + serviceName + ".swagger.json"
	handler := http.MaxBytesHandler(gateway, 64*1024)
	server := &http.Server{Addr: addr}
	server.Handler = http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Access-Control-Allow-Origin", "http://localhost:8080")
		if request.Method == http.MethodOptions {
			writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, OPTIONS")
			writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			writer.WriteHeader(http.StatusNoContent)
			return
		}
		if request.URL.Path == "/swagger.json" {
			http.ServeFile(writer, request, swaggerPath)
			return
		}
		handler.ServeHTTP(writer, request)
	})
	go func() {
		<-ctx.Done()
		server.Close()
	}()

	log.Print("HTTP ", addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
