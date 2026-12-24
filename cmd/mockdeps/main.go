package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	internaljwt "github.com/pj-hoakari/internal-jwt-handling"
	"github.com/pj-hoakari/internal-jwt-handling/jwtgen"

	connectinfra "github.com/pj-hoakari/tolo-realtime/internal/infra/connect"
)

func main() {
	mux, err := newMux()
	if err != nil {
		slog.Error("build handler failed", "error", err)
		os.Exit(1)
	}

	server := &http.Server{Addr: ":8080", Handler: mux, ReadHeaderTimeout: 10 * time.Second}

	slog.Info("mockdeps listening", "addr", server.Addr)

	if err := server.ListenAndServe(); err != nil {
		slog.Error("mockdeps failed", "error", err)
		os.Exit(1)
	}
}

func newMux() (*http.ServeMux, error) {
	return jwtgen.NewServeMux(jwtgen.Config{
		Issuer:         connectinfra.DefaultInternalJWTIssuer,
		Audience:       connectinfra.DefaultInternalJWTAudience,
		TokenUse:       internaljwt.TokenUseEventAccess,
		TenantPublicID: "",
		EventPublicID:  "",
		Scope:          "events.read",
		OriginSub:      "",
		Txn:            "",
		Subject:        "",
		KeyID:          "",
		TTL:            10 * time.Minute,
	})
}
