package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/Susurrium/PkuHoleStudio/internal/models"
)

func TestFlattenTagsSupportsTagNameChildren(t *testing.T) {
	data := []byte(`{
		"data": {
			"list": [
				{
					"id": 22,
					"tag_name": "课程学业",
					"children": [
						{"id": 1, "tag_name": "课程心得", "type_id": 22}
					]
				}
			]
		}
	}`)
	var envelope struct {
		Data struct {
			List interface{} `json:"list"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &envelope); err != nil {
		t.Fatalf("unmarshal tags.json: %v", err)
	}
	tags := flattenTags(envelope.Data.List, 0)
	if len(tags) == 0 {
		t.Fatal("flattenTags returned no tags")
	}
	foundCategory := false
	foundChild := false
	for _, tag := range tags {
		if tag.ID == 22 && tag.Name == "课程学业" {
			foundCategory = true
		}
		if tag.ID == 1 && tag.Label == "课程心得" && tag.ParentID == 22 {
			foundChild = true
		}
	}
	if !foundCategory {
		t.Fatal("did not find top-level category tag")
	}
	if !foundChild {
		t.Fatal("did not find child tag parsed from tag_name/type_id")
	}
}

func TestListPostsV3IncludesPIDQuery(t *testing.T) {
	capture := newV3CaptureClient(t, `{"code":20000,"data":{"list":[],"total":0}}`)

	_, _, err := capture.client.ListPostsV3(V3ListPostsParams{
		Page:          2,
		Limit:         15,
		CommentLimit:  3,
		CommentStream: 1,
		Pid:           8123,
		Keyword:       "course",
		Label:         2,
	})
	if err != nil {
		t.Fatalf("ListPostsV3: %v", err)
	}
	if capture.rt.last == nil {
		t.Fatal("expected request capture")
	}
	query := capture.rt.last.URL.Query()
	if got := query.Get("pid"); got != "8123" {
		t.Fatalf("pid query = %q, want %q", got, "8123")
	}
	if got := query.Get("keyword"); got != "course" {
		t.Fatalf("keyword query = %q, want %q", got, "course")
	}
	if got := query.Get("page"); got != "2" {
		t.Fatalf("page query = %q, want %q", got, "2")
	}
}

func TestListPostsV3ParsesNumericAndStringPinnedFlags(t *testing.T) {
	capture := newV3CaptureClient(t, `{"code":20000,"data":{"list":[
		{"pid":101,"is_top":"0"},{"pid":102,"is_top":"1"},
		{"pid":103,"is_top":0},{"pid":104,"is_top":1},
		{"pid":105,"is_top":null},{"pid":106}
	],"total":6}}`)
	posts, total, err := capture.client.ListPostsV3(V3ListPostsParams{})
	if err != nil {
		t.Fatal(err)
	}
	want := []bool{false, true, false, true, false, false}
	if len(posts) != len(want) || total != len(want) {
		t.Fatalf("posts/total = %d/%d, want %d", len(posts), total, len(want))
	}
	for i, pinned := range want {
		if bool(posts[i].IsTop) != pinned {
			t.Errorf("post %d is_top = %v, want %v", posts[i].Pid, posts[i].IsTop, pinned)
		}
	}
}

func TestPostDetailV3ParsesStringPinnedFlag(t *testing.T) {
	withComments := newV3CaptureClient(t, `{"code":20000,"data":{"hole":{"pid":101,"is_top":"1"},"list":[],"total":0}}`)
	post, _, _, err := withComments.client.GetPostOne(101, 1)
	if err != nil || post == nil || !bool(post.IsTop) {
		t.Fatalf("GetPostOne: post=%+v, err=%v", post, err)
	}
	withoutComments := newV3CaptureClient(t, `{"code":20000,"data":{"pid":101,"is_top":"0"}}`)
	post, err = withoutComments.client.GetPostGet(101)
	if err != nil || post == nil || bool(post.IsTop) {
		t.Fatalf("GetPostGet: post=%+v, err=%v", post, err)
	}
}

func TestListPostsV3RejectsInvalidPinnedFlag(t *testing.T) {
	for _, value := range []string{`"unknown"`, `"1.5"`, `true`} {
		t.Run(value, func(t *testing.T) {
			capture := newV3CaptureClient(t, `{"code":20000,"data":{"list":[{"pid":101,"is_top":`+value+`}],"total":1}}`)
			_, _, err := capture.client.ListPostsV3(V3ListPostsParams{})
			if err == nil || !strings.Contains(err.Error(), "is_top") {
				t.Fatalf("ListPostsV3 = %v, want an is_top decoding error", err)
			}
		})
	}
}

func TestListNotificationsV3ParsesInteractiveMessages(t *testing.T) {
	capture := newV3CaptureClient(t, `{"code":20000,"data":{"list":[{"id":796701,"pid":8133228,"contents":"new reply","is_read":0,"created_at":"2026-04-08 15:27:19"}],"total":1}}`)

	items, total, err := capture.client.ListNotificationsV3(models.NotificationTypeInteractive, 2, 10)
	if err != nil {
		t.Fatalf("ListNotificationsV3: %v", err)
	}
	if capture.rt.last.URL.Path != "/chapi/api/v3/message/index" {
		t.Fatalf("path = %q", capture.rt.last.URL.Path)
	}
	query := capture.rt.last.URL.Query()
	if query.Get("message_type") != "int_msg" || query.Get("page") != "2" || query.Get("limit") != "10" {
		t.Fatalf("unexpected query: %s", capture.rt.last.URL.RawQuery)
	}
	if total != 1 || len(items) != 1 {
		t.Fatalf("total/items = %d/%d", total, len(items))
	}
	if items[0].Content != "new reply" || items[0].Read {
		t.Fatalf("notification = %+v", items[0])
	}
}

func TestListNotificationsV3ParsesSystemMessages(t *testing.T) {
	capture := newV3CaptureClient(t, `{"code":20000,"data":{"list":[{"id":1312510,"title":"notice","content":"system content","timestamp":1773559550,"hasread":1,"pid":"8080378"}],"total":1}}`)

	items, _, err := capture.client.ListNotificationsV3(models.NotificationTypeSystem, 1, 20)
	if err != nil {
		t.Fatalf("ListNotificationsV3: %v", err)
	}
	if len(items) != 1 || items[0].Title != "notice" || items[0].Content != "system content" || !items[0].Read {
		t.Fatalf("notification = %+v", items)
	}
}

func TestSetNotificationReadV3PostsID(t *testing.T) {
	capture := newV3CaptureClient(t, `{"code":20000,"data":"设置已读成功","success":true}`)

	if err := capture.client.SetNotificationReadV3(1555871); err != nil {
		t.Fatalf("SetNotificationReadV3: %v", err)
	}
	if capture.rt.last.URL.Path != "/chapi/api/v3/message/setIntMsgReadByID" {
		t.Fatalf("path = %q", capture.rt.last.URL.Path)
	}
	assertJSONField(t, capture.rt.body, "id", float64(1555871))
}

func TestSetAllNotificationsReadV3PostsType(t *testing.T) {
	capture := newV3CaptureClient(t, `{"code":20000,"data":"设置全部已读成功","success":true}`)

	if err := capture.client.SetAllNotificationsReadV3(models.NotificationTypeSystem); err != nil {
		t.Fatalf("SetAllNotificationsReadV3: %v", err)
	}
	if capture.rt.last.URL.Path != "/chapi/api/v3/message/set_read" {
		t.Fatalf("path = %q", capture.rt.last.URL.Path)
	}
	assertJSONField(t, capture.rt.body, "message_type", "sys_msg")
}

func TestListPostsV3IncludesIsFollowQuery(t *testing.T) {
	capture := newV3CaptureClient(t, `{"code":20000,"data":{"list":[],"total":0}}`)
	isFollow := true

	_, _, err := capture.client.ListPostsV3(V3ListPostsParams{
		Page:     1,
		Limit:    20,
		IsFollow: &isFollow,
	})
	if err != nil {
		t.Fatalf("ListPostsV3: %v", err)
	}
	if capture.rt.last == nil {
		t.Fatal("expected request capture")
	}
	if got := capture.rt.last.URL.Query().Get("is_follow"); got != "1" {
		t.Fatalf("is_follow query = %q, want %q", got, "1")
	}
}

func TestCreateCommentV3WithQuoteSerializesCommentID(t *testing.T) {
	capture := newV3CaptureClient(t, `{"code":20000,"data":{"cid":1,"pid":99,"text":"ok","timestamp":1}}`)
	quoteID := int32(456)

	if _, err := capture.client.CreateCommentV3WithQuote(99, "hello", &quoteID); err != nil {
		t.Fatalf("CreateCommentV3WithQuote: %v", err)
	}
	assertJSONField(t, capture.rt.body, "pid", float64(99))
	assertJSONField(t, capture.rt.body, "text", "hello")
	assertJSONField(t, capture.rt.body, "comment_id", "456")
}

func TestCreateCommentV3WithoutQuoteOmitsCommentID(t *testing.T) {
	capture := newV3CaptureClient(t, `{"code":20000,"data":{"cid":1,"pid":99,"text":"ok","timestamp":1}}`)

	if _, err := capture.client.CreateCommentV3WithQuote(99, "hello", nil); err != nil {
		t.Fatalf("CreateCommentV3WithQuote: %v", err)
	}

	var payload map[string]any
	if err := json.Unmarshal(capture.rt.body.Bytes(), &payload); err != nil {
		t.Fatalf("json.Unmarshal request body: %v", err)
	}
	if _, ok := payload["comment_id"]; ok {
		t.Fatalf("comment_id should be omitted when quote is nil: %+v", payload)
	}
}

func TestCreatePostV3SerializesImagePayload(t *testing.T) {
	capture := newV3CaptureClient(t, `{"code":20000,"data":{"pid":1,"text":"ok","timestamp":1}}`)

	if _, err := capture.client.CreatePostV3(CreatePostPayload{Type: "image", Text: "hello", MediaIDs: "35802,35803"}); err != nil {
		t.Fatalf("CreatePostV3: %v", err)
	}
	assertJSONField(t, capture.rt.body, "type", "image")
	assertJSONField(t, capture.rt.body, "text", "hello")
	assertJSONField(t, capture.rt.body, "media_ids", "35802,35803")
}

func TestCreatePostV3AcceptsNumericDataID(t *testing.T) {
	capture := newV3CaptureClient(t, `{"code":20000,"data":8403669}`)

	post, err := capture.client.CreatePostV3(CreatePostPayload{Type: "image", Text: "hello", MediaIDs: "35802,35803"})
	if err != nil {
		t.Fatalf("CreatePostV3: %v", err)
	}
	if post.Pid != 8403669 || post.Text != "hello" || post.Type != "image" || post.MediaIds != "35802,35803" {
		t.Fatalf("post = %+v", post)
	}
}

func TestCreatePostV3PreservesRemoteHTTPError(t *testing.T) {
	capture := newV3CaptureClient(t, `{"code":40003,"message":"登录状态已失效"}`)
	capture.rt.status = http.StatusUnauthorized

	_, err := capture.client.CreatePostV3(CreatePostPayload{Text: "hello"})
	var remoteError *RemoteAPIError
	if !errors.As(err, &remoteError) {
		t.Fatalf("CreatePostV3 error = %T %v, want RemoteAPIError", err, err)
	}
	if remoteError.HTTPStatus != http.StatusUnauthorized || remoteError.Code != "40003" || remoteError.Message != "登录状态已失效" || remoteError.Endpoint != "/chapi/api/v3/hole/post" {
		t.Fatalf("remote error = %+v", remoteError)
	}
}

func TestCreatePostV3PreservesRemoteBusinessError(t *testing.T) {
	capture := newV3CaptureClient(t, `{"code":42201,"message":"正文不符合发布要求"}`)

	_, err := capture.client.CreatePostV3(CreatePostPayload{Text: "hello"})
	var remoteError *RemoteAPIError
	if !errors.As(err, &remoteError) || remoteError.HTTPStatus != http.StatusOK || remoteError.Code != "42201" || remoteError.Message != "正文不符合发布要求" {
		t.Fatalf("remote error = %+v, raw=%v", remoteError, err)
	}
}

func TestCreatePostV3ContextHonorsCancellation(t *testing.T) {
	capture := newV3CaptureClient(t, `{"code":20000,"data":{"pid":1}}`)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := capture.client.CreatePostV3Context(ctx, CreatePostPayload{Text: "hello"})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("CreatePostV3Context error = %v, want context.Canceled", err)
	}
}

func TestHasWriteCredentialsDoesNotProbeRemote(t *testing.T) {
	capture := newV3CaptureClient(t, `{"code":20000}`)
	capture.client.authorization = "pku-token"

	if !capture.client.HasWriteCredentials() {
		t.Fatal("HasWriteCredentials() = false, want true")
	}
	if capture.rt.last != nil {
		t.Fatalf("HasWriteCredentials unexpectedly made request: %s", capture.rt.last.URL)
	}
}

func TestCreateCommentV3SerializesMediaIDs(t *testing.T) {
	capture := newV3CaptureClient(t, `{"code":20000,"data":{"cid":1,"pid":99,"text":"ok","timestamp":1}}`)

	if _, err := capture.client.CreateCommentV3(CreateCommentPayload{PID: 99, Text: "hello", MediaIDs: "35802,35803"}); err != nil {
		t.Fatalf("CreateCommentV3: %v", err)
	}
	assertJSONField(t, capture.rt.body, "pid", float64(99))
	assertJSONField(t, capture.rt.body, "text", "hello")
	assertJSONField(t, capture.rt.body, "media_ids", "35802,35803")
}

func TestCreateCommentV3AcceptsNumericDataID(t *testing.T) {
	capture := newV3CaptureClient(t, `{"code":20000,"data":38680599}`)

	comment, err := capture.client.CreateCommentV3(CreateCommentPayload{PID: 8403669, Text: "hello", MediaIDs: "35803"})
	if err != nil {
		t.Fatalf("CreateCommentV3: %v", err)
	}
	if comment.Cid != 38680599 || comment.Pid != 8403669 || comment.Text != "hello" || comment.MediaIds != "35803" {
		t.Fatalf("comment = %+v", comment)
	}
}

func TestUploadImageV3SendsOfficialMultipartDataField(t *testing.T) {
	capture := newV3CaptureClient(t, `{"code":20000,"data":{"id":35803,"url":"x.jpg"}}`)
	file, err := os.CreateTemp(t.TempDir(), "upload-*.jpg")
	if err != nil {
		t.Fatalf("CreateTemp: %v", err)
	}
	if _, err := file.WriteString("image-bytes"); err != nil {
		t.Fatalf("write temp image: %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("close temp image: %v", err)
	}

	id, err := capture.client.UploadImageV3(file.Name())
	if err != nil {
		t.Fatalf("UploadImageV3: %v", err)
	}
	if id != "35803" {
		t.Fatalf("media id = %q, want 35803", id)
	}
	if capture.rt.last.URL.Path != "/chapi/api/v3/media/uploadImage" {
		t.Fatalf("upload path = %q", capture.rt.last.URL.Path)
	}
	mediaType, params, err := mime.ParseMediaType(capture.rt.last.Header.Get("Content-Type"))
	if err != nil {
		t.Fatalf("ParseMediaType: %v", err)
	}
	if mediaType != "multipart/form-data" {
		t.Fatalf("content type = %q, want multipart/form-data", mediaType)
	}
	reader := multipart.NewReader(bytes.NewReader(capture.rt.body.Bytes()), params["boundary"])
	part, err := reader.NextPart()
	if err != nil {
		t.Fatalf("NextPart: %v", err)
	}
	if part.FormName() != "data" {
		t.Fatalf("form name = %q, want data", part.FormName())
	}
	if part.FileName() == "" {
		t.Fatal("file name should be set")
	}
	if got := part.Header.Get("Content-Type"); got != "image/jpeg" {
		t.Fatalf("part content type = %q, want image/jpeg", got)
	}
	data, err := io.ReadAll(part)
	if err != nil {
		t.Fatalf("ReadAll part: %v", err)
	}
	if string(data) != "image-bytes" {
		t.Fatalf("uploaded bytes = %q", string(data))
	}
}

func TestGetCourseTableV2CleansCourseNames(t *testing.T) {
	capture := newV3CaptureClient(t, `{"code":20000,"data":{"course":[{"timeNum":"第一节","mon":{"courseName":"<font><b>量子力学(主)<br>上课信息：1-15周<br>考试信息：x</b></font>","parity":"","sty":""},"tue":{"courseName":"","parity":"","sty":""},"wed":{"courseName":"","parity":"","sty":""},"thu":{"courseName":"","parity":"","sty":""},"fri":{"courseName":"","parity":"","sty":""},"sat":{"courseName":"","parity":"","sty":""},"sun":{"courseName":"","parity":"","sty":""}}]}}`)

	rows, err := capture.client.GetCourseTableV2()
	if err != nil {
		t.Fatalf("GetCourseTableV2: %v", err)
	}
	if capture.rt.last.URL.Path != "/chapi/api/getCoursetable_v2" {
		t.Fatalf("course table path = %q", capture.rt.last.URL.Path)
	}
	if len(rows) != 1 || rows[0].TimeNum != "1" || rows[0].Mon.CourseName != "量子力学(主)" {
		t.Fatalf("rows = %+v", rows)
	}
}

func TestGetCourseScoresV2ParsesSummaryAndCourses(t *testing.T) {
	capture := newV3CaptureClient(t, `{"code":20000,"data":{"score":{"cjxx":[{"xndxqpx":"2025-261","kcmc":"统计力学","xf":"3","xqcj":"96","kclbmc":"专业必修"}],"gpaHM":{"gpa":"3.892","zxf":"93.0","xxxf":"93","xkms":"36"},"gpa":{"gpa":"3.892","xxxf":"93"}},"gpa":{"data":[{"xndxq":"25-26-1","gpa":"3.925"}]}}}`)

	summary, err := capture.client.GetCourseScoresV2()
	if err != nil {
		t.Fatalf("GetCourseScoresV2: %v", err)
	}
	if capture.rt.last.URL.Path != "/chapi/api/course/score_v2" {
		t.Fatalf("score path = %q", capture.rt.last.URL.Path)
	}
	if summary.GPA != "3.892" || summary.TotalCredit != "93.0" || len(summary.Scores) != 1 || summary.Scores[0].Name != "统计力学" {
		t.Fatalf("summary = %+v", summary)
	}
	if len(summary.GPATerms) != 1 || summary.GPATerms[0].GPA != "3.925" {
		t.Fatalf("gpa terms = %+v", summary.GPATerms)
	}
}

type v3CaptureClient struct {
	client *Client
	rt     *jsonCaptureRoundTripper
}

type jsonCaptureRoundTripper struct {
	last   *http.Request
	body   bytes.Buffer
	resp   string
	status int
}

func (rt *jsonCaptureRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	rt.last = req.Clone(req.Context())
	rt.body.Reset()
	if req.Body != nil {
		defer req.Body.Close()
		if _, err := rt.body.ReadFrom(req.Body); err != nil {
			return nil, err
		}
	}
	status := rt.status
	if status == 0 {
		status = http.StatusOK
	}
	return &http.Response{
		StatusCode: status,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(rt.resp)),
		Request:    req,
	}, nil
}

func newV3CaptureClient(t *testing.T, response string) v3CaptureClient {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookiejar.New: %v", err)
	}
	rt := &jsonCaptureRoundTripper{resp: response}
	client := &Client{
		httpClient: &http.Client{Jar: jar, Transport: rt},
		deviceUUID: "test-uuid",
	}
	jar.SetCookies(&url.URL{Scheme: "https", Host: "treehole.pku.edu.cn"}, []*http.Cookie{{Name: "XSRF-TOKEN", Value: "xsrf-token"}})
	return v3CaptureClient{client: client, rt: rt}
}

func assertJSONField(t *testing.T, body bytes.Buffer, key string, want any) {
	t.Helper()
	var payload map[string]any
	if err := json.Unmarshal(body.Bytes(), &payload); err != nil {
		t.Fatalf("json.Unmarshal request body: %v", err)
	}
	if got := payload[key]; got != want {
		t.Fatalf("%s = %#v, want %#v (payload=%+v)", key, got, want, payload)
	}
}
