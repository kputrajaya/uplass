package main

import (
	"crypto/tls"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

var requiredSettings = []string{
	"PGSQL_CONN_STR",
	"AWS_BUCKET",
	"AWS_REGION",
	"AWS_ACCESS_KEY",
	"AWS_SECRET_KEY",
	"ASSET_HOST",
}

// validateConfig fails at boot so a misconfigured instance never passes its
// health check and then dies on the first real request
func validateConfig() error {
	for _, key := range requiredSettings {
		if strings.TrimSpace(os.Getenv(key)) == "" {
			return fmt.Errorf("missing %s", key)
		}
	}

	maxOpenConns, err := strconv.Atoi(strings.TrimSpace(os.Getenv("PGSQL_MAX_OPEN_CONNS")))
	if err != nil || maxOpenConns <= 0 {
		return errors.New("PGSQL_MAX_OPEN_CONNS must be a positive integer")
	}

	if err := validateVerifiedTLS(os.Getenv("PGSQL_CONN_STR")); err != nil {
		return err
	}

	assetHost, err := url.Parse(os.Getenv("ASSET_HOST"))
	if err != nil || assetHost.Host == "" ||
		(assetHost.Scheme != "http" && assetHost.Scheme != "https") {
		return errors.New("ASSET_HOST must be an absolute http(s) URL")
	}

	return nil
}

// validateVerifiedTLS parses the DSN exactly as pgx does at runtime and
// requires verified TLS for every primary and fallback connection candidate
func validateVerifiedTLS(dsn string) error {
	cfg, err := pgconn.ParseConfig(dsn)
	if err != nil {
		return fmt.Errorf("PGSQL_CONN_STR is invalid: %w", err)
	}
	if !isVerifiedTLS(cfg.TLSConfig) {
		return errors.New("PGSQL_CONN_STR must use sslmode=verify-full")
	}
	for _, fallback := range cfg.Fallbacks {
		if !isVerifiedTLS(fallback.TLSConfig) {
			return errors.New("PGSQL_CONN_STR must use sslmode=verify-full")
		}
	}
	return nil
}

func isVerifiedTLS(cfg *tls.Config) bool {
	return cfg != nil &&
		!cfg.InsecureSkipVerify &&
		cfg.VerifyPeerCertificate == nil &&
		cfg.ServerName != ""
}
