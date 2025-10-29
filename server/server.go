package server

import (
	"context"
	"crypto/tls"
	auth "filestorage/authentication"
	cnt "filestorage/constants"
	"filestorage/eventpublish"
	epGRPC "filestorage/eventpublish/grpc"
	"filestorage/logger"
	midUnary "filestorage/middlewares/unary"
	"filestorage/modules/ftp"
	"filestorage/modules/sftp"
	"filestorage/services"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/mviper"
	"github.com/Zillaforge/toolkits/tracer"
)

var srvHTTP *http.Server
var srvGRPC *grpc.Server

func Run() {
	start()
	signAction()
	stop()
}

func start() {
	prepareUpstreamServices()
	startGRPCServer()
	startUpstreamServices()
	startHTTPServer()
	startFTPServer()
	startSFTPServer()
}

func stop() {
	stopHTTPServer()
	stopGRPCServer()
	stopUpstreamServices()
}

func prepareUpstreamServices() {
	{ // logger
		// 初始化 Logger
		logger.Init("fs.log")
		// 初始化 FTP Access Logger
		logger.InitAccessLogger(mviper.GetString("filestorage.logger.access_log.ftp.filename"))
		// 初始化 SFTP Access Logger
		logger.InitAccessLogger(mviper.GetString("filestorage.logger.access_log.sftp.filename"))
		// 初始化 Event Consume Logger
		// logger.InitEventConsumeLogger("fs_eventconsume.log")
	}

	{ // tracer (jaeger)
		if mviper.GetBool("filestorage.tracer.enable") {
			tracer.Init(&tracer.Config{
				ServiceName: mviper.GetString("filestorage.instance"),
				Endpoint:    mviper.GetString("filestorage.tracer.host"),
				Timeout:     mviper.GetInt("filestorage.tracer.timeout"),
			})
		}
	}
}

func startUpstreamServices() {
	{ // services
		// 初始化 Services
		if err := services.InitServices(); err != nil {
			fmt.Println(tkErr.New(cnt.ServerInternalServerErr).WithInner(err))
			os.Exit(1)
		}
	}

	{ // authentication
		auth.Init(mviper.GetString("authentication.service"))
	}

	{
		// Initialize all of event publish plugins
		eventpublish.InitAllPlugins()
	}

	// { // event consume
	// 	eventconsume.New(mviper.GetString("event_consume.service"))
	// }
}

func startGRPCServer() {
	zap.L().Info(serverStartInfo("GRPC", mviper.GetString("filestorage.grpc.host"), mviper.GetBool("filestorage.tls.enable")))

	lis, err := net.Listen("tcp", mviper.GetString("filestorage.grpc.host"))
	if err != nil {
		zap.L().Error(fmt.Sprintf("failed to listen of GRPC Port: %v, %s", err, mviper.GetString("filestorage.grpc.host")))
	}
	grpcOptions := []grpc.ServerOption{
		grpc.ChainUnaryInterceptor(tracer.RequestIDParser(), midUnary.ActionParser()),
		grpc.UnaryInterceptor(tracer.NewGRPCUnaryServerInterceptor()),
		grpc.WriteBufferSize(mviper.GetInt("filestorage.grpc.write_buffer_size")),
		grpc.ReadBufferSize(mviper.GetInt("filestorage.grpc.read_buffer_size")),
		grpc.MaxRecvMsgSize(mviper.GetInt("filestorage.grpc.max_receive_message_size")),
		grpc.MaxSendMsgSize(mviper.GetInt("filestorage.grpc.max_send_message_size")),
	}

	if mviper.GetBool("filestorage.tls.enable") {
		c, err := credentials.NewServerTLSFromFile(mviper.GetString("filestorage.tls.cert_path"), mviper.GetString("filestorage.tls.key_path"))
		if err != nil {
			log.Fatalf("credentials.NewServerTLSFromFile err: %v", err)
		}
		grpcOptions = append(grpcOptions, grpc.Creds(c))
	}

	srvGRPC = grpc.NewServer(grpcOptions...)
	go func() {
		if err := srvGRPC.Serve(lis); err != nil {
			zap.L().Error(fmt.Sprintf("failed to GRPC Server: %v", err))
		}
	}()
	os.Remove(mviper.GetString("filestorage.grpc.unix_socket.path"))
	lis2, err := net.Listen("unix", mviper.GetString("filestorage.grpc.unix_socket.path"))
	if err != nil {
		zap.L().Error(fmt.Sprintf("failed to listen of GRPC Port: %v, %s", err, mviper.GetString("filestorage.grpc.host")))
	}
	go func() {
		if err := srvGRPC.Serve(lis2); err != nil {
			zap.L().Error(fmt.Sprintf("failed to GRPC Server: %v", err))
		}
	}()
}

func startHTTPServer() {
	zap.L().Info(serverStartInfo("HTTP",
		mviper.GetString("filestorage.http.host"),
		mviper.GetBool("filestorage.tls.enable")))

	if mviper.GetBool("filestorage.tls.enable") {
		srvHTTP = &http.Server{
			Addr:    mviper.GetString("filestorage.http.host"),
			Handler: router(),
			TLSConfig: &tls.Config{
				MinVersion: tls.VersionTLS12,
				MaxVersion: tls.VersionTLS13,
			},
		}
		go func() {
			if err := srvHTTP.ListenAndServeTLS(
				mviper.GetString("filestorage.tls.cert_path"),
				mviper.GetString("filestorage.tls.key_path")); err != nil && err != http.ErrServerClosed {
				log.Fatalf("listen: %s\n", err)
			}
		}()
	} else {
		srvHTTP = &http.Server{
			Addr:    mviper.GetString("filestorage.http.host"),
			Handler: router(),
		}
		go func() {
			if err := srvHTTP.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatalf("listen: %s\n", err)
			}
		}()
	}
}

func startFTPServer() {
	if mviper.GetBool("filestorage.ftp.enable") {
		go ftp.Start(mviper.GetString("filestorage.ftp.root_path"), mviper.GetInt("filestorage.ftp.port"))
	}
}

func startSFTPServer() {
	if mviper.GetBool("filestorage.sftp.enable") {
		go sftp.Start(mviper.GetString("filestorage.sftp.root_path"))
	}
}

func signAction() {
	quit := make(chan os.Signal, 1)
	//lint:ignore SA1017 ...
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM, syscall.SIGUSR2)
	//lint:ignore S1000 ...
	for {
		select {
		case sign := <-quit:
			switch sign {
			case syscall.SIGINT, syscall.SIGTERM:
				zap.L().Info("Shutdown Service.")
				return
			case syscall.SIGUSR2:
				stop()
				start()
			default:
				fmt.Println("Other Signal ", sign)
				return
			}
		}
	}
}

func stopHTTPServer() {
	srvHTTP.Shutdown(context.Background())
}
func stopGRPCServer() {
	srvGRPC.Stop()
}
func stopUpstreamServices() {
	epGRPC.ClosePlugins()
}

func serverStartInfo(serverName, host string, tlsEnable bool) string {
	tls := "disabled"
	if tlsEnable {
		tls = "enabled"
	}
	return fmt.Sprintf("%s server started at %s and TLS is %s", serverName, host, tls)
}
