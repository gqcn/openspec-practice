package auth

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/guid"
	"github.com/golang-jwt/jwt/v5"
	"github.com/mssola/useragent"
	"golang.org/x/crypto/bcrypt"

	"practice-core/internal/consts"
	"practice-core/internal/dao"
	"practice-core/internal/model/do"
	"practice-core/internal/model/entity"
	"practice-core/internal/service/config"
	"practice-core/internal/service/loginlog"
	pluginsvc "practice-core/internal/service/plugin"
	"practice-core/internal/service/session"
)

// Service provides authentication operations.
type Service struct {
	configSvc    *config.Service    // Configuration service
	loginLogSvc  *loginlog.Service  // Login log service
	pluginSvc    *pluginsvc.Service // Plugin service
	sessionStore session.Store      // Session store
}

// New creates and returns a new Service instance.
func New() *Service {
	return &Service{
		configSvc:    config.New(),
		loginLogSvc:  loginlog.New(),
		pluginSvc:    pluginsvc.New(),
		sessionStore: session.NewDBStore(),
	}
}

// SessionStore returns the session store instance.
func (s *Service) SessionStore() session.Store {
	return s.sessionStore
}

// Claims defines JWT token claims.
type Claims struct {
	TokenId  string `json:"tokenId"`  // Unique token identifier
	UserId   int    `json:"userId"`   // User ID
	Username string `json:"username"` // Username
	Status   int    `json:"status"`   // Status
	jwt.RegisteredClaims
}

// LoginInput defines input for Login function.
type LoginInput struct {
	Username string // Username
	Password string // Password
}

// LoginOutput defines output for Login function.
type LoginOutput struct {
	AccessToken string // JWT access token
}

// Login verifies credentials and issues JWT token.
func (s *Service) Login(ctx context.Context, in LoginInput) (*LoginOutput, error) {
	// Extract client info for login log
	var ip, browser, osName string
	if r := g.RequestFromCtx(ctx); r != nil {
		ip = r.GetClientIp()
		ua := useragent.New(r.GetHeader("User-Agent"))
		browserName, browserVersion := ua.Browser()
		browser = browserName + " " + browserVersion
		osName = ua.OS()
	}

	recordLoginLog := func(username string, status int, msg string) {
		_ = s.loginLogSvc.Create(ctx, loginlog.CreateInput{
			UserName: username,
			Status:   status,
			Ip:       ip,
			Browser:  browser,
			Os:       osName,
			Msg:      msg,
		})
	}

	// Query user by username (GoFrame auto-adds deleted_at IS NULL condition)
	var user *entity.SysUser
	err := dao.SysUser.Ctx(ctx).
		Where(do.SysUser{Username: in.Username}).
		Scan(&user)
	if err != nil {
		return nil, err
	}
	if user == nil {
		recordLoginLog(in.Username, loginlog.LoginStatusFail, "用户名或密码错误")
		return nil, gerror.New("用户名或密码错误")
	}

	// Verify password
	if err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(in.Password)); err != nil {
		recordLoginLog(in.Username, loginlog.LoginStatusFail, "用户名或密码错误")
		return nil, gerror.New("用户名或密码错误")
	}

	// Check status
	if user.Status == consts.UserStatusDisabled {
		recordLoginLog(in.Username, loginlog.LoginStatusFail, "用户已停用")
		return nil, gerror.New("用户已停用")
	}

	// Generate JWT token
	token, tokenId, err := s.generateToken(ctx, user)
	if err != nil {
		return nil, err
	}

	// Record login time
	_, _ = dao.SysUser.Ctx(ctx).
		Where(do.SysUser{Id: user.Id}).
		Data(do.SysUser{LoginDate: gtime.Now()}).
		Update()

	// Create online session
	deptName := s.getUserDeptName(ctx, user.Id)
	_ = s.sessionStore.Set(ctx, &session.Session{
		TokenId:   tokenId,
		UserId:    user.Id,
		Username:  user.Username,
		DeptName:  deptName,
		Ip:        ip,
		Browser:   browser,
		Os:        osName,
		LoginTime: gtime.Now(),
	})

	recordLoginLog(in.Username, loginlog.LoginStatusSuccess, "登录成功")
	if err := s.pluginSvc.HandleAuthLoginSucceeded(ctx, pluginsvc.AuthLoginSucceededInput{
		UserName:   in.Username,
		Status:     loginlog.LoginStatusSuccess,
		Ip:         ip,
		ClientType: "web",
		Message:    "登录成功",
	}); err != nil {
		g.Log().Warningf(ctx, "plugin login succeeded hook failed: %v", err)
	}
	return &LoginOutput{AccessToken: token}, nil
}

// ParseToken parses and validates JWT token, returns claims.
func (s *Service) ParseToken(ctx context.Context, tokenString string) (*Claims, error) {
	jwtCfg := s.configSvc.GetJwt(ctx)
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(jwtCfg.Secret), nil
	})
	if err != nil {
		return nil, gerror.New("无效的Token")
	}
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, gerror.New("无效的Token")
}

// HashPassword hashes password using bcrypt.
func (s *Service) HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", gerror.Wrap(err, "密码加密失败")
	}
	return string(hash), nil
}

// Logout records logout login log and removes session.
func (s *Service) Logout(ctx context.Context, username string, tokenId string) {
	var ip, browser, osName string
	if r := g.RequestFromCtx(ctx); r != nil {
		ip = r.GetClientIp()
		ua := useragent.New(r.GetHeader("User-Agent"))
		browserName, browserVersion := ua.Browser()
		browser = browserName + " " + browserVersion
		osName = ua.OS()
	}
	// Delete session
	if tokenId != "" {
		_ = s.sessionStore.Delete(ctx, tokenId)
	}
	_ = s.loginLogSvc.Create(ctx, loginlog.CreateInput{
		UserName: username,
		Status:   loginlog.LoginStatusSuccess,
		Ip:       ip,
		Browser:  browser,
		Os:       osName,
		Msg:      "登出成功",
	})
	if err := s.pluginSvc.HandleAuthLogoutSucceeded(ctx, pluginsvc.AuthLoginSucceededInput{
		UserName:   username,
		Status:     loginlog.LoginStatusSuccess,
		Ip:         ip,
		ClientType: "web",
		Message:    "登出成功",
	}); err != nil {
		g.Log().Warningf(ctx, "plugin logout succeeded hook failed: %v", err)
	}
}

// generateToken generates JWT token for given user, returns token string and tokenId.
func (s *Service) generateToken(ctx context.Context, user *entity.SysUser) (string, string, error) {
	var (
		jwtCfg  = s.configSvc.GetJwt(ctx)
		tokenId = guid.S()
	)
	claims := Claims{
		TokenId:  tokenId,
		UserId:   user.Id,
		Username: user.Username,
		Status:   user.Status,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(jwtCfg.ExpireHour) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(jwtCfg.Secret))
	if err != nil {
		return "", "", err
	}
	return signed, tokenId, nil
}

// getUserDeptName queries the department name for a user by userId.
func (s *Service) getUserDeptName(ctx context.Context, userId int) string {
	var userDept *entity.SysUserDept
	err := dao.SysUserDept.Ctx(ctx).
		Where(dao.SysUserDept.Columns().UserId, userId).
		Scan(&userDept)
	if err != nil || userDept == nil {
		return ""
	}
	var dept *entity.SysDept
	err = dao.SysDept.Ctx(ctx).
		Where(dao.SysDept.Columns().Id, userDept.DeptId).
		Scan(&dept)
	if err != nil || dept == nil {
		return ""
	}
	return dept.Name
}
