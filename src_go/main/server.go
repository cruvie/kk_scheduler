package main

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"gitee.com/cruvie/kk_kit/go/kk_grpc"
	"gitee.com/cruvie/kk_kit/go/kk_server"
	"gitee.com/cruvie/kk_kit/go/kk_stage"
	"github.com/cruvie/kk_scheduler/src_go/internal/api_impl"
	"github.com/cruvie/kk_scheduler/src_go/internal/common_go"
	"github.com/cruvie/kk_scheduler/src_go/internal/g_config"
	"github.com/cruvie/kk_scheduler/src_go/internal/interceptor"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/recovery"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
)

func getGrpcServer(stage *kk_stage.Stage) *grpc.Server {
	grpcServer := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),

		grpc.ChainUnaryInterceptor(
			interceptor.UnaryInit(),
			interceptor.UnaryLogging(g_config.Config.ConfigSlog),
			recovery.UnaryServerInterceptor(recovery.WithRecoveryHandler(interceptor.PanicRecovery)),
		),
	)
	{
		kk_grpc.SetCheckFieldsFn(common_go.CheckFields)
		kk_grpc.RegisterReflectionServer(stage, g_config.Config.GrpcPort, grpcServer)
		kk_grpc.RegisterKKHealthCheckServer(grpcServer)
		api_impl.RegisterServer(grpcServer)
	}

	return grpcServer
}

func NewGrpcServer(stage *kk_stage.Stage) *kk_server.KKRunServer {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", g_config.Config.GrpcPort))
	if err != nil {
		panic(err)
	}
	grpcServer := getGrpcServer(stage)

	run := func() {
		if err := grpcServer.Serve(listener); err != nil {
			panic(err)
		}
	}
	done := func(quitCh <-chan struct{}) {
		<-quitCh
		grpcServer.GracefulStop()
	}

	return &kk_server.KKRunServer{
		Run:  run,
		Done: done,
	}
}

// NewConnectServer serves the KKSchedule API over the connect protocol (and the
// gRPC-Web protocol) for the web client.
func NewConnectServer(stage *kk_stage.Stage) *kk_server.KKRunServer {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", g_config.Config.HttpPort))
	if err != nil {
		panic(err)
	}

	kk_grpc.SetCheckFieldsFn(common_go.CheckFields)

	connectServer := connect.NewServer(
		interceptor.ConnectRecovery(),
		interceptor.ConnectStage(),
		interceptor.ConnectGRPCError(),
	)
	api_impl.RegisterConnectServer(connectServer)

	mux := http.NewServeMux()
	connecthttp.Mount(mux, connectServer)
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	httpServer := &http.Server{Handler: withCORS(mux)}

	run := func() {
		if err := httpServer.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			panic(err)
		}
	}
	done := func(quitCh <-chan struct{}) {
		<-quitCh
		if err := httpServer.Shutdown(stage.Ctx); err != nil {
			slog.Error("connect server shutdown failed", "err", err)
		}
	}

	return &kk_server.KKRunServer{
		Run:  run,
		Done: done,
	}
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Accept, Authorization, Connect-Protocol-Version, Connect-Timeout-Ms, Grpc-Timeout, X-User-Agent, JwtAuthKey, TraceId")
		w.Header().Set("Access-Control-Expose-Headers", "Connect-Protocol-Version, Grpc-Status, Grpc-Message")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
