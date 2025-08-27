package client

import (
	"GolandProjects/notification/config"
	"fmt"
	"github.com/appleboy/gorush/rpc/proto"
	"google.golang.org/grpc"
)

//
//import (
//	"context"
//	"crypto/tls"
//	"crypto/x509"
//	"fmt"
//	"github.com/gofiber/fiber/v2/log"
//	"google.golang.org/grpc/keepalive"
//	"os"
//	"time"
//
//	"GolandProjects/notification/config"
//	"github.com/appleboy/gorush/rpc/proto"
//	"google.golang.org/grpc"
//)
//
//var (
//	// Cert is a self signed certificate
//	Cert tls.Certificate
//	// CertPool contains the self signed certificate
//	CertPool *x509.CertPool
//)
//
//type GrpcClientI interface {
//	GorushService() proto.GorushClient
//}
//
//type GrpcClient struct {
//	cfg         *config.Config
//	connections map[string]interface{}
//}
//
//func New(cfg *config.Config) (*GrpcClient, error) {
//	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
//	defer cancel()
//
//	// Adds gRPC internal logs. This is quite verbose, so adjust as desired!
//	//log := grpclog.NewLoggerV2(os.Stdout, io.Discard, io.Discard)
//	//grpclog.SetLoggerV2(log)
//
//	opts := []grpc.DialOption{
//		grpc.WithInsecure(),
//		grpc.WithKeepaliveParams(keepalive.ClientParameters{
//			Time:                30 * time.Second, // send pings every 10 seconds if there is no activity
//			Timeout:             20 * time.Second, // wait 20 second for ping ack before considering the connection dead
//			PermitWithoutStream: true,             // send pings even without active streams
//		}),
//		//grpc.WithChainUnaryInterceptor(
//		//	middleware.AppendMetadataToOutgoingUnaryContext(),
//		//	firewall.AppendIdentityToOutgoingUnaryContext(),
//		//	middleware.TransformUnaryIncomingError(),
//		//	middleware.LogOutgoingUnaryRequest(),
//		//),
//		//grpc.WithChainStreamInterceptor(
//		//	middleware.AppendMetadataToOutgoingStreamContext(),
//		//	firewall.AppendIdentityToOutgoingStreamContext(),
//		//	middleware.TransformStreamIncomingError(),
//		//	middleware.LogOutgoingStreamRequest(),
//		//),
//	}
//	conn, err := grpc.DialContext(ctx, fmt.Sprintf("%s:%s", cfg.Gorush.GorushHost, cfg.Gorush.GorushPort), opts...)
//	if err != nil {
//		log.Error(ctx, fmt.Sprintf("[gRPC|Client] auth conn dial error: %v", err))
//		os.Exit(1)
//	}
//
//	//return conn
//	return &GrpcClient{
//		cfg: cfg,
//		connections: map[string]interface{}{
//			"gorush_service": proto.NewGorushClient(conn),
//		},
//	}, nil
//}
//
//func (g *GrpcClient) GorushService() proto.GorushClient {
//	return g.connections["gorush_service"].(proto.GorushClient)
//}

type GrpcClientI interface {
	GorushService() proto.GorushClient
}

type GrpcClient struct {
	cfg         config.Config
	connections map[string]interface{}
}

func New(cfg *config.Config) (*GrpcClient, error) {
	connGorush, err := grpc.Dial(
		fmt.Sprintf("%s:%s", cfg.Gorush.GorushHost, cfg.Gorush.GorushPort),
		grpc.WithInsecure())

	if err != nil {
		return nil, fmt.Errorf("gorush service dial host: %s port: %s error: %w",
			cfg.Gorush.GorushHost, cfg.Gorush.GorushPort, err)
	}

	return &GrpcClient{
		connections: map[string]interface{}{
			"gorush_service": proto.NewGorushClient(connGorush),
		},
	}, nil
}

func (g *GrpcClient) GorushService() proto.GorushClient {
	return g.connections["gorush_service"].(proto.GorushClient)
}
