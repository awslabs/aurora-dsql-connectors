<a id="rust/sqlx/v0.2.3"></a>
# [Aurora DSQL SQLx Connector for Rust v0.2.3 (rust/sqlx/v0.2.3)](https://github.com/awslabs/aurora-dsql-connectors/releases/tag/rust/sqlx/v0.2.3) - 2026-12-09

The connector now uses rustls with the aws-lc-rs crypto provider instead of ring, so TLS connections offer hybrid post-quantum key exchange (`X25519MLKEM768`) and fall back to classical key exchange when the server doesn't support it. If your application or another dependency enables `tls-rustls`, `tls-rustls-ring*` or `tls-native-tls` on `sqlx`, sqlx uses that TLS backend instead; see the README's TLS section.

### Changes since v0.2.2

- feat(rust): support hybrid post-quantum key exchange by switching sqlx TLS provider to aws-lc-rs ([#1097](https://github.com/awslabs/aurora-dsql-connectors/issues/1097))
- fix(examples): avoid interpolated search path SQL ([#969](https://github.com/awslabs/aurora-dsql-connectors/issues/969))
- Fix broken doc links in PHP, Rust, and Go READMEs ([#776](https://github.com/awslabs/aurora-dsql-connectors/issues/776))

**Full Changelog**: https://github.com/awslabs/aurora-dsql-connectors/compare/rust/sqlx/v0.2.2...rust/sqlx/v0.2.3


[Changes][rust/sqlx/v0.2.3]


<a id="rust/sqlx/v0.2.2"></a>
# [Aurora DSQL SQLx Connector for Rust v0.2.2 (rust/sqlx/v0.2.2)](https://github.com/awslabs/aurora-dsql-connectors/releases/tag/rust/sqlx/v0.2.2) - 2026-07-14

Disable `aws-sdk-dsql` default features to drop the legacy rustls 0.21 stack (GHSA-82j2-j2ch-gfr8).

The connector only uses `aws_sdk_dsql::auth_token` for request signing; the SDK's HTTP client and TLS features are never used at runtime, so `default-features = false` removes the vulnerable `hyper-rustls 0.24` / `rustls 0.21` dependencies with no functional change.

### Changes since v0.2.1

- fix(rust): disable aws-sdk-dsql default features to drop legacy rustls 0.21 ([#516](https://github.com/awslabs/aurora-dsql-connectors/issues/516))

[Changes][rust/sqlx/v0.2.2]


<a id="rust/sqlx/v0.2.1"></a>
# [Aurora DSQL SQLx Connector for Rust v0.2.1 (rust/sqlx/v0.2.1)](https://github.com/awslabs/aurora-dsql-connectors/releases/tag/rust/sqlx/v0.2.1) - 2026-06-05

**Breaking change**: upgraded sqlx from 0.8 to 0.9.

### Changes since v0.2.0

- Bumped `sqlx` dependency from 0.8 to 0.9
- Dynamic SQL strings now require `AssertSqlSafe()` wrapping per sqlx 0.9
- Bumped MSRV from 1.85 to 1.94
- Bumped crate version to 0.2.1

### Migration

Replace raw string queries:
```rust
// Before (sqlx 0.8)
sqlx::query(&format!("SELECT * FROM {}", table))

// After (sqlx 0.9)
use sqlx::AssertSqlSafe;
sqlx::query(AssertSqlSafe(format!("SELECT * FROM {}", table)))
```

### Installation

```toml
[dependencies]
aurora-dsql-sqlx-connector = { version = "0.2.1", features = ["pool", "occ"] }
```

**Full Changelog**: https://github.com/awslabs/aurora-dsql-connectors/compare/rust/sqlx/v0.2.0...rust/sqlx/v0.2.1

[Changes][rust/sqlx/v0.2.1]


<a id="rust/sqlx/v0.2.0"></a>
# [Aurora DSQL SQLx Connector for Rust v0.2.0 (rust/sqlx/v0.2.0)](https://github.com/awslabs/aurora-dsql-connectors/releases/tag/rust/sqlx/v0.2.0) - 2026-10-02

_Tagged on 2026-04-29. This GitHub Release was added later._

## What's Changed

- feat(rust): allow custom credentials provider on connector ([#428](https://github.com/awslabs/aurora-dsql-connectors/issues/428))

**Full Changelog**: https://github.com/awslabs/aurora-dsql-connectors/compare/rust/sqlx/v0.1.3...rust/sqlx/v0.2.0


[Changes][rust/sqlx/v0.2.0]


<a id="rust/sqlx/v0.1.3"></a>
# [Aurora DSQL SQLx Connector for Rust v0.1.3 (rust/sqlx/v0.1.3)](https://github.com/awslabs/aurora-dsql-connectors/releases/tag/rust/sqlx/v0.1.3) - 2026-10-02

_Tagged on 2026-04-10. This GitHub Release was added later._

Added automatic OCC retry support for transactional workloads on both pool and single-connection modes.

### What's Included

- Added `OCCRetryExt` for `PgPool` and `PgConnection`
- Added `txn!` macro helpers for simpler retry-based transactions
- Added configurable retry settings via `OCCRetryConfigBuilder`
- Improved OCC error detection and retry logging

### Installation

```toml
[dependencies]
aurora-dsql-sqlx-connector = { version = "0.1.3", features = ["pool", "occ"] }
```

### Changes since v0.1.2

- Added OCC retry helpers with exponential backoff and jitter
- Added automatic retry support for `PgPool` and `PgConnection`
- Added `txn!` macro and configurable retry settings

**Full Changelog**: https://github.com/awslabs/aurora-dsql-connectors/compare/rust/sqlx/v0.1.2...rust/sqlx/v0.1.3


[Changes][rust/sqlx/v0.1.3]


<a id="rust/sqlx/v0.1.2"></a>
# [Aurora DSQL SQLx Connector for Rust v0.1.2 (rust/sqlx/v0.1.2)](https://github.com/awslabs/aurora-dsql-connectors/releases/tag/rust/sqlx/v0.1.2) - 2026-03-30

First release of `aurora-dsql-sqlx-connector` on [crates.io](https://crates.io/crates/aurora-dsql-sqlx-connector).

### What's Included

- **Automatic IAM authentication** — token generation for both admin and regular users
- **Connection pooling** with background token refresh at 80% of token duration (opt-in `pool` feature)
- **Single connection** support via `connection::connect()` / `connection::connect_with()`
- **Connection string parsing** — `postgres://admin@cluster.dsql.us-east-1.on.aws/postgres`
- **Region auto-detection** from endpoint hostname or AWS SDK defaults
- **Cluster ID shorthand** — `postgres://admin@<cluster_id>/postgres?region=us-east-1`
- **AWS profile support** via `?profile=dev` query parameter
- **SSL always enabled** with `verify-full` mode
- **OCC retry helpers** with exponential backoff and jitter (opt-in `occ` feature)
- **Programmatic configuration** via `DsqlConnectOptionsBuilder`

### Installation

toml
[dependencies]
aurora-dsql-sqlx-connector = "0.1.2"

# With all features
aurora-dsql-sqlx-connector = { version = "0.1.2", features = ["pool", "occ"] }

### Changes since v0.1.1

- Bumped version from `0.0.1` to `0.1.2` for crates.io publication
- Removed example `Cargo.lock` from version control
- Added license headers to test files

[Changes][rust/sqlx/v0.1.2]


<a id="rust/sqlx/v0.1.1"></a>
# [Aurora DSQL SQLx Connector for Rust v0.1.1 (rust/sqlx/v0.1.1)](https://github.com/awslabs/aurora-dsql-connectors/releases/tag/rust/sqlx/v0.1.1) - 2026-10-02

_Tagged on 2026-03-27. This GitHub Release was added later._

## What's Changed

- fix(rust):Add ormPrefix option to Rust SQLx connector ([#313](https://github.com/awslabs/aurora-dsql-connectors/issues/313))
- feat(rust): Add SQLx connector for Aurora DSQL ([#277](https://github.com/awslabs/aurora-dsql-connectors/issues/277))

### Dependency Updates

- 3 dependency update(s).

**Full Changelog**: https://github.com/awslabs/aurora-dsql-connectors/compare/rust/sqlx/v0.1.0...rust/sqlx/v0.1.1


[Changes][rust/sqlx/v0.1.1]


<a id="rust/sqlx/v0.1.0"></a>
# [Aurora DSQL SQLx Connector for Rust v0.1.0 (rust/sqlx/v0.1.0)](https://github.com/awslabs/aurora-dsql-connectors/releases/tag/rust/sqlx/v0.1.0) - 2026-10-02

_Tagged on 2026-03-19. This GitHub Release was added later._

Initial release of the Rust SQLx connector with core Aurora DSQL connection support.

### What's Included

- Added builder-based `DsqlConnectOptions` and `DsqlConnectOptionsBuilder`
- Added automatic IAM authentication for admin and regular users
- Added pool and single-connection support for Aurora DSQL
- Added connection string parsing, region auto-detection, and cluster ID shorthand support
- Added optional OCC retry helpers and configurable error handling

### Installation

```toml
[dependencies]
aurora-dsql-sqlx-connector = "0.0.1"
```


[Changes][rust/sqlx/v0.1.0]


<a id="rust/sqlx/v0.0.1"></a>
# [Aurora DSQL SQLx Connector for Rust v0.0.1 (rust/sqlx/v0.0.1)](https://github.com/awslabs/aurora-dsql-connectors/releases/tag/rust/sqlx/v0.0.1) - 2026-10-02

_Tagged on 2026-03-02. This GitHub Release was added later._

Initial preview release of the Rust SQLx connector for Aurora DSQL.

### What's Included

- Added the first connector implementation and examples
- Added support for connecting to Aurora DSQL with AWS authentication
- Added basic pool and connection entry points for PostgreSQL workloads

### Installation

```toml
[dependencies]
aurora-dsql-sqlx-connector = "0.0.1"
```


[Changes][rust/sqlx/v0.0.1]


[rust/sqlx/v0.2.3]: https://github.com/awslabs/aurora-dsql-connectors/compare/rust/sqlx/v0.2.2...rust/sqlx/v0.2.3
[rust/sqlx/v0.2.2]: https://github.com/awslabs/aurora-dsql-connectors/compare/rust/sqlx/v0.2.1...rust/sqlx/v0.2.2
[rust/sqlx/v0.2.1]: https://github.com/awslabs/aurora-dsql-connectors/compare/rust/sqlx/v0.2.0...rust/sqlx/v0.2.1
[rust/sqlx/v0.2.0]: https://github.com/awslabs/aurora-dsql-connectors/compare/rust/sqlx/v0.1.3...rust/sqlx/v0.2.0
[rust/sqlx/v0.1.3]: https://github.com/awslabs/aurora-dsql-connectors/compare/rust/sqlx/v0.1.2...rust/sqlx/v0.1.3
[rust/sqlx/v0.1.2]: https://github.com/awslabs/aurora-dsql-connectors/compare/rust/sqlx/v0.1.1...rust/sqlx/v0.1.2
[rust/sqlx/v0.1.1]: https://github.com/awslabs/aurora-dsql-connectors/compare/rust/sqlx/v0.1.0...rust/sqlx/v0.1.1
[rust/sqlx/v0.1.0]: https://github.com/awslabs/aurora-dsql-connectors/compare/rust/sqlx/v0.0.1...rust/sqlx/v0.1.0
[rust/sqlx/v0.0.1]: https://github.com/awslabs/aurora-dsql-connectors/tree/rust/sqlx/v0.0.1

<!-- Generated by https://github.com/rhysd/changelog-from-release v3.9.1 -->
