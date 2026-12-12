package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App Wails 后端：节点查询走真实 /node 接口（见 nodes.go），
// 延迟测速走 prefer.go 的真实 TCPing，带宽测速走 bwtest.go 的 frpc 隧道 + 本地回环。
type App struct {
	ctx         context.Context
	speedRun    int64 // 测速轮次 id，+1 即取消上一轮
	speedPaused int32
	bwBusy      int32       // 带宽测速占用标志：0 空闲 / 1 正在跑，防止重复进入
	preferRun   int64       // 延迟测速轮次 id，+1 即取消
	quitting    atomic.Bool // 已进入退出流程：OnBeforeClose 不再拦截

	// 登录态。authMu 保护下面这些字段，refreshMu 只用于串行化令牌续期，
	// 分开是为了避免「续期中又去读 token」时自锁。
	authMu       sync.Mutex
	refreshMu    sync.Mutex
	qzhuaUser    qzhuaUser
	qzhuaToken   string
	refreshToken string
	authExpiry   time.Time
	authRemember bool // 是否把登录态持久化（对应登录框的“保持登录状态”）
	oidc         qzhuaOIDCConfig
	oidcAt       time.Time
	chmlUser     *ChmlUser
	authCancel   context.CancelFunc

	// 带宽测速期间的活跃 frpc 进程/临时隧道，退出时兜底清理
	bwMu        sync.Mutex
	bwResources map[int]bwResource
	bwProgress  map[int]float64
	bwActive    int
	bwCompleted int
	bwFinished  chan struct{}
	// 本轮测速的取消句柄：取消/退出时打断在途的隧道 API 请求与 frpc 就绪等待
	bwCancel context.CancelFunc
	// 退出清理只做一次：QuitApp 与 OnShutdown 都会调 CleanupBandwidth，
	// 不做幂等就会白等两遍超时（3s + 3s）
	bwCleanupOnce sync.Once

	// 自动更新：状态机与下载暂存目录。updateBusy 防止检查/下载并发进入。
	updateMu     sync.Mutex
	updateState  UpdateState
	updateCancel context.CancelFunc
	updateStage  string
	updateBusy   atomic.Bool
}

// NewApp 创建 App 应用结构体
func NewApp() *App {
	// 默认记住登录：绝大多数用户不希望每次启动都重新授权。
	return &App{authRemember: true}
}

// startup 在应用启动时调用，保存 context 以便调用运行时方法。
// 配置必须在这里读出来：Alt+F4 / 任务栏关闭会直接走 OnBeforeClose，
// 那时前端还没机会把设置同步过来。
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.loadSettings()
}

// NodeItem 前端用的简化节点
type NodeItem struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Area   string `json:"area"`
	Group  string `json:"group"`
	Web    string `json:"web"`
	China  string `json:"china"`
	IP     string `json:"ip"`
	Udp    bool   `json:"udp"`
	Fangyu bool   `json:"fangyu"`
}

// GetNodes 拉取节点列表并按权限组过滤（group: all/user/vip）。
// force=true 表示用户主动点「刷新」，跳过 5 分钟缓存重新拉；否则优先复用缓存，
// 避免每次切到测速页都重新给 30 个节点各发一次 /nodeinfo。
func (a *App) GetNodes(group string, force bool) ([]NodeItem, error) {
	nodes, err := fetchNodes(force)
	if err != nil {
		return nil, err
	}
	filtered := FilterNodesByGroup(nodes, group)
	// 走 currentToken：令牌快过期时会先静默续期，否则这里拿不到节点 IP 又没有任何提示
	token := a.currentToken()
	ipByName := fetchNodeIPs(filtered, token, force)
	out := make([]NodeItem, 0, len(filtered))
	for _, n := range filtered {
		out = append(out, NodeItem{
			ID:     n.ID,
			Name:   n.Name,
			Area:   n.Area,
			Group:  n.NodeGroup,
			Web:    n.Web,
			China:  n.China,
			IP:     ipByName[n.Name],
			Udp:    bool(n.UDP),
			Fangyu: bool(n.Fangyu),
		})
	}
	return out, nil
}

// NodeStatItem 是「节点状态」视图用的扁平结构。
// 与 NodeItem 的区别在于它覆盖离线节点，并带上今日流量与负载。
type NodeStatItem struct {
	ID        int     `json:"id"`
	Name      string  `json:"name"`
	Group     string  `json:"group"`
	Online    bool    `json:"online"`
	Upload    int64   `json:"upload"`   // 今日上传，byte
	Download  int64   `json:"download"` // 今日下载，byte
	Bandwidth float64 `json:"bandwidth"`
	CPU       float64 `json:"cpu"`
	Conns     int     `json:"conns"`
	Clients   int     `json:"clients"`
	Tunnels   int     `json:"tunnels"`
}

// GetNodeStats 返回全量节点的实时状态，含离线节点。
// /node_stats 免 Token，所以未登录也能用——节点状态视图不依赖登录态。
func (a *App) GetNodeStats(force bool) ([]NodeStatItem, error) {
	stats, err := FetchNodeStats(force)
	if err != nil {
		return nil, err
	}
	out := make([]NodeStatItem, 0, len(stats))
	for _, s := range stats {
		out = append(out, NodeStatItem{
			ID:        s.ID,
			Name:      s.NodeName,
			Group:     s.NodeGroup,
			Online:    strings.EqualFold(strings.TrimSpace(s.State), "online"),
			Upload:    s.TotalTrafficOut,
			Download:  s.TotalTrafficIn,
			Bandwidth: float64(s.BandwidthUsagePercent),
			CPU:       float64(s.CPUUsage),
			Conns:     int(s.CurCounts),
			Clients:   int(s.ClientCounts),
			Tunnels:   int(s.TunnelCounts),
		})
	}
	return out, nil
}

// GetNodeUptime 返回单个节点最近 days 天的在线率记录（上限 90 天）。
func (a *App) GetNodeUptime(node string, days int) (NodeUptime, error) {
	return FetchNodeUptime(node, days)
}

// SpeedTick 推送给表盘的一帧实时速度
type SpeedTick struct {
	Up       float64 `json:"up"`
	Down     float64 `json:"down"`
	Progress float64 `json:"progress"`
	Elapsed  float64 `json:"elapsed"`
	Total    float64 `json:"total"`
	// 多节点串行测速时的上下文，前端用来显示“当前测速节点/第几个”
	NodeID    int    `json:"nodeId"`
	NodeName  string `json:"nodeName"`
	NodeIndex int    `json:"nodeIndex"`
	NodeCount int    `json:"nodeCount"`
	Phase     string `json:"phase"` // prepare / DN（下行）/ UP（上行）
}

// SpeedDone 单次测速汇总
type SpeedDone struct {
	UpAvg     float64 `json:"upAvg"`
	DownAvg   float64 `json:"downAvg"`
	UpPeak    float64 `json:"upPeak"`
	DownPeak  float64 `json:"downPeak"`
	Cancelled bool    `json:"cancelled"`
}

// SpeedNodeEvent 测速过程中单个节点的延迟结果
type SpeedNodeEvent struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Delay float64 `json:"delay"`
}

// SpeedNodeProgressEvent 当前正在测速节点的圆环进度（0~1）
type SpeedNodeProgressEvent struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Progress float64 `json:"progress"`
}

// CancelSpeedTest 取消当前带宽测速。
// 除了翻轮次 id，还要取消 ctx：否则 worker 若正卡在隧道 API 请求（HTTP 20s）
// 或 frpc 就绪等待（25s）里，要等到超时才会发现自己已经不该干活了。
func (a *App) CancelSpeedTest() {
	atomic.AddInt64(&a.speedRun, 1)
	atomic.StoreInt32(&a.speedPaused, 0)
	a.bwMu.Lock()
	cancel := a.bwCancel
	a.bwMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// PauseSpeedTest 暂停当前测速任务（不取消）
func (a *App) PauseSpeedTest() {
	atomic.StoreInt32(&a.speedPaused, 1)
}

// ResumeSpeedTest 恢复已暂停的测速任务
func (a *App) ResumeSpeedTest() {
	atomic.StoreInt32(&a.speedPaused, 0)
}

// SaveCSV 弹系统保存对话框并写入 CSV（content 前端拼好，含 UTF-8 BOM）
func (a *App) SaveCSV(content string) (string, error) {
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		DefaultFilename: "nodes.csv",
		Filters: []runtime.FileFilter{
			{DisplayName: "CSV 文件 (*.csv)", Pattern: "*.csv"},
		},
	})
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", nil
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return "", err
	}
	return path, nil
}

// SaveImage 弹系统保存对话框并写入 PNG（base64Data 为 dataURL 去掉前缀的 base64）
func (a *App) SaveImage(base64Data string) (string, error) {
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		DefaultFilename: "speedtest.png",
		Filters: []runtime.FileFilter{
			{DisplayName: "PNG 图片 (*.png)", Pattern: "*.png"},
		},
	})
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", nil
	}
	raw, err := base64.StdEncoding.DecodeString(base64Data)
	if err != nil {
		return "", fmt.Errorf("图片数据解码失败: %w", err)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		return "", err
	}
	return path, nil
}
