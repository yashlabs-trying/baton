# Behind a reverse proxy

A reverse proxy in front of Baton typically terminates TLS, keeps `/metrics`
private and adds an access log (Baton logs failures only). Baton can also
terminate TLS itself (`server.tls_cert_file` / `tls_key_file`).

Streaming responses need two proxy settings: **no response buffering** and
**long read timeouts** (agent turns can stream for minutes). Baton sends
`X-Accel-Buffering: no` on streams, which nginx honours.

## nginx

```nginx
upstream baton { server 127.0.0.1:8080; keepalive 64; }

server {
    listen 443 ssl http2;
    server_name baton.example.com;
    ssl_certificate     /etc/ssl/baton.crt;
    ssl_certificate_key /etc/ssl/baton.key;

    client_max_body_size 8m;            # match server.max_body_bytes

    location /metrics { deny all; }     # scrape Baton directly from the private network

    location / {
        proxy_pass http://baton;
        proxy_http_version 1.1;
        proxy_set_header Connection "";
        proxy_set_header Host $host;
        proxy_set_header X-Request-ID $request_id;
        proxy_buffering off;
        proxy_read_timeout 900s;
        proxy_send_timeout 900s;
    }
}
```

## Caddy

```caddy
baton.example.com {
    @metrics path /metrics
    respond @metrics 403

    reverse_proxy 127.0.0.1:8080 {
        flush_interval -1
        transport http {
            read_timeout 15m
        }
    }
}
```

## Notes

- Keep Baton on `127.0.0.1` (or a private interface) when a proxy is in front.
- Baton's rate limits are keyed by credential tenant, not client IP, so
  proxying does not merge clients into one bucket.
- If the proxy also retries upstream errors, disable that for `POST`: Baton
  already tells clients whether a retry is safe (`X-Baton-Dispatch`).
- These snippets are provided as starting points; they were not part of the
  release verification.
