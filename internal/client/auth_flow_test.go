package client

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"testing"

	"github.com/Susurrium/PkuHoleStudio/internal/config"
)

func TestDetectAuthChallenge(t *testing.T) {
	tests := []struct {
		message string
		want    AuthChallengeKind
	}{
		{"需要短信验证", AuthChallengeSMS},
		{"请完成令牌验证", AuthChallengeOTP},
		{"登录态不可用", AuthChallengeNone},
	}

	for _, tt := range tests {
		if got := DetectAuthChallenge(tt.message); got != tt.want {
			t.Fatalf("DetectAuthChallenge(%q) = %q, want %q", tt.message, got, tt.want)
		}
	}
}

func TestReloadSessionCookiesPicksUpAnotherFrontendLogin(t *testing.T) {
	config.SetRuntimeDataDir(t.TempDir())
	t.Cleanup(func() { config.SetRuntimeDataDir("") })
	webClient, err := NewClient("web-device")
	if err != nil {
		t.Fatal(err)
	}
	tuiClient, err := NewClient("tui-device")
	if err != nil {
		t.Fatal(err)
	}
	tuiClient.SetPkuToken("shared-session-token")
	if err := tuiClient.SaveCookies(); err != nil {
		t.Fatal(err)
	}
	if err := webClient.ReloadSessionCookies(); err != nil {
		t.Fatal(err)
	}
	if webClient.GetAuthorization() != "shared-session-token" {
		t.Fatalf("authorization = %q", webClient.GetAuthorization())
	}
}

func TestParseAuthAPIResponse(t *testing.T) {
	resp := &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(`{"success":true}`)),
	}
	if err := parseAuthAPIResponse(resp, "短信验证"); err != nil {
		t.Fatalf("parseAuthAPIResponse success: %v", err)
	}

	resp = &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(`{"success":false,"message":"验证码错误"}`)),
	}
	if err := parseAuthAPIResponse(resp, "短信验证"); err == nil || !strings.Contains(err.Error(), "验证码错误") {
		t.Fatalf("parseAuthAPIResponse error = %v, want message", err)
	}
}

type authRoundTripper struct {
	sendCalls    int
	tokenCalls   int
	messageCalls int
}

func (rt *authRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	body := `{"success":true}`
	switch {
	case strings.Contains(req.URL.String(), string(SEND_MESSAGE)):
		rt.sendCalls++
	case strings.Contains(req.URL.String(), string(LOGIN_BY_TOKEN)):
		rt.tokenCalls++
	case strings.Contains(req.URL.String(), string(LOGIN_BY_MESSAGE)):
		rt.messageCalls++
	}
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    req,
	}, nil
}

type bootstrapPasswordRoundTripper struct{}

func (rt *bootstrapPasswordRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	switch {
	case strings.Contains(req.URL.String(), string(UN_READ)):
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(`{"success":false,"message":"登录态不可用"}`)),
			Request:    req,
		}, nil
	case strings.Contains(req.URL.String(), string(OAUTH_LOGIN)):
		payload, err := json.Marshal(map[string]interface{}{"success": true})
		if err != nil {
			return nil, err
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(string(payload))),
			Request:    req,
		}, nil
	default:
		return nil, io.EOF
	}
}

type iaaaSMSRoundTripper struct {
	sendCalls    int
	modeCalls    int
	oauthCalls   int
	lastSMSCode  string
	authMode     string
	oauthMessage string
}

func (rt *iaaaSMSRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	body := `{"success":false,"message":"登录态不可用"}`
	switch {
	case strings.Contains(req.URL.String(), string(UN_READ)):
	case strings.Contains(req.URL.String(), string(IAAA_AUTH_MODE)):
		rt.modeCalls++
		mode := rt.authMode
		if mode == "" {
			mode = "SMS"
		}
		payload, err := json.Marshal(map[string]interface{}{"success": true, "isMobileAuthen": true, "authenMode": mode, "isBind": true})
		if err != nil {
			return nil, err
		}
		body = string(payload)
	case strings.Contains(req.URL.String(), string(IAAA_SEND_SMS)):
		rt.sendCalls++
		body = `{"success":true,"mobileMask":"138****0000"}`
	case strings.Contains(req.URL.String(), string(OAUTH_LOGIN)):
		rt.oauthCalls++
		if err := req.ParseForm(); err != nil {
			return nil, err
		}
		rt.lastSMSCode = req.Form.Get("smsCode")
		if rt.oauthMessage != "" {
			payload, err := json.Marshal(map[string]interface{}{"success": false, "errors": map[string]interface{}{"msg": rt.oauthMessage}})
			if err != nil {
				return nil, err
			}
			body = string(payload)
		} else if rt.lastSMSCode == "" {
			body = `{"success":false,"errors":{"msg":"请使用短信验证"}}`
		} else {
			body = `{"success":true,"token":"oauth-token"}`
		}
	default:
		return nil, io.EOF
	}
	return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
}

func newIAAASMSTestClient(t *testing.T, rt http.RoundTripper) *Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &Client{httpClient: &http.Client{Jar: jar, Transport: newIAAAPublicKeyTransport(t, rt)}, deviceUUID: "test-uuid"}
}

func newBootstrapTestClient(t *testing.T) *Client {
	t.Helper()
	return newIAAASMSTestClient(t, &bootstrapPasswordRoundTripper{})
}

type iaaaPublicKeyTransport struct {
	next         http.RoundTripper
	key          *rsa.PrivateKey
	body         string
	lastPassword string
}

func newIAAAPublicKeyTransport(t *testing.T, next http.RoundTripper) *iaaaPublicKeyTransport {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	publicDER, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	publicPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: publicDER})
	body, err := json.Marshal(map[string]interface{}{"success": true, "key": string(publicPEM), "version": "test-key"})
	if err != nil {
		t.Fatal(err)
	}
	return &iaaaPublicKeyTransport{next: next, key: key, body: string(body)}
}

func (rt *iaaaPublicKeyTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	switch req.URL.String() {
	case iaaaPublicKeyURL:
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(rt.body)), Request: req}, nil
	case string(OAUTH_LOGIN):
		if err := req.ParseForm(); err != nil {
			return nil, err
		}
		if req.Form.Get("keyVersion") != "test-key" {
			return nil, errors.New("IAAA login must send the fetched key version")
		}
		ciphertext, err := base64.StdEncoding.DecodeString(req.Form.Get("password"))
		if err != nil {
			return nil, err
		}
		plaintext, err := rsa.DecryptPKCS1v15(rand.Reader, rt.key, ciphertext)
		if err != nil {
			return nil, err
		}
		rt.lastPassword = string(plaintext)
	}
	return rt.next.RoundTrip(req)
}

func TestAuthSubmitHelpers(t *testing.T) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookiejar.New: %v", err)
	}
	rt := &authRoundTripper{}
	c := &Client{
		httpClient: &http.Client{Jar: jar, Transport: rt},
		deviceUUID: "test-uuid",
	}
	jar.SetCookies(&url.URL{Scheme: "https", Host: "treehole.pku.edu.cn"}, []*http.Cookie{{Name: "XSRF-TOKEN", Value: "xsrf-token"}})

	if err := c.SendSMSCode(); err != nil {
		t.Fatalf("SendSMSCode: %v", err)
	}
	if err := c.SubmitOTPCode("123456"); err != nil {
		t.Fatalf("SubmitOTPCode: %v", err)
	}
	if err := c.SubmitSMSCode("654321"); err != nil {
		t.Fatalf("SubmitSMSCode: %v", err)
	}
	if rt.sendCalls != 1 || rt.tokenCalls != 1 || rt.messageCalls != 1 {
		t.Fatalf("unexpected auth helper call counts: %+v", rt)
	}
}

func TestBootstrapSessionReportsUnknownFailureWhenOAuthReturnsNoToken(t *testing.T) {
	c := newBootstrapTestClient(t)

	result := c.BootstrapSessionWithPassword(&config.Config{Username: "testuser"}, "secret")

	if result.Challenge != AuthChallengeNone {
		t.Fatalf("challenge = %q, want none", result.Challenge)
	}
	if result.Status.FailureKind != SessionFailureLogin {
		t.Fatalf("failure kind = %q, want %q", result.Status.FailureKind, SessionFailureLogin)
	}
	if !strings.Contains(result.Status.Message, "OAuth 登录未返回 token") {
		t.Fatalf("message = %q, want oauth token error", result.Status.Message)
	}
}

func TestBootstrapSessionSendsIAAASMSWhenOAuthRequiresIt(t *testing.T) {
	rt := &iaaaSMSRoundTripper{}
	c := newIAAASMSTestClient(t, rt)
	result := c.BootstrapSessionWithPassword(&config.Config{Username: "1234567890"}, "secret")
	if result.Challenge != AuthChallengeSMS || result.ChallengeStage != AuthChallengeStageIAAA {
		t.Fatalf("challenge/stage = %q/%q", result.Challenge, result.ChallengeStage)
	}
	if rt.sendCalls != 1 || !strings.Contains(result.Status.Message, "138****0000") {
		t.Fatalf("send calls/message = %d/%q", rt.sendCalls, result.Status.Message)
	}
	if rt.modeCalls != 1 {
		t.Fatalf("auth mode calls = %d, want 1", rt.modeCalls)
	}
}

func TestBootstrapSessionUsesIAAAModeToDistinguishOTPFromSMS(t *testing.T) {
	rt := &iaaaSMSRoundTripper{authMode: "OTP"}
	c := newIAAASMSTestClient(t, rt)

	result := c.BootstrapSessionWithPassword(&config.Config{Username: "1234567890"}, "secret")

	if result.Challenge != AuthChallengeOTP || result.ChallengeStage != AuthChallengeStageIAAA {
		t.Fatalf("challenge/stage = %q/%q, want otp/iaaa", result.Challenge, result.ChallengeStage)
	}
	if rt.sendCalls != 0 {
		t.Fatalf("SMS send calls = %d, want 0 for OTP", rt.sendCalls)
	}
	if !strings.Contains(result.Status.Message, "北京大学") || !strings.Contains(result.Status.Message, "6 位动态口令") {
		t.Fatalf("message = %q, want explicit PKU App OTP guidance", result.Status.Message)
	}
}

func TestBootstrapSessionDoesNotHideExplicitPasswordFailureBehindOTP(t *testing.T) {
	rt := &iaaaSMSRoundTripper{authMode: "OTP", oauthMessage: "用户名或密码错误"}
	c := newIAAASMSTestClient(t, rt)

	result := c.BootstrapSessionWithPassword(&config.Config{Username: "1234567890"}, "wrong")

	if result.Challenge != AuthChallengePassword {
		t.Fatalf("challenge = %q, want password", result.Challenge)
	}
	if rt.modeCalls != 0 {
		t.Fatalf("auth mode calls = %d, want 0 for explicit credential failure", rt.modeCalls)
	}
}

func TestBootstrapSessionDoesNotTurnRegisteredSMSIntoLoginChallenge(t *testing.T) {
	for message, want := range map[string]AuthChallengeKind{"User ID or Password is NOT correct.": AuthChallengePassword, "Login was not completed": AuthChallengeNone} {
		t.Run(message, func(t *testing.T) {
			rt := &iaaaSMSRoundTripper{authMode: "SMS", oauthMessage: message}
			c := newIAAASMSTestClient(t, rt)
			result := c.BootstrapSessionWithPassword(&config.Config{Username: "testuser"}, "secret")
			if result.Challenge != want || rt.sendCalls != 0 {
				t.Fatalf("challenge=%q send calls=%d", result.Challenge, rt.sendCalls)
			}
		})
	}
}

func TestBootstrapSessionReportsUnrecognizedVerificationMode(t *testing.T) {
	rt := &iaaaSMSRoundTripper{authMode: "new-mode", oauthMessage: "Login was not completed"}
	c := newIAAASMSTestClient(t, rt)
	result := c.BootstrapSessionWithPassword(&config.Config{Username: "testuser"}, "secret")
	if result.Challenge != AuthChallengeNone || rt.sendCalls != 0 || !strings.Contains(result.Status.Message, "验证方式缺失或无法识别") {
		t.Fatalf("challenge=%q send calls=%d message=%q", result.Challenge, rt.sendCalls, result.Status.Message)
	}
}

func TestBootstrapSessionKeepsIAAAChallengeWhenCodeIsRejected(t *testing.T) {
	rt := &iaaaSMSRoundTripper{oauthMessage: "验证码错误"}
	c := newIAAASMSTestClient(t, rt)
	result := c.BootstrapSessionWithIAAAVerification(&config.Config{Username: "testuser"}, "secret", AuthChallengeSMS, "123456")
	if result.Challenge != AuthChallengeSMS || result.ChallengeStage != AuthChallengeStageIAAA || rt.sendCalls != 0 || rt.modeCalls != 0 {
		t.Fatalf("challenge=%q/%q sends=%d mode calls=%d", result.ChallengeStage, result.Challenge, rt.sendCalls, rt.modeCalls)
	}
}

func TestOAuthLoginWithVerificationSubmitsIAAASMSCode(t *testing.T) {
	rt := &iaaaSMSRoundTripper{}
	c := newIAAASMSTestClient(t, rt)
	result, err := c.OAuthLoginWithVerification("1234567890", "secret", "654321", "")
	if err != nil || result["token"] != "oauth-token" || rt.lastSMSCode != "654321" {
		t.Fatalf("result/error/code = %+v/%v/%q", result, err, rt.lastSMSCode)
	}
	if got := c.httpClient.Transport.(*iaaaPublicKeyTransport).lastPassword; got != "secret" {
		t.Fatal("IAAA password did not decrypt to the input")
	}
}

func TestOAuthLoginDoesNotSendPasswordWithoutAUsablePublicKey(t *testing.T) {
	rt := &iaaaSMSRoundTripper{}
	c := newIAAASMSTestClient(t, rt)
	transport := c.httpClient.Transport.(*iaaaPublicKeyTransport)
	transport.body = `{"success":true,"key":"invalid","version":"test-key"}`
	_, err := c.OAuthLoginWithVerification("student", "test-password", "", "")
	if err == nil || rt.oauthCalls != 0 {
		t.Fatalf("err=%v login requests=%d", err, rt.oauthCalls)
	}
}

func TestOAuthFailureMessageUsesNestedIAAAReason(t *testing.T) {
	message := oauthFailureMessage(map[string]interface{}{
		"success": false,
		"errors":  map[string]interface{}{"msg": "用户名或密码错误"},
	})
	if message != "用户名或密码错误" {
		t.Fatalf("message = %q", message)
	}
}

func TestBootstrapSessionWithPasswordRequestsUsernameChallengeWhenUsernameMissing(t *testing.T) {
	c := newBootstrapTestClient(t)

	result := c.BootstrapSessionWithPassword(&config.Config{}, "secret")

	if result.Challenge != AuthChallengeUsername {
		t.Fatalf("challenge = %q, want %q", result.Challenge, AuthChallengeUsername)
	}
	if !strings.Contains(result.Status.Message, "未配置用户名") {
		t.Fatalf("message = %q, want missing username", result.Status.Message)
	}
}

func TestBootstrapSessionWithPasswordRequestsPasswordChallengeWhenPasswordMissing(t *testing.T) {
	c := newBootstrapTestClient(t)

	result := c.BootstrapSessionWithPassword(&config.Config{Username: "testuser"}, "")

	if result.Challenge != AuthChallengePassword {
		t.Fatalf("challenge = %q, want %q", result.Challenge, AuthChallengePassword)
	}
	if !strings.Contains(result.Status.Message, "未配置密码") {
		t.Fatalf("message = %q, want missing password", result.Status.Message)
	}
}

func TestBootstrapSessionRequestsUsernameChallengeWhenOnlyPasswordConfigured(t *testing.T) {
	c := newBootstrapTestClient(t)

	result := c.BootstrapSession(&config.Config{Password: "secret"})

	if result.Challenge != AuthChallengeUsername {
		t.Fatalf("challenge = %q, want %q", result.Challenge, AuthChallengeUsername)
	}
}

func TestBootstrapSessionRequestsPasswordChallengeWhenOnlyUsernameConfigured(t *testing.T) {
	c := newBootstrapTestClient(t)

	result := c.BootstrapSession(&config.Config{Username: "testuser"})

	if result.Challenge != AuthChallengePassword {
		t.Fatalf("challenge = %q, want %q", result.Challenge, AuthChallengePassword)
	}
}

func TestBootstrapSessionSkipsProbeWhenCredentialsArePartial(t *testing.T) {
	c := newBootstrapTestClient(t)

	result := c.BootstrapSession(&config.Config{Password: "secret"})

	if result.Challenge != AuthChallengeUsername {
		t.Fatalf("challenge = %q, want %q", result.Challenge, AuthChallengeUsername)
	}
	if result.Status.Message != "未配置用户名，请输入账号后重试" {
		t.Fatalf("message = %q", result.Status.Message)
	}
}
