// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package middleware

import (
	"net/http"

	"github.com/beaver-im/beaver-server-call/app/call/call_api/internal/config"
	calljwt "github.com/beaver-im/beaver-server-call/middleware/jwt"

	"github.com/zeromicro/go-zero/rest"
)

// JwtS2sMiddleware 由 .api 的 `@server middleware: JwtS2s` 声明接线。
// 验票中间件在 middleware/jwt（内部走 utils/s2s.Verify），受众 call:internal，这里只负责装配。
type JwtS2sMiddleware struct {
	mw rest.Middleware
}

func NewJwtS2sMiddleware(c config.Config) *JwtS2sMiddleware {
	return &JwtS2sMiddleware{mw: calljwt.NewJwtS2s(c.S2S.Secret, "call:internal", calljwt.MustVerifier(c.Assertion))}
}

func (m *JwtS2sMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return m.mw(next)
}
