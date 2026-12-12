package main

import (
	"os"
	"testing"
)

// TestNodeStatsLive 联网验证 /node_stats 与 /node_uptime 的字段映射（默认跳过）。
// 这两个接口免 Token，是「节点状态」视图的数据源，字段名与方向错了会直接显示成错数据。
// 需要时：NODE_STATS_LIVE=1 go test -tags desktop,production -run TestNodeStatsLive -v .
func TestNodeStatsLive(t *testing.T) {
	if os.Getenv("NODE_STATS_LIVE") == "" {
		t.Skip("跳过联网测试，设置 NODE_STATS_LIVE=1 开启")
	}
	var a App
	stats, err := a.GetNodeStats(true)
	if err != nil {
		t.Fatalf("GetNodeStats 失败: %v", err)
	}
	if len(stats) == 0 {
		t.Fatal("节点状态为空")
	}

	var online, offline int
	for _, s := range stats {
		if s.ID == 0 || s.Name == "" {
			t.Fatalf("节点字段缺失: %+v", s)
		}
		if s.Online {
			online++
		} else {
			offline++
		}
	}
	t.Logf("节点 %d 个：在线 %d / 离线 %d", len(stats), online, offline)

	first := stats[0]
	t.Logf("样例 #%d %s group=%s online=%v 上传=%.2fGiB 下载=%.2fGiB 带宽=%.2f%% CPU=%.2f%% 连接=%d 隧道=%d",
		first.ID, first.Name, first.Group, first.Online,
		float64(first.Upload)/(1<<30), float64(first.Download)/(1<<30),
		first.Bandwidth, first.CPU, first.Conns, first.Tunnels)

	up, err := a.GetNodeUptime(first.Name, 7)
	if err != nil {
		t.Fatalf("GetNodeUptime 失败: %v", err)
	}
	if len(up.History) == 0 {
		t.Fatalf("%s 没有在线率记录", first.Name)
	}
	last := up.History[len(up.History)-1]
	t.Logf("在线率 %s：%d 天，最近 %s = %.2f%%", up.NodeName, len(up.History), last.RecordedAt, last.Uptime)
}
