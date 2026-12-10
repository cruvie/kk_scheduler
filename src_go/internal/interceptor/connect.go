package interceptor

import (
	"context"
	"log/slog"
	"runtime/debug"

	"connectrpc.com/connect/v2"
	"gitee.com/cruvie/kk_kit/go/kk_grpc"
	"gitee.com/cruvie/kk_kit/go/kk_stage"
	"gitee.com/cruvie/kk_kit/go/multi_lang/kk_id"
	"github.com/cruvie/kk_scheduler/src_go/internal/common_go"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// ConnectStage prepares the request context for the shared handler chain. The
// business handlers are reused across gRPC and Connect, so this mirrors what the
// gRPC interceptor bookkeeping (full method, trace id and auth requirement)
// stores on the context.
func ConnectStage() connect.ServerInterceptor {
	return func(next connect.ServerFunc) connect.ServerFunc {
		return func(ctx context.Context, spec connect.Spec, stream connect.ServerStream) error {
			traceID := kk_id.GenUUID7()
			if callInfo, ok := connect.CallInfoForServerContext(ctx); ok {
				if headerTraceID := callInfo.RequestHeader().Get(kk_stage.TraceIdKey); headerTraceID != "" {
					traceID = headerTraceID
				}
			}
			ctx = metadata.NewIncomingContext(ctx, metadata.Pairs(kk_stage.TraceIdKey, traceID))
			ctx = context.WithValue(ctx, kk_grpc.FullMethodKey, spec.Procedure)
			if methodDesc := findMethodDescriptor(spec.Procedure); methodDesc != nil {
				ctx = context.WithValue(ctx, interceptorAuthKey, common_go.MethodDescGetInterceptorAuth(methodDesc))
			}
			return next(ctx, spec, stream)
		}
	}
}

// ConnectGRPCError translates the grpc status errors returned by the shared
// handler chain into connect errors so the wire protocol keeps the right code.
func ConnectGRPCError() connect.ServerInterceptor {
	return func(next connect.ServerFunc) connect.ServerFunc {
		return func(ctx context.Context, spec connect.Spec, stream connect.ServerStream) error {
			err := next(ctx, spec, stream)
			if err == nil {
				return nil
			}
			if st, ok := status.FromError(err); ok {
				return connect.NewError(connect.Code(st.Code()), st.Message())
			}
			return err
		}
	}
}

// ConnectRecovery converts panics into connect internal errors.
func ConnectRecovery() connect.ServerInterceptor {
	return func(next connect.ServerFunc) connect.ServerFunc {
		return func(ctx context.Context, spec connect.Spec, stream connect.ServerStream) (err error) {
			defer func() {
				if recovered := recover(); recovered != nil {
					slog.Error("connect panic", "panic", recovered, "stack", string(debug.Stack()))
					err = connect.NewError(connect.CodeInternal, "internal server error")
				}
			}()
			return next(ctx, spec, stream)
		}
	}
}
