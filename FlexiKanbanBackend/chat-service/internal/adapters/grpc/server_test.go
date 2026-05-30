package grpc 
 
import ( 
    "errors" 
    "testing" 
 
    "github.com/flexi-kanban/chat-service/internal/domain" 
    "google.golang.org/grpc/codes" 
    "google.golang.org/grpc/status" 
) 
 
func TestGrpcErrorMapping(t *testing.T) { 
    if status.Code(grpcError(domain.ErrNotFound)) != codes.NotFound { t.Fatal("expected not found code") } 
    if status.Code(grpcError(domain.ErrUnknownChatType)) != codes.InvalidArgument { t.Fatal("expected invalid argument code") } 
    if status.Code(grpcError(domain.ErrInvalidMessage)) != codes.InvalidArgument { t.Fatal("expected invalid argument code") } 
    if status.Code(grpcError(errors.New("boom"))) != codes.Internal { t.Fatal("expected internal code") } 
} 
 
func TestNewServerDefaults(t *testing.T) { 
    srv := NewServer(Config{}, nil, nil, nil) 
    if srv == nil { t.Fatal("expected server instance") } 
    if srv.cfg.Address != ":9095" { t.Fatal("expected default grpc address") } 
}
