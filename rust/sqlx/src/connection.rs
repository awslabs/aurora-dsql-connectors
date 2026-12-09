// Copyright Amazon.com, Inc. or its affiliates. All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0

use crate::config::DsqlConnectOptions;
use crate::{DsqlError, Result};
use sqlx::Connection;

/// Parse a connection string and connect to DSQL with a fresh IAM token.
pub async fn connect(url: &str) -> Result<sqlx::PgConnection> {
    let config = DsqlConnectOptions::from_connection_string(url)?;
    connect_with(&config).await
}

/// Connect to DSQL using pre-built options with a fresh IAM token.
pub async fn connect_with(config: &DsqlConnectOptions) -> Result<sqlx::PgConnection> {
    let opts = config.authenticated_pg_options().await?;
    sqlx::PgConnection::connect_with(&opts)
        .await
        .map_err(DsqlError::ConnectionError)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::{DsqlConnectOptionsBuilder, Region, SharedCredentialsProvider};
    use aws_credential_types::Credentials;
    use sqlx::postgres::PgConnectOptions;
    use tokio::io::{AsyncReadExt, AsyncWriteExt};
    use tokio::net::TcpListener;

    const X25519_MLKEM768: u16 = 0x11ec;

    /// Accepts one connection, answers the Postgres SSLRequest and returns the
    /// groups in the client's TLS ClientHello key_share extension.
    async fn offered_groups(listener: TcpListener) -> Vec<u16> {
        let (mut socket, _) = listener.accept().await.unwrap();
        let mut ssl_request = [0u8; 8];
        socket.read_exact(&mut ssl_request).await.unwrap();
        socket.write_all(b"S").await.unwrap();
        let mut header = [0u8; 5];
        socket.read_exact(&mut header).await.unwrap();
        let mut record = vec![0u8; u16::from_be_bytes([header[3], header[4]]).into()];
        socket.read_exact(&mut record).await.unwrap();
        key_share_groups(&record)
    }

    fn key_share_groups(client_hello: &[u8]) -> Vec<u16> {
        let u16_at =
            |i: usize| usize::from(u16::from_be_bytes([client_hello[i], client_hello[i + 1]]));
        // Handshake header, legacy_version and random, then session id, cipher suites and compression methods.
        let mut pos = 4 + 2 + 32;
        pos += 1 + usize::from(client_hello[pos]);
        pos += 2 + u16_at(pos);
        pos += 1 + usize::from(client_hello[pos]);
        let end = pos + 2 + u16_at(pos);
        pos += 2;
        while pos < end {
            let (ext_type, ext_len) = (u16_at(pos), u16_at(pos + 2));
            pos += 4;
            if ext_type == 51 {
                let mut groups = Vec::new();
                let mut share = pos + 2;
                while share < pos + ext_len {
                    groups.push(u16::from_be_bytes([
                        client_hello[share],
                        client_hello[share + 1],
                    ]));
                    share += 4 + u16_at(share + 2);
                }
                return groups;
            }
            pos += ext_len;
        }
        Vec::new()
    }

    #[tokio::test]
    async fn test_tls_offers_hybrid_post_quantum_key_exchange() {
        let listener = TcpListener::bind("127.0.0.1:0").await.unwrap();
        let port = listener.local_addr().unwrap().port();
        let credentials = Credentials::new("fake_key", "fake_secret", None, None, "test");
        let config = DsqlConnectOptionsBuilder::default()
            .pg_connect_options(PgConnectOptions::new().host("127.0.0.1").port(port))
            .region(Region::new("us-east-1"))
            .credentials_provider(SharedCredentialsProvider::new(credentials))
            .build()
            .unwrap();

        let groups = tokio::select! {
            groups = offered_groups(listener) => groups,
            result = connect_with(&config) => panic!("connection ended before the TLS ClientHello: {:?}", result.err()),
        };

        assert_eq!(
            groups.first(),
            Some(&X25519_MLKEM768),
            "first key share is not X25519MLKEM768: {groups:04x?}"
        );
    }
}
