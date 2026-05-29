package anytype

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"

	pb "github.com/dariy/anytype-tui/gen/pb"
	svc "github.com/dariy/anytype-tui/gen/service"
)

// Client wraps the gRPC connection and ClientCommands stub, injecting the
// session token into every outbound call via a unary interceptor.
type Client struct {
	conn        *grpc.ClientConn
	stub        svc.ClientCommandsClient
	mu          sync.RWMutex
	token       string
	TechSpaceID string    // set after AccountSelect; used by GetSpaces
	ready       chan struct{} // closed once token is set
}

// New dials addr with a 5-second timeout and returns a ready Client.
func New(addr string) (*Client, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	c := &Client{ready: make(chan struct{})}

	conn, err := grpc.DialContext(ctx, addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
		grpc.WithUnaryInterceptor(c.tokenInterceptor),
	)
	if err != nil {
		return nil, fmt.Errorf("grpc dial %s: %w", addr, err)
	}

	c.conn = conn
	c.stub = svc.NewClientCommandsClient(conn)
	return c, nil
}

// SetToken stores the session token and unblocks any calls waiting on Ready().
func (c *Client) SetToken(t string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.token = t
	// close once; subsequent SetToken calls are no-ops on the channel
	select {
	case <-c.ready:
	default:
		close(c.ready)
	}
}

// Ready returns a channel that is closed once a session token has been set.
func (c *Client) Ready() <-chan struct{} {
	return c.ready
}

// Stub returns the raw ClientCommands stub for callers that need direct access.
func (c *Client) Stub() svc.ClientCommandsClient {
	return c.stub
}

// Close shuts down the underlying gRPC connection.
func (c *Client) Close() error {
	return c.conn.Close()
}

func (c *Client) DownloadFile(ctx context.Context, objectID string) (string, error) {
	c.DebugLog(fmt.Sprintf("DownloadFile: %s", objectID))
	resp, err := c.stub.FileDownload(ctx, &pb.Rpc_File_Download_Request{
		ObjectId: objectID,
	})
	if err != nil {
		c.DebugLog(fmt.Sprintf("DownloadFile error: %v", err))
		return "", err
	}
	if resp.Error != nil && resp.Error.Code != pb.Rpc_File_Download_Response_Error_NULL {
		c.DebugLog(fmt.Sprintf("DownloadFile response error: %s", resp.Error.Description))
		return "", fmt.Errorf("FileDownload: %s", resp.Error.Description)
	}
	c.DebugLog(fmt.Sprintf("DownloadFile success: %s -> %s", objectID, resp.LocalPath))
	return resp.LocalPath, nil
}

// tokenInterceptor injects the session token as gRPC metadata on every unary call.
func (c *Client) tokenInterceptor(
	ctx context.Context,
	method string,
	req, reply any,
	cc *grpc.ClientConn,
	invoker grpc.UnaryInvoker,
	opts ...grpc.CallOption,
) error {
	c.mu.RLock()
	tok := c.token
	c.mu.RUnlock()

	if tok != "" {
		ctx = metadata.AppendToOutgoingContext(ctx, "token", tok)
	}
	return invoker(ctx, method, req, reply, cc, opts...)
}

func (c *Client) DebugLog(msg string) {
	f, err := os.OpenFile("debug_output.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "[%s] %s\n", time.Now().Format("15:04:05"), msg)
}
