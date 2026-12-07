package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"sort"
	"sync"
	"time"

	"github.com/Susurrium/PkuHoleStudio/internal/models"
)

const engagementV2ScoreVersion = "engagement-v2"

type HotPost struct {
	ID                int32   `json:"id"`
	Text              string  `json:"text"`
	FollowNum         int     `json:"follownum"`
	PraiseNum         int     `json:"praise_num"`
	ReplyNum          int     `json:"reply"`
	Timestamp         int64   `json:"timestamp,omitempty"`
	Score             float64 `json:"score"`
	AvailabilityState string  `json:"availability_state,omitempty"`
}

type HotPostsResult struct {
	Items                []HotPost `json:"items"`
	Source               string    `json:"source"`
	WindowHours          int       `json:"window_hours"`
	UpdatedAt            int64     `json:"updated_at"`
	LatestTimestamp      int64     `json:"latest_timestamp,omitempty"`
	Stale                bool      `json:"stale"`
	Approximate          bool      `json:"approximate"`
	Message              string    `json:"message,omitempty"`
	GeneratedAt          string    `json:"generated_at,omitempty"`
	LastSuccessfulScanAt string    `json:"last_successful_scan_at,omitempty"`
	LatestPostAt         string    `json:"latest_post_at,omitempty"`
	ScoreVersion         string    `json:"score_version,omitempty"`
	CoverageDegraded     bool      `json:"coverage_degraded"`
	LastScanFinishedAt   string    `json:"last_scan_finished_at,omitempty"`
	LastScanError        string    `json:"last_scan_error,omitempty"`
	StaleReasons         []string  `json:"stale_reasons,omitempty"`
}

type ObserverHotSource interface {
	HotPosts(context.Context, int, time.Duration) (HotPostsResult, error)
}

type RecentLivePostSource interface {
	RecentLivePosts(context.Context, int) ([]models.Post, error)
}

type DashboardService struct {
	observer ObserverHotSource
	cacheMu  sync.RWMutex
	cache    HotPostsResult
	recent   RecentLivePostSource
	now      func() time.Time
}

func NewDashboardService(observer ...ObserverHotSource) *DashboardService {
	service := &DashboardService{now: time.Now}
	if len(observer) > 0 {
		service.observer = observer[0]
	}
	return service
}

func (s *DashboardService) SetRecentLiveSource(source RecentLivePostSource) {
	if s != nil {
		s.recent = source
	}
}

func (s *DashboardService) HotPosts(ctx context.Context, limit int, window time.Duration) (HotPostsResult, error) {
	if s == nil || s.observer == nil {
		return HotPostsResult{}, errors.New("dashboard service is not configured")
	}
	if limit <= 0 || limit > 20 {
		limit = 5
	}
	if window <= 0 {
		window = 24 * time.Hour
	}
	remote, remoteErr := s.observer.HotPosts(ctx, 20, window)
	now := s.now()
	if remoteErr == nil {
		prepared, usable := prepareObserverHot(remote, now, window, limit)
		if usable && !prepared.CoverageDegraded {
			s.cacheMu.Lock()
			previousAt, _ := time.Parse(time.RFC3339Nano, s.cache.LastSuccessfulScanAt)
			incomingAt, _ := time.Parse(time.RFC3339Nano, remote.LastSuccessfulScanAt)
			if !incomingAt.Before(previousAt) {
				s.cache = remote
				s.cache.Items = append([]HotPost(nil), remote.Items...)
			}
			s.cacheMu.Unlock()
		}
		if usable && (!prepared.CoverageDegraded || len(prepared.Items) > 0) {
			return prepared, nil
		}
	}
	// 覆盖失败的空结果不能替换此前仍在有效期内的完整结果。
	s.cacheMu.RLock()
	cached := s.cache
	s.cacheMu.RUnlock()
	if prepared, usable := prepareObserverHot(cached, now, window, limit); usable && len(prepared.Items) > 0 {
		prepared.Source = "observer_cache"
		prepared.Stale = true
		prepared.Message = "正在显示 Observer 缓存；完整扫描时间和原有有效期限保持不变。"
		if remoteErr != nil {
			prepared.Message = "Observer 连接失败，正在显示有效期限内的缓存。"
		} else if remote.CoverageDegraded {
			prepared.Message = "Observer 最近扫描覆盖异常，正在显示此前的缓存。"
			prepared.CoverageDegraded = true
			prepared.LastScanError = remote.LastScanError
			prepared.LastScanFinishedAt = remote.LastScanFinishedAt
			prepared.StaleReasons = slices.Clone(remote.StaleReasons)
		}
		return prepared, nil
	}
	if s.recent == nil {
		if remoteErr != nil {
			return HotPostsResult{}, remoteErr
		}
		return HotPostsResult{}, errors.New("Observer 热榜已超过有效期限或缺少有效扫描时间，在线近似热榜未配置")
	}
	recentContext, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	posts, err := s.recent.RecentLivePosts(recentContext, 100)
	if err != nil {
		if remoteErr != nil {
			return HotPostsResult{}, errors.Join(fmt.Errorf("Observer 热榜获取失败: %w", remoteErr), fmt.Errorf("在线近似热榜加载失败: %w", err))
		}
		return HotPostsResult{}, fmt.Errorf("在线近似热榜加载失败: %w", err)
	}
	return s.ApproximateFromRecent(posts, limit, window), nil
}

func prepareObserverHot(result HotPostsResult, now time.Time, window time.Duration, limit int) (HotPostsResult, bool) {
	scannedAt, err := time.Parse(time.RFC3339Nano, result.LastSuccessfulScanAt)
	if err != nil || scannedAt.After(now) || now.Sub(scannedAt) > 24*time.Hour {
		return result, false
	}
	originalCount := len(result.Items)
	result.Items = append([]HotPost{}, result.Items...)
	result.Items = slices.DeleteFunc(result.Items, func(item HotPost) bool {
		return item.Timestamp < now.Add(-window).Unix() || item.Timestamp > now.Unix()
	})
	if len(result.Items) > limit {
		result.Items = result.Items[:limit]
	}
	age := now.Sub(scannedAt)
	result.UpdatedAt = now.Unix()
	result.Stale = result.Stale || age > 30*time.Minute || result.CoverageDegraded
	if age > 30*time.Minute {
		result.Message = "Observer 数据更新延迟，当前继续显示最近可用榜单；超过 24 小时后切换到在线近似热榜。"
	}
	if result.CoverageDegraded {
		result.Message = "Observer 最近扫描覆盖异常，当前显示的数据可能不完整。"
	}
	// 新鲜完整空榜具有明确语义；旧榜过滤为空时改用在线近似榜。
	return result, len(result.Items) > 0 || (originalCount == 0 && !result.Stale)
}

func (s *DashboardService) ApproximateFromRecent(posts []models.Post, limit int, window time.Duration) HotPostsResult {
	if limit <= 0 || limit > 20 {
		limit = 5
	}
	if window <= 0 {
		window = 24 * time.Hour
	}
	now := s.now()
	cutoff := now.Add(-window).Unix()
	items := make([]HotPost, 0, len(posts))
	for _, post := range posts {
		if post.Pid > 0 && int64(post.Timestamp) >= cutoff {
			items = append(items, HotPost{
				ID:        post.Pid,
				Text:      post.Text,
				FollowNum: int(post.Likenum),
				PraiseNum: int(post.PraiseNum),
				ReplyNum:  int(post.Reply),
				Timestamp: int64(post.Timestamp),
				Score:     engagementV2Score(post),
			})
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Score != items[j].Score {
			return items[i].Score > items[j].Score
		}
		if items[i].FollowNum != items[j].FollowNum {
			return items[i].FollowNum > items[j].FollowNum
		}
		if items[i].ReplyNum != items[j].ReplyNum {
			return items[i].ReplyNum > items[j].ReplyNum
		}
		if items[i].Timestamp != items[j].Timestamp {
			return items[i].Timestamp > items[j].Timestamp
		}
		return items[i].ID > items[j].ID
	})
	if len(items) > limit {
		items = items[:limit]
	}
	result := hotPostsResult(items, "live_recent", window, now)
	result.Approximate = true
	result.ScoreVersion = engagementV2ScoreVersion
	result.Message = "在线近似热榜：从在线时间线最新 100 条帖子中筛选最近时间窗口内的内容，按关注和评论活跃度排序。"
	return result
}

// engagementV2Score mirrors Observer's collection-first ranking. Likenum is
// the upstream collection/follow count; praise is deliberately excluded.
func engagementV2Score(post models.Post) float64 {
	follows := max(0, int(post.Likenum))
	replies := max(0, int(post.Reply))
	if replies == 0 {
		return float64(follows)
	}
	r := float64(replies)
	return float64(follows) + 3.6*math.Pow(r, 1.5)/(r+20)
}

func hotPostsResult(items []HotPost, source string, window time.Duration, now time.Time) HotPostsResult {
	if items == nil {
		items = []HotPost{}
	}
	latest := int64(0)
	for _, item := range items {
		if item.Timestamp > latest {
			latest = item.Timestamp
		}
	}
	result := HotPostsResult{
		Items:           items,
		Source:          source,
		WindowHours:     max(1, int(window.Round(time.Hour)/time.Hour)),
		UpdatedAt:       now.Unix(),
		LatestTimestamp: latest,
	}
	if latest > 0 && latest < now.Add(-window).Unix() {
		result.Stale = true
	}
	return result
}
