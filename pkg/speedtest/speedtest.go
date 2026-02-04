package speedtest

import (
	"context"
	"fmt"
	"time"

	"github.com/showwin/speedtest-go/speedtest"

	"homescout/pkg/output"
)

func Run(ctx context.Context) (*output.SpeedtestResult, error) {
	client := speedtest.New()
	user, err := speedtest.FetchUserInfo()
	if err != nil {
		return nil, fmt.Errorf("fetch user info: %w", err)
	}
	servers, err := client.FetchServers(user)
	if err != nil {
		return nil, fmt.Errorf("fetch servers: %w", err)
	}

	targets, err := servers.FindServer([]int{})
	if err != nil {
		return nil, fmt.Errorf("find server: %w", err)
	}
	if len(targets) == 0 {
		return nil, fmt.Errorf("no speedtest servers found")
	}

	server := targets[0]
	if err := server.PingTestContext(ctx); err != nil {
		return nil, fmt.Errorf("ping test: %w", err)
	}
	if err := server.DownloadTestContext(ctx); err != nil {
		return nil, fmt.Errorf("download test: %w", err)
	}
	if err := server.UploadTestContext(ctx, false); err != nil {
		return nil, fmt.Errorf("upload test: %w", err)
	}

	result := &output.SpeedtestResult{
		Timestamp:    time.Now().UTC(),
		Server:       fmt.Sprintf("%s, %s (%s)", server.Name, server.Country, server.Sponsor),
		ServerID:     server.ID,
		LatencyMS:    server.Latency.Seconds() * 1000,
		JitterMS:     server.Jitter.Seconds() * 1000,
		DownloadMbps: server.DLSpeed,
		UploadMbps:   server.ULSpeed,
	}

	return result, nil
}
