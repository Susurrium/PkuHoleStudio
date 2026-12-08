package client

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/Susurrium/PkuHoleStudio/internal/config"

	"github.com/pquerna/otp/totp"
)

type AuthChallengeKind string
type AuthChallengeStage string

const (
	AuthChallengeNone          AuthChallengeKind  = ""
	AuthChallengeUsername      AuthChallengeKind  = "username"
	AuthChallengePassword      AuthChallengeKind  = "password"
	AuthChallengeSMS           AuthChallengeKind  = "sms"
	AuthChallengeOTP           AuthChallengeKind  = "otp"
	AuthChallengeStageIAAA     AuthChallengeStage = "iaaa"
	AuthChallengeStageTreehole AuthChallengeStage = "treehole"
)

type AuthBootstrapResult struct {
	Status          SessionStatus
	Challenge       AuthChallengeKind
	ChallengeStage  AuthChallengeStage
	ChallengeReason string
	LoginAttempted  bool
}

func DetectAuthChallenge(message string) AuthChallengeKind {
	message = strings.ToLower(message)
	switch {
	case strings.Contains(message, "短信验证"), strings.Contains(message, "sms verification"):
		return AuthChallengeSMS
	case strings.Contains(message, "令牌验证"), strings.Contains(message, "手机令牌"), strings.Contains(message, "动态口令"), strings.Contains(message, "token verification"):
		return AuthChallengeOTP
	default:
		return AuthChallengeNone
	}
}

func (c *Client) BootstrapSession(cfg *config.Config) AuthBootstrapResult {
	if cfg != nil && cfg.HasAnyPasswordLoginInput() && !cfg.HasPasswordLogin() {
		return c.BootstrapSessionWithPassword(cfg, cfg.Password)
	}
	result := c.finalizeAuthStatus()
	if result.Status.CanReadOnline {
		return result
	}
	if cfg == nil || !cfg.HasAnyPasswordLoginInput() {
		return result
	}
	return c.BootstrapSessionWithPassword(cfg, cfg.Password)
}

func (c *Client) BootstrapSessionWithPassword(cfg *config.Config, password string) AuthBootstrapResult {
	if cfg == nil || strings.TrimSpace(cfg.Username) == "" {
		return AuthBootstrapResult{
			Status: SessionStatus{
				HasSession:  c.GetAuthorization() != "",
				FailureKind: SessionFailureLogin,
				Message:     "未配置用户名，请输入账号后重试",
			},
			Challenge:       AuthChallengeUsername,
			ChallengeReason: "未配置用户名，请输入账号后重试",
		}
	}
	if strings.TrimSpace(password) == "" {
		return AuthBootstrapResult{
			Status: SessionStatus{
				HasSession:  c.GetAuthorization() != "",
				FailureKind: SessionFailureLogin,
				Message:     "未配置密码，请输入密码后重试",
			},
			Challenge:       AuthChallengePassword,
			ChallengeReason: "未配置密码，请输入密码后重试",
		}
	}
	return c.bootstrapSessionWithPassword(cfg, password)
}

func (c *Client) bootstrapSessionWithPassword(cfg *config.Config, password string) AuthBootstrapResult {
	return c.bootstrapSessionWithIAAAVerification(cfg, password, "", "")
}

func (c *Client) BootstrapSessionWithIAAAVerification(cfg *config.Config, password string, kind AuthChallengeKind, code string) AuthBootstrapResult {
	if cfg == nil || strings.TrimSpace(cfg.Username) == "" || strings.TrimSpace(password) == "" {
		return c.BootstrapSessionWithPassword(cfg, password)
	}
	smsCode, otpCode := "", ""
	if kind == AuthChallengeSMS {
		smsCode = strings.TrimSpace(code)
	} else if kind == AuthChallengeOTP {
		otpCode = strings.TrimSpace(code)
	}
	return c.bootstrapSessionWithIAAAVerification(cfg, password, smsCode, otpCode)
}

func (c *Client) bootstrapSessionWithIAAAVerification(cfg *config.Config, password, smsCode, otpCode string) AuthBootstrapResult {
	result := c.finalizeAuthStatus()
	result.LoginAttempted = true
	oauthResult, err := c.OAuthLoginWithVerification(cfg.Username, password, smsCode, otpCode)
	if err != nil {
		result.Status.FailureKind = ClassifySessionError(err)
		result.Status.Message = err.Error()
		result.Challenge = AuthChallengeNone
		result.ChallengeReason = ""
		return result
	}

	token, ok := oauthResult["token"].(string)
	if !ok || token == "" {
		result.Status.FailureKind = SessionFailureLogin
		result.Status.Message = oauthFailureMessage(oauthResult)
		result.Challenge = DetectAuthChallenge(result.Status.Message)
		credentialFailure := result.Challenge == AuthChallengeNone && isExplicitIAAACredentialFailure(result.Status.Message)
		lookup := "未查询"
		if result.Challenge == AuthChallengeNone && !credentialFailure {
			switch {
			case smsCode != "":
				result.Challenge = AuthChallengeSMS
			case otpCode != "":
				result.Challenge = AuthChallengeOTP
			}
		}
		if smsCode == "" && otpCode == "" && !credentialFailure {
			mode, modeErr := c.lookupIAAAVerificationMode(cfg.Username)
			// 账号已开通某种验证方式时，仍需要本次登录明确要求验证。
			if modeErr != nil {
				lookup = modeErr.Error()
				if result.Challenge == AuthChallengeNone {
					result.Status.Message += "（" + lookup + "）"
				}
			} else {
				lookup = "无手机验证方式"
				if mode != AuthChallengeNone {
					lookup = string(mode)
					if result.Challenge != AuthChallengeNone {
						if mode != result.Challenge && mode == AuthChallengeOTP {
							result.Status.Message = "统一身份认证要求手机令牌验证；请打开“北京大学”App，在“我的 → 手机令牌”中获取当前 6 位动态口令"
						}
						result.Challenge = mode
					}
				}
			}
		}
		fields := make([]string, 0)
		for _, field := range []string{"success", "code", "errorCode", "message", "msg", "error_description", "error", "errors", "isMobileAuthen", "authenMode", "token"} {
			if value, present := oauthResult[field]; present {
				fields = append(fields, fmt.Sprintf("%s:%T", field, value))
			}
		}
		slog.Info("IAAA login response without token", "http_status", http.StatusOK, "json_fields", fields,
			"verification", result.Challenge, "verification_lookup", lookup, "credential_failure", credentialFailure)
		if credentialFailure {
			result.Challenge = AuthChallengePassword
		} else if result.Challenge != AuthChallengeNone {
			result.ChallengeStage = AuthChallengeStageIAAA
		}
		if result.Challenge == AuthChallengeSMS && smsCode == "" {
			mask, sendErr := c.SendIAAASMSCode(cfg.Username)
			if sendErr != nil {
				result.Status.Message = "需要短信验证，但验证码发送失败: " + sendErr.Error()
			} else if mask != "" {
				result.Status.Message = "短信验证码已发送至 " + mask
			} else {
				result.Status.Message = "短信验证码已发送，请检查 IAAA 绑定手机号"
			}
		}
		if result.Challenge != AuthChallengeNone {
			result.ChallengeReason = result.Status.Message
		}
		return result
	}

	if err := c.SSOLogin(token); err != nil {
		result.Status.FailureKind = ClassifySessionError(err)
		result.Status.Message = err.Error()
		result.Challenge = AuthChallengeNone
		result.ChallengeReason = ""
		return result
	}

	result = c.finalizeAuthStatus()
	result.LoginAttempted = true
	if result.Status.CanReadOnline || result.Challenge != AuthChallengeOTP || cfg == nil || !cfg.HasTOTPSecret() {
		return result
	}

	code, err := totp.GenerateCode(cfg.SecretKey, time.Now())
	if err != nil {
		result.Status.FailureKind = SessionFailureLogin
		result.Status.Message = err.Error()
		result.Challenge = AuthChallengeOTP
		result.ChallengeReason = result.Status.Message
		return result
	}

	submit := c.ContinueAuthChallenge(AuthChallengeOTP, code)
	submit.LoginAttempted = true
	return submit
}

func isExplicitIAAACredentialFailure(message string) bool {
	message = strings.ToLower(message)
	for _, marker := range []string{"用户名", "密码", "未激活", "不存在", "冻结", "锁定", "图形验证码", "user id or password", "invalid credentials"} {
		if strings.Contains(message, marker) {
			return true
		}
	}
	return false
}

func oauthFailureMessage(result map[string]interface{}) string {
	for _, key := range []string{"message", "msg", "error_description"} {
		if message := authMessageValue(result[key]); message != "" {
			return message
		}
	}
	for _, key := range []string{"errors", "error"} {
		if message := authMessageValue(result[key]); message != "" {
			return message
		}
	}
	return "OAuth 登录未返回 token，IAAA 未提供明确的认证结果"
}

func authMessageValue(value interface{}) string {
	switch current := value.(type) {
	case string:
		return strings.TrimSpace(current)
	case map[string]interface{}:
		for _, key := range []string{"message", "msg", "error_description", "error", "errors"} {
			if message := authMessageValue(current[key]); message != "" {
				return message
			}
		}
	case []interface{}:
		for _, item := range current {
			if message := authMessageValue(item); message != "" {
				return message
			}
		}
	}
	return ""
}

func (c *Client) ContinueAuthChallenge(kind AuthChallengeKind, code string) AuthBootstrapResult {
	var err error
	switch kind {
	case AuthChallengeSMS:
		err = c.SubmitSMSCode(code)
	case AuthChallengeOTP:
		err = c.SubmitOTPCode(code)
	default:
		err = fmt.Errorf("unsupported auth challenge: %s", kind)
	}
	if err != nil {
		return AuthBootstrapResult{
			Status: SessionStatus{
				HasSession:  c.GetAuthorization() != "",
				FailureKind: ClassifySessionError(err),
				Message:     err.Error(),
			},
			Challenge:       kind,
			ChallengeStage:  AuthChallengeStageTreehole,
			ChallengeReason: err.Error(),
		}
	}
	return c.finalizeAuthStatus()
}

func (c *Client) SendSMSCode() error {
	resp, err := c.SendMessage()
	if err != nil {
		return err
	}
	return parseAuthAPIResponse(resp, "发送短信验证码")
}

func (c *Client) SubmitSMSCode(code string) error {
	resp, err := c.LoginByMessage(code)
	if err != nil {
		return err
	}
	return parseAuthAPIResponse(resp, "短信验证")
}

func (c *Client) SubmitOTPCode(code string) error {
	resp, err := c.LoginByToken(code)
	if err != nil {
		return err
	}
	return parseAuthAPIResponse(resp, "令牌验证")
}

func (c *Client) finalizeAuthStatus() AuthBootstrapResult {
	status := c.ProbeSession()
	challenge := DetectAuthChallenge(status.Message)
	stage := AuthChallengeStage("")
	if challenge != AuthChallengeNone {
		stage = AuthChallengeStageTreehole
	}
	if status.CanReadOnline {
		_ = c.SaveCookies()
	}
	return AuthBootstrapResult{
		Status:          status,
		Challenge:       challenge,
		ChallengeStage:  stage,
		ChallengeReason: status.Message,
	}
}

func parseAuthAPIResponse(resp *http.Response, action string) error {
	if resp == nil {
		return fmt.Errorf("%s失败: 空响应", action)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s失败: HTTP %d", action, resp.StatusCode)
	}

	var payload map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return fmt.Errorf("%s失败: %w", action, err)
	}

	if success, ok := payload["success"].(bool); ok && success {
		return nil
	}
	if code, ok := payload["code"].(float64); ok && int(code) == 20000 {
		return nil
	}
	if message, ok := payload["message"].(string); ok && message != "" {
		return fmt.Errorf("%s失败: %s", action, message)
	}
	return fmt.Errorf("%s失败", action)
}
