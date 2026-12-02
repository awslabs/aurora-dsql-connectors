/*
 * Copyright Amazon.com, Inc. or its affiliates. All Rights Reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package dsql

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewPoolNilConfig(t *testing.T) {
	ctx := context.Background()
	var nilConfig *Config = nil
	_, err := NewPool(ctx, nilConfig)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "config cannot be nil")
}

func TestNewPool(t *testing.T) {
	endpoint := os.Getenv("CLUSTER_ENDPOINT")
	region := os.Getenv("REGION")
	if endpoint == "" || region == "" {
		t.Skip("CLUSTER_ENDPOINT and REGION required for pool test")
	}

	ctx := context.Background()

	pool, err := NewPool(ctx, Config{
		Host:   endpoint,
		Region: region,
	})
	require.NoError(t, err)
	defer pool.Close()

	// Verify connection works
	err = pool.Ping(ctx)
	assert.NoError(t, err)
}

func TestNewPoolFromConnectionString(t *testing.T) {
	endpoint := os.Getenv("CLUSTER_ENDPOINT")
	region := os.Getenv("REGION")
	if endpoint == "" || region == "" {
		t.Skip("CLUSTER_ENDPOINT and REGION required for pool test")
	}

	ctx := context.Background()
	connStr := "postgres://admin@" + endpoint + "/postgres?region=" + region

	pool, err := NewPool(ctx, connStr)
	require.NoError(t, err)
	defer pool.Close()

	// Verify connection works
	err = pool.Ping(ctx)
	assert.NoError(t, err)
}

func TestPoolQuery(t *testing.T) {
	endpoint := os.Getenv("CLUSTER_ENDPOINT")
	region := os.Getenv("REGION")
	if endpoint == "" || region == "" {
		t.Skip("CLUSTER_ENDPOINT and REGION required for pool test")
	}

	ctx := context.Background()

	pool, err := NewPool(ctx, Config{
		Host:   endpoint,
		Region: region,
	})
	require.NoError(t, err)
	defer pool.Close()

	var result int
	err = pool.QueryRow(ctx, "SELECT 1").Scan(&result)
	require.NoError(t, err)
	assert.Equal(t, 1, result)
}

func TestPoolWithCustomPoolConfig(t *testing.T) {
	endpoint := os.Getenv("CLUSTER_ENDPOINT")
	region := os.Getenv("REGION")
	if endpoint == "" || region == "" {
		t.Skip("CLUSTER_ENDPOINT and REGION required for pool test")
	}

	ctx := context.Background()

	poolCfg, err := pgxpool.ParseConfig("")
	require.NoError(t, err)
	poolCfg.MaxConns = 5
	poolCfg.MinConns = 1

	pool, err := NewPool(ctx, Config{
		Host:   endpoint,
		Region: region,
	}, poolCfg)
	require.NoError(t, err)
	defer pool.Close()

	// Verify pool config
	actualCfg := pool.Config()
	assert.Equal(t, int32(5), actualCfg.MaxConns)
	assert.Equal(t, int32(1), actualCfg.MinConns)
}

func TestPoolDefaultsApplied(t *testing.T) {
	endpoint := os.Getenv("CLUSTER_ENDPOINT")
	region := os.Getenv("REGION")
	if endpoint == "" || region == "" {
		t.Skip("CLUSTER_ENDPOINT and REGION required for pool test")
	}

	ctx := context.Background()

	pool, err := NewPool(ctx, Config{
		Host:   endpoint,
		Region: region,
	})
	require.NoError(t, err)
	defer pool.Close()

	// Verify DSQL defaults are applied
	actualCfg := pool.Config()
	assert.Equal(t, 55*time.Minute, actualCfg.MaxConnLifetime)
	assert.Equal(t, 10*time.Minute, actualCfg.MaxConnIdleTime)
}

func TestPoolUserConfigPreserved(t *testing.T) {
	endpoint := os.Getenv("CLUSTER_ENDPOINT")
	region := os.Getenv("REGION")
	if endpoint == "" || region == "" {
		t.Skip("CLUSTER_ENDPOINT and REGION required for pool test")
	}

	ctx := context.Background()

	poolCfg, err := pgxpool.ParseConfig("")
	require.NoError(t, err)
	poolCfg.MaxConnLifetime = 30 * time.Minute
	poolCfg.MaxConnIdleTime = 5 * time.Minute
	poolCfg.MaxConnLifetimeJitter = 3 * time.Minute

	pool, err := NewPool(ctx, Config{
		Host:   endpoint,
		Region: region,
	}, poolCfg)
	require.NoError(t, err)
	defer pool.Close()

	// Verify user-provided values are preserved, not overwritten by defaults
	actualCfg := pool.Config()
	assert.Equal(t, 30*time.Minute, actualCfg.MaxConnLifetime)
	assert.Equal(t, 5*time.Minute, actualCfg.MaxConnIdleTime)
	assert.Equal(t, 3*time.Minute, actualCfg.MaxConnLifetimeJitter)
}

func TestPgxpoolDefaultsMatchParseConfig(t *testing.T) {
	poolCfg, err := pgxpool.ParseConfig("")
	require.NoError(t, err)

	// applyPoolDefaults treats these values as unset, so they must stay in
	// sync with pgxpool.
	assert.Equal(t, pgxpoolDefaultMaxConnLifetime, poolCfg.MaxConnLifetime)
	assert.Equal(t, pgxpoolDefaultMaxConnIdleTime, poolCfg.MaxConnIdleTime)
}

func TestApplyPoolDefaults(t *testing.T) {
	tests := []struct {
		name         string
		connString   string
		modify       func(*pgxpool.Config) // Optional changes made in code
		override     bool
		wantLifetime time.Duration
		wantIdleTime time.Duration
	}{
		{
			name:         "no pool config provided",
			override:     true,
			wantLifetime: 55 * time.Minute,
			wantIdleTime: 10 * time.Minute,
		},
		{
			name: "no pool config provided overrides any value",
			modify: func(c *pgxpool.Config) {
				c.MaxConnLifetime = 30 * time.Minute
				c.MaxConnIdleTime = 5 * time.Minute
			},
			override:     true,
			wantLifetime: 55 * time.Minute,
			wantIdleTime: 10 * time.Minute,
		},
		{
			name:         "user config left at pgxpool defaults",
			wantLifetime: 55 * time.Minute,
			wantIdleTime: 10 * time.Minute,
		},
		{
			name: "user config with other fields changed",
			modify: func(c *pgxpool.Config) {
				c.MaxConns = 20
			},
			wantLifetime: 55 * time.Minute,
			wantIdleTime: 10 * time.Minute,
		},
		{
			name: "user config with values set in code",
			modify: func(c *pgxpool.Config) {
				c.MaxConnLifetime = 30 * time.Minute
				c.MaxConnIdleTime = 5 * time.Minute
			},
			wantLifetime: 30 * time.Minute,
			wantIdleTime: 5 * time.Minute,
		},
		{
			name: "user config with zero values",
			modify: func(c *pgxpool.Config) {
				c.MaxConnLifetime = 0
				c.MaxConnIdleTime = 0
			},
			wantLifetime: 55 * time.Minute,
			wantIdleTime: 10 * time.Minute,
		},
		{
			name:         "values set to pgxpool defaults in keyword/value connection string",
			connString:   "pool_max_conn_lifetime=1h pool_max_conn_idle_time=30m",
			wantLifetime: time.Hour,
			wantIdleTime: 30 * time.Minute,
		},
		{
			name:         "only lifetime set in URL connection string",
			connString:   "postgres://localhost/postgres?pool_max_conn_lifetime=1h",
			wantLifetime: time.Hour,
			wantIdleTime: 10 * time.Minute,
		},
		{
			name:         "other values in connection string",
			connString:   "pool_max_conn_lifetime=20m pool_max_conn_idle_time=2m",
			wantLifetime: 20 * time.Minute,
			wantIdleTime: 2 * time.Minute,
		},
		{
			name:         "only idle time set in connection string",
			connString:   "pool_max_conn_idle_time=30m",
			wantLifetime: 55 * time.Minute,
			wantIdleTime: 30 * time.Minute,
		},
		{
			// Known limitation: a value set in code to the pgxpool default
			// cannot be told apart from an unset one.
			name: "values set to pgxpool defaults in code are treated as unset",
			modify: func(c *pgxpool.Config) {
				c.MaxConnLifetime = time.Hour
				c.MaxConnIdleTime = 30 * time.Minute
			},
			wantLifetime: 55 * time.Minute,
			wantIdleTime: 10 * time.Minute,
		},
		{
			name:       "value set in connection string then set to pgxpool default in code",
			connString: "pool_max_conn_lifetime=20m",
			modify: func(c *pgxpool.Config) {
				c.MaxConnLifetime = time.Hour
			},
			wantLifetime: time.Hour,
			wantIdleTime: 10 * time.Minute,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			poolCfg, err := pgxpool.ParseConfig(tt.connString)
			require.NoError(t, err)
			if tt.modify != nil {
				tt.modify(poolCfg)
			}

			applyPoolDefaults(poolCfg, tt.override)

			assert.Equal(t, tt.wantLifetime, poolCfg.MaxConnLifetime)
			assert.Equal(t, tt.wantIdleTime, poolCfg.MaxConnIdleTime)
		})
	}
}

func TestApplyPoolDefaultsLeavesOtherFields(t *testing.T) {
	poolCfg, err := pgxpool.ParseConfig("")
	require.NoError(t, err)
	poolCfg.MaxConns = 20
	poolCfg.MinConns = 5
	poolCfg.MaxConnLifetimeJitter = 3 * time.Minute
	poolCfg.HealthCheckPeriod = time.Minute

	applyPoolDefaults(poolCfg, false)

	assert.Equal(t, int32(20), poolCfg.MaxConns)
	assert.Equal(t, int32(5), poolCfg.MinConns)
	assert.Equal(t, 3*time.Minute, poolCfg.MaxConnLifetimeJitter)
	assert.Equal(t, time.Minute, poolCfg.HealthCheckPeriod)
}

func TestConnStringHasParam(t *testing.T) {
	tests := []struct {
		name       string
		connString string
		param      string
		want       bool
	}{
		{
			name:       "empty connection string",
			connString: "",
			param:      "pool_max_conn_lifetime",
			want:       false,
		},
		{
			name:       "keyword/value format",
			connString: "pool_max_conn_lifetime=1h",
			param:      "pool_max_conn_lifetime",
			want:       true,
		},
		{
			name:       "URL format",
			connString: "postgres://localhost/postgres?pool_max_conn_lifetime=1h",
			param:      "pool_max_conn_lifetime",
			want:       true,
		},
		{
			name:       "other parameter only",
			connString: "pool_max_conn_idle_time=30m",
			param:      "pool_max_conn_lifetime",
			want:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, connStringHasParam(tt.connString, tt.param))
		})
	}
}
