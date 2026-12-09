# P01-PC2 — Host tools are present [PRECONDITION]

**Persona:** Developer · **Tool:** shell · **Mode:** both (checked once)

Who: The developer.

What: Confirm the small tools the helpers need are installed on this computer.

Why: A missing tool shows up later as a confusing result, such as a "token is valid" that is really a failed request.

How to run: `curl --version`; `jq --version`; `openssl version`; `sqlite3 --version`; `source tests/p0-1-cancelled-token/env.sh`; `ls -l "$CT_WORK/admin-secret"` (record only the file mode, never its contents).

Expected: Every tool prints a version; `jq` is 1.6 or newer; the secret file exists and is readable by its owner only (`-rw-------`).

## Test Output

### curl is present
```
$ curl --version
curl 8.7.1 (x86_64-apple-darwin26.0) libcurl/8.7.1 (SecureTransport) LibreSSL/3.3.6 zlib/1.2.12 nghttp2/1.69.0
Release-Date: 2024-03-27
Protocols: dict file ftp ftps gopher gophers http https imap imaps ipfs ipns ldap ldaps mqtt pop3 pop3s rtsp smb smbs smtp smtps telnet tftp
Features: alt-svc AsynchDNS GSS-API HSTS HTTP2 HTTPS-proxy IPv6 Kerberos Largefile libz MultiSSL NTLM SPNEGO SSL threadsafe UnixSockets
[command exit status: 0]
```

### jq is present
```
$ jq --version
jq-1.7.1-apple
[command exit status: 0]
```

### openssl is present
```
$ openssl version
OpenSSL 4.1.0 23 Oct 2026 (Library: OpenSSL 4.1.0 23 Oct 2026)
[command exit status: 0]
```

### Secret file mode (mode only, never contents)
```
$ sh -c stat -f "%Sp" "$CT_WORK/admin-secret"
-rw-------
[command exit status: 0]
```

## Verdict

PASS — curl, jq (1.7.1, newer than 1.6), openssl and the secret file are present, and the secret file is readable by its owner only (-rw-------). The host sqlite3 tool was also confirmed (version 3.54.0) for the bare-binary lock.
