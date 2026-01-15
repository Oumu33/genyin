package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/genyin/genyin/internal/pkg/auth"
	"go.uber.org/zap"
)

type AuthAPI struct {
	jwtMgr   *auth.JWTManager
	iflowMgr *auth.IflowAuthManager
}

func NewAuthAPI(jwtMgr *auth.JWTManager, iflowMgr *auth.IflowAuthManager) *AuthAPI {
	return &AuthAPI{
		jwtMgr:   jwtMgr,
		iflowMgr: iflowMgr,
	}
}

// LoginRequest 账号密码登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	Token     string `json:"token"`
	ExpiresIn int64  `json:"expires_in"`
	UserID    string `json:"user_id"`
	Username  string `json:"username"`
	Role      string `json:"role"`
}

// IflowAuthRequest 阿里 iFlow App ID/App Secret 认证请求
type IflowAuthRequest struct {
	AppID     string `json:"app_id" binding:"required"`
	AppSecret string `json:"app_secret" binding:"required"`
}

// OAuth2AuthRequest OAuth2 授权码请求
type OAuth2AuthRequest struct {
	Code     string `json:"code" binding:"required"`
	State    string `json:"state"`
}

// OAuth2RefreshRequest OAuth2 刷新令牌请求
type OAuth2RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// TokenAuthRequest iFlow Token 免登请求
type TokenAuthRequest struct {
	Token string `json:"token" binding:"required"`
}

// Login 账号密码登录
// @Summary 账号密码登录
// @Description 使用用户名和密码登录
// @Tags auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "登录凭证"
// @Success 200 {object} LoginResponse
// @Router /auth/login [post]
func (a *AuthAPI) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 简单的账号密码验证（生产环境应该使用数据库）
	if req.Username == "admin" && req.Password == "admin123" {
		token, err := a.jwtMgr.Generate("1", req.Username, "admin")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
			return
		}

		c.JSON(http.StatusOK, LoginResponse{
			Token:     token,
			ExpiresIn: 86400,
			UserID:    "1",
			Username:  req.Username,
			Role:      "admin",
		})
		return
	}

	c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
}

// IflowAuth 阿里 iFlow App ID/App Secret 认证
// @Summary iFlow App 认证
// @Description 使用 App ID 和 App Secret 进行认证
// @Tags auth
// @Accept json
// @Produce json
// @Param request body IflowAuthRequest true "iFlow 凭证"
// @Success 200 {object} LoginResponse
// @Router /auth/iflow [post]
func (a *AuthAPI) IflowAuth(c *gin.Context) {
	var req IflowAuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 调用 iFlow API 获取 token
	result, err := a.iflowMgr.AuthenticateWithIflow(req.AppID, req.AppSecret)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "iFlow authentication failed"})
		return
	}

	// 将 iFlow token 换成本地 JWT token
	token, err := a.iflowMgr.ExchangeToken(result.Data.Token, "1", "iflow_user", "user")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to exchange token"})
		return
	}

	c.JSON(http.StatusOK, LoginResponse{
		Token:     token,
		ExpiresIn: result.Data.ExpiresIn,
		UserID:    "1",
		Username:  "iflow_user",
		Role:      "user",
	})
}

// OAuth2Auth OAuth2 授权码认证
// @Summary OAuth2 授权码认证
// @Description 使用 OAuth2 授权码进行认证
// @Tags auth
// @Accept json
// @Produce json
// @Param request body OAuth2AuthRequest true "OAuth2 授权码"
// @Success 200 {object} LoginResponse
// @Router /auth/oauth2 [post]
func (a *AuthAPI) OAuth2Auth(c *gin.Context) {
	var req OAuth2AuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 使用授权码进行认证
	token, userInfo, err := a.iflowMgr.AuthenticateWithOAuth2(req.Code)
	if err != nil {
		zap.L().Error("OAuth2 authentication failed", zap.Error(err))
		c.JSON(http.StatusUnauthorized, gin.H{"error": "OAuth2 authentication failed: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, LoginResponse{
		Token:     token,
		ExpiresIn: 86400,
		UserID:    userInfo.ID,
		Username:  userInfo.Username,
		Role:      userInfo.Role,
	})
}

// RefreshToken 刷新令牌
// @Summary 刷新令牌
// @Description 使用 refresh_token 获取新的 access_token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body OAuth2RefreshRequest true "刷新令牌"
// @Success 200 {object} LoginResponse
// @Router /auth/refresh [post]
func (a *AuthAPI) RefreshToken(c *gin.Context) {
	var req OAuth2RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// TODO: 实现令牌刷新逻辑
	// 1. 验证 refresh_token
	// 2. 生成新的 access_token

	c.JSON(http.StatusNotImplemented, gin.H{"error": "Token refresh not implemented yet"})
}

// TokenAuth iFlow Token 免登认证
// @Summary Token 免登认证
// @Description 使用 iFlow Token 进行免登认证
// @Tags auth
// @Accept json
// @Produce json
// @Param request body TokenAuthRequest true "iFlow Token"
// @Success 200 {object} LoginResponse
// @Router /auth/token [post]
func (a *AuthAPI) TokenAuth(c *gin.Context) {
	var req TokenAuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 验证并交换 token
	token, err := a.iflowMgr.ExchangeToken(req.Token, "1", "token_user", "user")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
		return
	}

	c.JSON(http.StatusOK, LoginResponse{
		Token:     token,
		ExpiresIn: 86400,
		UserID:    "1",
		Username:  "token_user",
		Role:      "user",
	})
}

// GetOAuth2AuthURL 获取 OAuth2 授权 URL
// @Summary 获取 OAuth2 授权 URL
// @Description 获取用于跳转到 iFlow 授权页面的 URL
// @Tags auth
// @Produce json
// @Success 200 {object} gin.H
// @Router /auth/oauth2/url [get]
func (a *AuthAPI) GetOAuth2AuthURL(c *gin.Context) {
	// 生成随机 state
	state, err := a.iflowMgr.GenerateState()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate state"})
		return
	}

	// 获取授权 URL
	authURL := a.iflowMgr.GetOAuth2AuthURL(state)

	c.JSON(http.StatusOK, gin.H{
		"auth_url": authURL,
		"state":    state,
	})
}

// GetUserInfo 获取用户信息
// @Summary 获取用户信息
// @Description 获取当前登录用户的信息
// @Tags auth
// @Produce json
// @Security Bearer
// @Success 200 {object} gin.H
// @Router /auth/me [get]
func (a *AuthAPI) GetUserInfo(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user_id":  userID,
		"username": c.GetString("username"),
		"role":     c.GetString("role"),
	})
}
