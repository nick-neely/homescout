package speedtest

import (
	"context"
	"fmt"

	speedtest "github.com/showwin/speedtest-go/speedtest"
)

type Result struct {
	Latency  float64 `json:"latency_ms"`
	Jitter   float64 `json:"jitter_ms"`
	Download float64 `json:"download_bps"`
	Upload   float64 `json:"upload_bps"`
	Server   string  `json:"server"`
}

func Run(ctx context.Context) (Result, error) {
	_ = ctx
	user, err := speedtest.FetchUserInfo()
	if err != nil {
		return Result{}, fmt.Errorf("fetch user info: %w", err)
	}
	serverList, err := speedtest.FetchServers(user)
	if err != nil {
		return Result{}, fmt.Errorf("fetch servers: %w", err)
	}
	servers, err := serverList.FindServer([]int{})
	if err != nil {
		return Result{}, fmt.Errorf("find server: %w", err)
	}
	if len(servers) == 0 {
		return Result{}, fmt.Errorf("no servers found")
	}
	server := servers[0]
	server.PingTest(nil)
	server.DownloadTest()
	server.UploadTest()

	return Result{
		Latency:  server.Latency.Seconds() * 1000,
		Jitter:   server.Jitter.Seconds() * 1000,
		Download: server.DLSpeed,
		Upload:   server.ULSpeed,
		Server:   server.Name,
	}, nil
}
