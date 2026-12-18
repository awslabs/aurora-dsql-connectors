/*
 * Copyright Amazon.com, Inc. or its affiliates. All Rights Reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package dsql

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NewPool creates a new connection pool to Aurora DSQL.
//
// The config parameter can be a Config struct, *Config, or a connection string.
//
// The optional poolConfig parameter allows direct configuration of the underlying pgxpool.
// It must be created via [pgxpool.ParseConfig]. If omitted, sensible defaults are applied
// (MaxConnLifetime: 55min, MaxConnIdleTime: 10min). If provided, the same defaults are
// applied to MaxConnLifetime and MaxConnIdleTime when they are left at the values
// [pgxpool.ParseConfig] fills in and are not set in the connection string. Any
// BeforeConnect callback set on poolConfig will be chained with the connector's IAM token
// generation (user callback runs first).
func NewPool(ctx context.Context, config any, poolConfig ...*pgxpool.Config) (*pgxpool.Pool, error) {
	var cfg *Config

	switch c := config.(type) {
	case Config:
		cfg = &c
	case *Config:
		if c == nil {
			return nil, fmt.Errorf("config cannot be nil")
		}
		cfg = c
	case string:
		parsed, err := ParseConnectionString(c)
		if err != nil {
			return nil, err
		}
		cfg = parsed
	default:
		return nil, fmt.Errorf("config must be Config, *Config, or string, got %T", config)
	}

	resolved, err := cfg.resolve()
	if err != nil {
		return nil, err
	}

	var pc *pgxpool.Config
	if len(poolConfig) > 0 {
		pc = poolConfig[0]
	}

	return newPoolFromResolved(ctx, resolved, pc)
}

func newPoolFromResolved(ctx context.Context, resolved *resolvedConfig, poolConfig *pgxpool.Config) (*pgxpool.Pool, error) {
	credentialsProvider, err := resolveCredentialsProvider(ctx, resolved)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve credentials provider: %w", err)
	}

	applyDSQLDefaults := poolConfig == nil
	if poolConfig == nil {
		poolConfig, err = pgxpool.ParseConfig("")
		if err != nil {
			return nil, fmt.Errorf("unable to create pool config: %w", err)
		}
	}

	resolved.configureConnConfig(poolConfig.ConnConfig)

	// Apply DSQL-optimized defaults. When no pool config was provided,
	// always override pgxpool defaults. When the user provides their own
	// config, only fill in values the user left unset so that users who don't
	// explicitly set lifetimes still get safe connection recycling on DSQL
	// (where connections timeout server-side after 60 minutes).
	applyPoolDefaults(poolConfig, applyDSQLDefaults)

	// Chain with any user-provided BeforeConnect callback
	userBeforeConnect := poolConfig.BeforeConnect
	poolConfig.BeforeConnect = func(ctx context.Context, cfg *pgx.ConnConfig) error {
		if userBeforeConnect != nil {
			if err := userBeforeConnect(ctx, cfg); err != nil {
				return err
			}
		}
		token, err := GenerateToken(ctx, resolved.Host, resolved.Region, resolved.User, credentialsProvider, resolved.TokenDuration)
		if err != nil {
			return err
		}
		cfg.Password = token
		return nil
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}

	return pool, nil
}

// pgxpool.ParseConfig fills in these values when the connection string does
// not set them. pgxpool does not export them.
const (
	pgxpoolDefaultMaxConnLifetime = time.Hour
	pgxpoolDefaultMaxConnIdleTime = 30 * time.Minute
)

// applyPoolDefaults sets MaxConnLifetime and MaxConnIdleTime to the DSQL
// defaults. When override is true, both are always set. Otherwise only values
// the user left unset are filled in.
func applyPoolDefaults(poolConfig *pgxpool.Config, override bool) {
	if override || isPoolDurationUnset(poolConfig, "pool_max_conn_lifetime", poolConfig.MaxConnLifetime, pgxpoolDefaultMaxConnLifetime) {
		poolConfig.MaxConnLifetime = DefaultMaxConnLifetime
	}
	if override || isPoolDurationUnset(poolConfig, "pool_max_conn_idle_time", poolConfig.MaxConnIdleTime, pgxpoolDefaultMaxConnIdleTime) {
		poolConfig.MaxConnIdleTime = DefaultMaxConnIdleTime
	}
}

// isPoolDurationUnset reports whether the user left a pool duration unset.
// A *pgxpool.Config must be created by pgxpool.ParseConfig, which fills in the
// pgxpool default when the connection string does not set the value, so an
// unset value is rarely zero. The value is treated as unset when it is zero,
// or when it still equals the pgxpool default and the connection string does
// not set it. A value set to the pgxpool default in code cannot be told apart
// from an unset one.
func isPoolDurationUnset(poolConfig *pgxpool.Config, param string, value, pgxpoolDefault time.Duration) bool {
	if value == 0 {
		return true
	}
	if value != pgxpoolDefault {
		return false
	}
	return !connStringHasParam(poolConfig.ConnString(), param)
}

// connStringHasParam reports whether the connection string sets param.
// pgconn keeps settings it does not recognize, such as pgxpool's pool_*
// settings, in RuntimeParams. pgxpool.ParseConfig reads them the same way.
// A parse error is treated as not set. It is not expected in practice, since
// pgxpool.ParseConfig has already parsed the same connection string.
func connStringHasParam(connString, param string) bool {
	cfg, err := pgconn.ParseConfig(connString)
	if err != nil {
		return false
	}
	_, ok := cfg.RuntimeParams[param]
	return ok
}
