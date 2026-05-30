package usersync

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/flexi-kanban/chat-service/internal/ports"
	syncpb "github.com/flexi-kanban/chat-service/internal/usersync/pb"
	ggrpc "google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// GRPCClient wraps user-service sync RPC.
type GRPCClient struct {
	conn    *ggrpc.ClientConn
	client  syncpb.UserSyncServiceClient
	timeout time.Duration
}

// NewGRPCClient builds a client for user-service user sync.
func NewGRPCClient(cfg GRPCConfig) (*GRPCClient, error) {
	target := strings.TrimSpace(cfg.Target)
	if target == "" {
		target = "user-service:9093"
	}
	timeout := cfg.RequestTimeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}

	dialCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	conn, err := ggrpc.DialContext(
		dialCtx,
		target,
		ggrpc.WithTransportCredentials(insecure.NewCredentials()),
		ggrpc.WithBlock(),
	)
	if err != nil {
		return nil, fmt.Errorf("dial user-service grpc %q: %w", target, err)
	}

	return &GRPCClient{
		conn:    conn,
		client:  syncpb.NewUserSyncServiceClient(conn),
		timeout: timeout,
	}, nil
}

// SyncOnce fetches user snapshots and writes them into the local repository.
func (c *GRPCClient) SyncOnce(ctx context.Context, repo ports.UserProfileRepository, fullSync bool, lastSyncTimestamp string) (string, int, error) {
	if c == nil || c.client == nil {
		return "", 0, fmt.Errorf("user sync grpc client is not initialized")
	}
	if repo == nil {
		return "", 0, fmt.Errorf("user profile repository is not initialized")
	}

	reqCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	resp, err := c.client.SyncUsers(reqCtx, &syncpb.UserSyncRequest{
		FullSync:          fullSync,
		LastSyncTimestamp: strings.TrimSpace(lastSyncTimestamp),
	})
	if err != nil {
		return "", 0, fmt.Errorf("sync users grpc call: %w", err)
	}

	upserted := 0
	for _, pbUser := range resp.GetUsers() {
		profile, convErr := convertUser(pbUser)
		if convErr != nil {
			return strings.TrimSpace(resp.GetSyncTimestamp()), upserted, convErr
		}
		if err := repo.UpsertUserProfile(reqCtx, profile); err != nil {
			return strings.TrimSpace(resp.GetSyncTimestamp()), upserted, fmt.Errorf("upsert synced user %s: %w", profile.UserID, err)
		}
		upserted++
	}

	return strings.TrimSpace(resp.GetSyncTimestamp()), upserted, nil
}

// Close closes underlying gRPC connection.
func (c *GRPCClient) Close() error {
	if c == nil || c.conn == nil {
		return nil
	}
	return c.conn.Close()
}
