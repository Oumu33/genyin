package auth

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"go.uber.org/zap"
)

// IflowAuthConfig 阿里 iFlow 认证配置
type IflowAuthConfig struct {
	Endpoint    string        `json:"endpoint"`
	AppID       string        `json:"app_id"`
	AppSecret   string        `json:"app_secret"`
	Timeout     time.Duration `json:"timeout"`
}

// OAuth2Config OAuth2 配置
type OAuth2Config struct {
	Endpoint    string `json:"endpoint"`
	ClientID    string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	RedirectURI string `json:"redirect_uri"`
	Scopes      string `json:"scopes"`
}

type IflowAuthManager struct {
	cfg        *IflowAuthConfig
	oauth2Cfg  *OAuth2Config
	client     *http.Client
	jwtMgr     *JWTManager
}

func NewIflowAuthManager(cfg *IflowAuthConfig, oauth2Cfg *OAuth2Config, jwtMgr *JWTManager) *IflowAuthManager {
	return &IflowAuthManager{
		cfg:        cfg,
		oauth2Cfg:  oauth2Cfg,
		client:     &http.Client{Timeout: cfg.Timeout},
		jwtMgr:     jwtMgr,
	}
}

// IflowTokenRequest 阿里 iFlow token 请求
type IflowTokenRequest struct {
	AppID     string `json:"app_id"`
	AppSecret string `json:"app_secret"`
}

// IflowTokenResponse 阿里 iFlow token 响应
type IflowTokenResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		Token     string `json:"token"`
		ExpiresIn int64  `json:"expires_in"`
	} `json:"data"`
}

// AuthenticateWithIflow 使用阿里 iFlow 认证
func (iam *IflowAuthManager) AuthenticateWithIflow(appID, appSecret string) (*IflowTokenResponse, error) {
	reqBody := IflowTokenRequest{
		AppID:     appID,
		AppSecret: appSecret,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", iam.cfg.Endpoint+"/auth/token", bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := iam.client.Do(req)
	if err != nil {
		zap.L().Error("Failed to authenticate with iflow", zap.Error(err))
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result IflowTokenResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	if result.Code != 0 {
		return nil, fmt.Errorf("iflow auth failed: %s", result.Message)
	}

	return &result, nil
}

// ValidateIflowToken 验证阿里 iFlow token
func (iam *IflowAuthManager) ValidateIflowToken(token string) (bool, error) {
	req, err := http.NewRequest("GET", iam.cfg.Endpoint+"/auth/validate", nil)
	if err != nil {
		return false, err
	}

	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := iam.client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK, nil
}

// ExchangeToken 将阿里 iFlow token 换成本地 JWT token
func (iam *IflowAuthManager) ExchangeToken(iflowToken string, userID, username, role string) (string, error) {
	// 验证 iFlow token
	valid, err := iam.ValidateIflowToken(iflowToken)
	if err != nil || !valid {
		return "", fmt.Errorf("invalid iflow token")
	}

	// 生成本地 JWT token
	return iam.jwtMgr.Generate(userID, username, role)
}

// OAuth2TokenRequest OAuth2 token 请求
type OAuth2TokenRequest struct {
	GrantType    string `json:"grant_type"`
	Code         string `json:"code"`
	RedirectURI  string `json:"redirect_uri"`
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
}

// OAuth2TokenResponse OAuth2 token 响应
type OAuth2TokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
}

// OAuth2UserInfo OAuth2 用户信息
type OAuth2UserInfo struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Role     string `json:"role"`
}

// GenerateState 生成随机 state 用于防止 CSRF 攻击
func (iam *IflowAuthManager) GenerateState() (string, error) {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// GetOAuth2AuthURL 获取 OAuth2 授权 URL
func (iam *IflowAuthManager) GetOAuth2AuthURL(state string) string {
	params := url.Values{}
	params.Set("response_type", "code")
	params.Set("client_id", iam.oauth2Cfg.ClientID)
	params.Set("redirect_uri", iam.oauth2Cfg.RedirectURI)
	params.Set("scope", iam.oauth2Cfg.Scopes)
	params.Set("state", state)

	return fmt.Sprintf("%s/oauth2/authorize?%s", iam.oauth2Cfg.Endpoint, params.Encode())
}

// ExchangeCodeForToken 使用授权码换取访问令牌
func (iam *IflowAuthManager) ExchangeCodeForToken(code string) (*OAuth2TokenResponse, error) {
	reqBody := OAuth2TokenRequest{
		GrantType:    "authorization_code",
		Code:         code,
		RedirectURI:  iam.oauth2Cfg.RedirectURI,
		ClientID:     iam.oauth2Cfg.ClientID,
		ClientSecret: iam.oauth2Cfg.ClientSecret,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", iam.oauth2Cfg.Endpoint+"/oauth2/token", bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := iam.client.Do(req)
	if err != nil {
		zap.L().Error("Failed to exchange code for token", zap.Error(err))
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token exchange failed: %s", string(body))
	}

	var result OAuth2TokenResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetUserInfo 使用访问令牌获取用户信息
func (iam *IflowAuthManager) GetUserInfo(accessToken string) (*OAuth2UserInfo, error) {
	req, err := http.NewRequest("GET", iam.oauth2Cfg.Endpoint+"/oauth2/userinfo", nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := iam.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get user info: %s", string(body))
	}

	var userInfo OAuth2UserInfo
	if err := json.Unmarshal(body, &userInfo); err != nil {
		return nil, err
	}

	return &userInfo, nil
}

// AuthenticateWithOAuth2 使用 OAuth2 授权码认证
func (iam *IflowAuthManager) AuthenticateWithOAuth2(code string) (string, *OAuth2UserInfo, error) {
	// 使用 code 换取 access_token
	tokenResp, err := iam.ExchangeCodeForToken(code)
	if err != nil {
		return "", nil, err
	}

	// 使用 access_token 获取用户信息
	userInfo, err := iam.GetUserInfo(tokenResp.AccessToken)
	if err != nil {
		return "", nil, err
	}

	// 生成本地 JWT token
	jwtToken, err := iam.jwtMgr.Generate(userInfo.ID, userInfo.Username, userInfo.Role)
	if err != nil {
		return "", nil, err
	}

	return jwtToken, userInfo, nil
}