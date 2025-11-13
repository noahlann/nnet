package integration

import (
	"encoding/json"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/noahlann/nnet/pkg/nnet"
	routerpkg "github.com/noahlann/nnet/pkg/router"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestRouteString 测试字符串路由
func TestRouteString(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()

	cfg := &nnet.Config{
		Addr: fmt.Sprintf("tcp://127.0.0.1:%d", port),
	}

	ts := StartTestServerWithRoutes(t, cfg, func(srv nnet.Server) {
		srv.Router().RegisterString("string", func(ctx nnet.Context) error {
			return ctx.Response().WriteBytes([]byte("string route\n"))
		})
	})
	defer CleanupTestServer(t, ts)

	client := NewTestClient(t, ts.Addr, nil)
	defer CleanupTestClient(t, client)

	ConnectTestClient(t, client)
	time.Sleep(100 * time.Millisecond)

	resp := RequestWithTimeout(t, client, []byte("string"), 3*time.Second)
	assert.Contains(t, string(resp), "string route", "String route should work")
}

// TestRouteCustom 测试自定义路由
func TestRouteCustom(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()

	cfg := &nnet.Config{
		Addr: fmt.Sprintf("tcp://127.0.0.1:%d", port),
		Codec: &nnet.CodecConfig{
			DefaultCodec: "json",
		},
	}

	ts := StartTestServerWithRoutes(t, cfg, func(srv nnet.Server) {
		srv.Router().RegisterCustom(
			func(input routerpkg.MatchInput, ctx nnet.Context) bool {
				// 自定义匹配逻辑：检查数据是否以 "custom:" 开头
				return len(input.Raw) > 7 && string(input.Raw[:7]) == "custom:"
			},
			func(ctx nnet.Context) error {
				return ctx.Response().Write(map[string]any{
					"route": "custom",
					"status": "ok",
				})
			},
		)
	})
	defer CleanupTestServer(t, ts)

	client := NewTestClient(t, ts.Addr, nil)
	defer CleanupTestClient(t, client)

	ConnectTestClient(t, client)
	time.Sleep(100 * time.Millisecond)

	resp := RequestWithTimeout(t, client, []byte("custom:test"), 3*time.Second)
	t.Logf("Response: %q", string(resp))

	var result map[string]any
	err = json.Unmarshal(resp, &result)
	assert.NoError(t, err, "Response should be valid JSON")
	assert.Equal(t, "custom", result["route"], "Route should be custom")
	assert.Equal(t, "ok", result["status"], "Status should be ok")
}

// TestRoutePriority 测试路由优先级
func TestRoutePriority(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()

	cfg := &nnet.Config{
		Addr: fmt.Sprintf("tcp://127.0.0.1:%d", port),
	}

	ts := StartTestServerWithRoutes(t, cfg, func(srv nnet.Server) {
		// 注册多个路由，测试优先级
		srv.Router().RegisterString("test", func(ctx nnet.Context) error {
			return ctx.Response().WriteBytes([]byte("exact match\n"))
		})

		srv.Router().RegisterString("test*", func(ctx nnet.Context) error {
			return ctx.Response().WriteBytes([]byte("prefix match\n"))
		})
	})
	defer CleanupTestServer(t, ts)

	client := NewTestClient(t, ts.Addr, nil)
	defer CleanupTestClient(t, client)

	ConnectTestClient(t, client)
	time.Sleep(100 * time.Millisecond)

	// 精确匹配应该优先
	resp := RequestWithTimeout(t, client, []byte("test"), 3*time.Second)
	assert.Contains(t, string(resp), "exact match", "Exact match should have priority")
}

