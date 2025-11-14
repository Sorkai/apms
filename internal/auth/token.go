package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims 保存系统的自定义JWT声明
type Claims struct {
	UserID   string `json:"user_id"`
	OrgID    string `json:"org_id"`
	Role     string `json:"role"`
	UserRole string `json:"user_role"`
	jwt.RegisteredClaims
}

// GenerateToken 使用提供的密钥和TTL签名JWT
func GenerateToken(secret string, ttl time.Duration, userID, orgID, role, userRole string) (string, error) {
	claims := &Claims{
		UserID:   userID,
		OrgID:    orgID,
		Role:     role,
		UserRole: userRole,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", fmt.Errorf("认证: 签名令牌失败: %w", err)
	}
	return signed, nil
}

// ParseToken 验证令牌字符串并返回声明
func ParseToken(secret, token string) (*Claims, error) {
	parsed, err := jwt.ParseWithClaims(token, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("认证: 无效的签名方法")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, fmt.Errorf("认证: 解析令牌失败: %w", err)
	}
	if claims, ok := parsed.Claims.(*Claims); ok && parsed.Valid {
		return claims, nil
	}
	return nil, fmt.Errorf("认证: 无效的令牌声明")
}
