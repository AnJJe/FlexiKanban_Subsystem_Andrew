package grpc

import (
	"context"
	"errors"
	"fmt"
	"net"
	nethttp "net/http"

	wsadapter "github.com/flexi-kanban/chat-service/internal/adapters/websocket"
	"github.com/flexi-kanban/chat-service/internal/app"
	"github.com/flexi-kanban/chat-service/internal/domain"
	chatv1 "github.com/flexi-kanban/chat-service/proto/gen/chat/v1"
	"github.com/fullstorydev/grpcui/standalone"
	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

// Config - настройки gRPC сервера.
type Config struct {
	// Address - адрес gRPC сервера.
	Address string
	// EnableReflection - включает рефлексию.
	EnableReflection bool
	// EnableUI - включает grpcui.
	EnableUI bool
	// UIAddress - адрес grpcui.
	UIAddress string
}

// Server - gRPC сервер чат-сервиса.
type Server struct {
	chatv1.UnimplementedChatServiceServer
	// cfg - настройки сервера.
	cfg Config
	// usecase - бизнес-логика.
	usecase *app.ChatUseCase
	// grpcServer - низкоуровневый gRPC сервер.
	grpcServer *grpc.Server
	// log - логгер.
	log *zerolog.Logger
	// wsHub - вебсокет-хаб для рассылки.
	wsHub *wsadapter.Hub
}

// NewServer - создает gRPC сервер и регистрирует сервис.
func NewServer(cfg Config, usecase *app.ChatUseCase, wsHub *wsadapter.Hub, log *zerolog.Logger, opts ...grpc.ServerOption) *Server {
	l := log
	if l == nil {
		noop := zerolog.Nop()
		l = &noop
	}
	if cfg.Address == "" {
		cfg.Address = ":9095"
	}
	// Создаем gRPC сервер.
	server := grpc.NewServer(opts...)
	s := &Server{
		cfg:        cfg,
		usecase:    usecase,
		grpcServer: server,
		log:        l,
		wsHub:      wsHub,
	}
	chatv1.RegisterChatServiceServer(server, s)
	if cfg.EnableReflection {
		reflection.Register(server)
	}
	return s
}

// Start - запускает gRPC сервер и grpcui.
func (s *Server) Start() (<-chan error, error) {
	lis, err := net.Listen("tcp", s.cfg.Address)
	if err != nil {
		return nil, fmt.Errorf("listen gRPC: %w", err)
	}

	errCh := make(chan error, 1)
	go func() {
		s.log.Info().Str("addr", s.cfg.Address).Msg("grpc server listening")
		if err := s.grpcServer.Serve(lis); err != nil {
			if err != grpc.ErrServerStopped {
				errCh <- err
			}
		}
		close(errCh)
	}()

	if s.cfg.EnableUI {
		if s.cfg.UIAddress == "" {
			s.cfg.UIAddress = ":8090"
		}
		go s.startUI()
	}

	return errCh, nil
}

// GracefulStop - мягко останавливает gRPC сервер.
func (s *Server) GracefulStop() {
	s.grpcServer.GracefulStop()
}

// startUI - запускает grpcui.
func (s *Server) startUI() {
	conn, err := grpc.Dial(s.cfg.Address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		s.log.Error().Err(err).Msg("failed to connect grpcui to target")
		return
	}
	defer conn.Close()

	handler, err := standalone.HandlerViaReflection(context.Background(), conn, s.cfg.Address)
	if err != nil {
		s.log.Error().Err(err).Msg("failed to set up grpcui handler")
		return
	}
	srv := &nethttp.Server{
		Addr:    s.cfg.UIAddress,
		Handler: handler,
	}
	s.log.Info().Str("addr", s.cfg.UIAddress).Msg("grpcui available")
	if err := srv.ListenAndServe(); err != nil && err != nethttp.ErrServerClosed {
		s.log.Error().Err(err).Msg("grpcui server stopped unexpectedly")
	}
}

// InitializeSchema - gRPC эндпоинт для инициализации схемы.
func (s *Server) InitializeSchema(ctx context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	if err := s.usecase.InitializeSchema(ctx); err != nil {
		return nil, status.Errorf(codes.Internal, "initialize schema: %v", err)
	}
	return &emptypb.Empty{}, nil
}

// CreateChat - обработка создания чата.
func (s *Server) CreateChat(ctx context.Context, req *chatv1.CreateChatRequest) (*chatv1.CreateChatResponse, error) {
	// Конвертируем метаданные.
	meta, err := app.FromProtoMetadata(req.GetMetadata())
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid metadata: %v", err)
	}
	chat, err := s.usecase.CreateChat(ctx, meta)
	if err != nil {
		return nil, grpcError(err)
	}
	return &chatv1.CreateChatResponse{Metadata: app.ToProtoMetadata(*chat)}, nil
}

// GetChat - получение метаданных чата.
func (s *Server) GetChat(ctx context.Context, req *chatv1.GetChatRequest) (*chatv1.GetChatResponse, error) {
	// Парсим тип чата.
	chatType, err := app.FromProtoChatType(req.GetChatType())
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid chat type: %v", err)
	}
	chat, err := s.usecase.GetChat(ctx, chatType, req.GetChatId())
	if err != nil {
		return nil, grpcError(err)
	}
	return &chatv1.GetChatResponse{Metadata: app.ToProtoMetadata(*chat)}, nil
}

// PostMessage - сохраняет сообщение и рассылает по вебсокетам.
func (s *Server) PostMessage(ctx context.Context, req *chatv1.PostMessageRequest) (*chatv1.PostMessageResponse, error) {
	// Конвертируем protobuf в домен.
	msg, err := app.FromProtoMessage(req.GetMessage())
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid message: %v", err)
	}
	stored, err := s.usecase.PostMessage(ctx, msg)
	if err != nil {
		return nil, grpcError(err)
	}
	if s.wsHub != nil {
		// Рассылка сообщения в вебсокет.
		s.wsHub.BroadcastJSON(wsadapter.ChatRoom(stored.ChatID), wsadapter.NewMessageEvent(*stored))
	}
	return &chatv1.PostMessageResponse{Message: app.ToProtoMessage(*stored)}, nil
}

// ListMessages - возвращает список сообщений с пагинацией.
func (s *Server) ListMessages(ctx context.Context, req *chatv1.ListMessagesRequest) (*chatv1.ListMessagesResponse, error) {
	// Парсим тип чата.
	chatType, err := app.FromProtoChatType(req.GetChatType())
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid chat type: %v", err)
	}
	msgs, next, err := s.usecase.ListMessages(ctx, chatType, req.GetChatId(), int(req.GetLimit()), req.GetPagingToken())
	if err != nil {
		return nil, grpcError(err)
	}
	out := make([]*chatv1.ChatMessage, 0, len(msgs))
	for _, m := range msgs {
		out = append(out, app.ToProtoMessage(m))
	}
	return &chatv1.ListMessagesResponse{Messages: out, NextPagingToken: next}, nil
}

// grpcError - сопоставление доменных ошибок с кодами gRPC.
func grpcError(err error) error {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, domain.ErrUnknownChatType):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, domain.ErrInvalidMessage):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}
