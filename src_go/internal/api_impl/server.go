package api_impl

import (
	"connectrpc.com/connect/v2"
	"github.com/cruvie/kk_scheduler/src_go/gen/kk_scheduler"
	"github.com/cruvie/kk_scheduler/src_go/gen/kk_scheduler/kk_schedulerconnect"
	"google.golang.org/grpc"
)

type server struct {
	kk_scheduler.UnimplementedKKScheduleServer
}

// RegisterServer registers the KKSchedule API on the native gRPC server.
func RegisterServer(grpcServer *grpc.Server) {
	kk_scheduler.RegisterKKScheduleServer(grpcServer, &server{})
}

// RegisterConnectServer registers the KKSchedule API on the connect server.
// The same server implementation serves both transports.
func RegisterConnectServer(connectServer *connect.Server) {
	kk_schedulerconnect.RegisterKKScheduleHandler(connectServer, &server{})
}
