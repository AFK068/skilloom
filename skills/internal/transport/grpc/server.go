package grpcserver

import (
	"context"
	"errors"
	"fmt"
	"net"

	"go.uber.org/fx"
	"go.uber.org/zap"
	"google.golang.org/grpc"

	"github.com/AFK068/skilloom/skills/internal/config"
	pb "github.com/AFK068/skilloom/skills/internal/pb/skills"
)

type Deps struct {
	fx.In

	Cfg        config.Config
	Handler    *Handler
	Log        *zap.Logger
	Shutdowner fx.Shutdowner
}

type Server struct {
	deps     Deps
	srv      *grpc.Server
	listener net.Listener
	log      *zap.Logger
}

func New(d Deps) *Server {
	srv := grpc.NewServer()
	pb.RegisterSkillsServiceServer(srv, d.Handler)

	return &Server{
		deps: d,
		srv:  srv,
		log:  d.Log.Named("grpc"),
	}
}

func (s *Server) Start(lc fx.Lifecycle) {
	lc.Append(fx.Hook{
		OnStart: s.onStart,
		OnStop:  s.onStop,
	})
}

func (s *Server) onStart(ctx context.Context) error {
	var cfg net.ListenConfig
	listener, err := cfg.Listen(ctx, "tcp", s.deps.Cfg.GRPC.Addr)
	if err != nil {
		return fmt.Errorf("listen grpc: %w", err)
	}

	s.listener = listener
	s.log.Info("server starting", zap.String("addr", listener.Addr().String()))
	go s.serve()
	return nil
}

func (s *Server) serve() {
	if err := s.srv.Serve(s.listener); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
		s.log.Error("grpc server error", zap.Error(err))
		if err := s.deps.Shutdowner.Shutdown(fx.ExitCode(1)); err != nil {
			s.log.Error("shutdown failed", zap.Error(err))
		}
	}
}

func (s *Server) onStop(ctx context.Context) error {
	cancel := context.AfterFunc(ctx, s.srv.Stop)
	defer cancel()

	s.srv.GracefulStop()
	return ctx.Err()
}
