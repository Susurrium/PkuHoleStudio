package client

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const iaaaPublicKeyURL = "https://iaaa.pku.edu.cn/iaaa/getPublicKey.do"

func (c *Client) encryptIAAAPassword(password string) (string, string, error) {
	response, err := c.httpClient.Get(iaaaPublicKeyURL)
	if err != nil {
		return "", "", fmt.Errorf("获取 IAAA 登录公钥: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("获取 IAAA 登录公钥失败: HTTP %d", response.StatusCode)
	}
	var payload struct {
		Success bool   `json:"success"`
		Key     string `json:"key"`
		Version string `json:"version"`
	}
	const maxKeyResponseBytes = 32 << 10
	body, err := io.ReadAll(io.LimitReader(response.Body, maxKeyResponseBytes+1))
	if err != nil || len(body) > maxKeyResponseBytes || json.Unmarshal(body, &payload) != nil {
		return "", "", errors.New("IAAA 登录公钥响应无法解析")
	}
	block, trailing := pem.Decode([]byte(payload.Key))
	if !payload.Success || strings.TrimSpace(payload.Version) == "" || block == nil || block.Type != "PUBLIC KEY" || strings.TrimSpace(string(trailing)) != "" {
		return "", "", errors.New("IAAA 登录公钥或密钥版本缺失或格式错误")
	}
	parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
	key, ok := parsed.(*rsa.PublicKey)
	if err != nil || !ok {
		return "", "", errors.New("IAAA 登录公钥不是有效的 RSA 公钥")
	}
	// IAAA 官方表单使用 JSEncrypt 生成 RSA PKCS#1 v1.5 密文。
	ciphertext, err := rsa.EncryptPKCS1v15(rand.Reader, key, []byte(password))
	if err != nil {
		return "", "", fmt.Errorf("加密 IAAA 登录密码: %w", err)
	}
	return base64.StdEncoding.EncodeToString(ciphertext), payload.Version, nil
}
