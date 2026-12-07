package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Susurrium/PkuHoleStudio/internal/models"
)

type recentHotCounter struct {
	calls int
	err   error
	posts []models.Post
}

func (r *recentHotCounter) RecentLivePosts(context.Context, int) ([]models.Post, error) {
	r.calls++
	return r.posts, r.err
}

func TestHotPolicyAgeBoundaries(t *testing.T) {
	now := time.Date(2026, 10, 21, 14, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name   string
		age    time.Duration
		source string
		stale  bool
	}{
		{"thirty minutes", 30 * time.Minute, "observer", false},
		{"over thirty minutes", 30*time.Minute + time.Nanosecond, "observer", true},
		{"twenty four hours", 24 * time.Hour, "observer", true},
		{"over twenty four hours", 24*time.Hour + time.Nanosecond, "live_recent", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			observer := &dashboardObserverStub{result: HotPostsResult{Source: "observer", LastSuccessfulScanAt: now.Add(-tc.age).Format(time.RFC3339Nano), Items: []HotPost{{ID: 1, Timestamp: now.Add(-time.Hour).Unix()}}}}
			recent := &recentHotCounter{posts: []models.Post{{Pid: 2, Timestamp: int32(now.Add(-time.Minute).Unix())}}}
			s := NewDashboardService(observer)
			s.now = func() time.Time { return now }
			s.SetRecentLiveSource(recent)
			result, err := s.HotPosts(context.Background(), 10, 24*time.Hour)
			if err != nil || result.Source != tc.source || result.Stale != tc.stale {
				t.Fatalf("result=%+v error=%v", result, err)
			}
			if tc.source == "observer" && recent.calls != 0 {
				t.Fatal("Observer 结果仍有效时不应请求近似榜")
			}
		})
	}
}

func TestHotCacheKeepsScanTimeAndSurvivesCoverageFailure(t *testing.T) {
	now := time.Date(2026, 10, 21, 14, 0, 0, 0, time.UTC)
	stamp := now.Add(-time.Hour).Format(time.RFC3339Nano)
	observer := &dashboardObserverStub{result: HotPostsResult{Source: "observer", LastSuccessfulScanAt: stamp, Items: []HotPost{{ID: 1, Timestamp: now.Add(-time.Hour).Unix()}}}}
	recent := &recentHotCounter{}
	s := NewDashboardService(observer)
	s.now = func() time.Time { return now }
	s.SetRecentLiveSource(recent)
	if _, err := s.HotPosts(context.Background(), 10, 24*time.Hour); err != nil {
		t.Fatal(err)
	}
	observer.result.CoverageDegraded = true
	observer.result.Items = nil
	observer.result.LastScanError = "duplicate_ordinary"
	result, err := s.HotPosts(context.Background(), 10, 24*time.Hour)
	if err != nil || result.Source != "observer_cache" || result.LastSuccessfulScanAt != stamp || !result.CoverageDegraded {
		t.Fatalf("%+v %v", result, err)
	}
	observer.err = errors.New("offline")
	result, err = s.HotPosts(context.Background(), 10, 24*time.Hour)
	if err != nil || result.Source != "observer_cache" || recent.calls != 0 || result.LastSuccessfulScanAt != stamp {
		t.Fatalf("%+v %v", result, err)
	}
	now = now.Add(24 * time.Hour)
	result, err = s.HotPosts(context.Background(), 10, 24*time.Hour)
	if err != nil || result.Source != "live_recent" || recent.calls != 1 {
		t.Fatalf("%+v %v", result, err)
	}
}

func TestHotPolicyEmptyUnknownAndApproximationFailure(t *testing.T) {
	now := time.Date(2026, 10, 21, 14, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name, stamp string
		items       []HotPost
		source      string
	}{
		{"fresh empty", now.Format(time.RFC3339Nano), nil, "observer"},
		{"missing scan time", "", []HotPost{{ID: 1, Timestamp: now.Unix()}}, "live_recent"},
		{"old posts", now.Add(-time.Hour).Format(time.RFC3339Nano), []HotPost{{ID: 1, Timestamp: now.Add(-25 * time.Hour).Unix()}}, "live_recent"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := &dashboardObserverStub{result: HotPostsResult{Source: "observer", LastSuccessfulScanAt: tc.stamp, Items: tc.items}}
			s := NewDashboardService(o)
			s.now = func() time.Time { return now }
			r := &recentHotCounter{}
			s.SetRecentLiveSource(r)
			got, err := s.HotPosts(context.Background(), 10, 24*time.Hour)
			if err != nil || got.Source != tc.source {
				t.Fatalf("%+v %v", got, err)
			}
		})
	}
	s := NewDashboardService(&dashboardObserverStub{err: errors.New("offline")})
	s.SetRecentLiveSource(&recentHotCounter{err: errors.New("timeline offline")})
	if _, err := s.HotPosts(context.Background(), 10, 24*time.Hour); err == nil || !strings.Contains(err.Error(), "timeline offline") {
		t.Fatalf("必须返回真实失败：%v", err)
	}
}

func TestHotAgeUsesResponseTime(t *testing.T) {
	now := time.Date(2026, 10, 21, 14, 0, 0, 0, time.UTC)
	o := &dashboardObserverStub{result: HotPostsResult{Source: "observer", LastSuccessfulScanAt: now.Add(time.Second).Format(time.RFC3339Nano), Items: []HotPost{{ID: 1, Timestamp: now.Unix()}}}}
	o.beforeReturn = func() { now = now.Add(2 * time.Second) }
	s := NewDashboardService(o)
	s.now = func() time.Time { return now }
	result, err := s.HotPosts(context.Background(), 10, 24*time.Hour)
	if err != nil || result.Source != "observer" {
		t.Fatalf("%+v %v", result, err)
	}
	o.beforeReturn = nil
	o.result.LastSuccessfulScanAt = now.Add(-24*time.Hour + time.Second).Format(time.RFC3339Nano)
	s = NewDashboardService(o)
	s.now = func() time.Time { return now }
	if _, err := s.HotPosts(context.Background(), 10, 24*time.Hour); err != nil {
		t.Fatal(err)
	}
	o.err = errors.New("offline")
	o.beforeReturn = func() { now = now.Add(2 * time.Second) }
	r := &recentHotCounter{}
	s.SetRecentLiveSource(r)
	result, err = s.HotPosts(context.Background(), 10, 24*time.Hour)
	if err != nil || result.Source != "live_recent" {
		t.Fatalf("请求期间跨越24小时后不能显示缓存：%+v %v", result, err)
	}
}
