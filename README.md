# DNS data exfiltration (demo)

This repository is a **small educational demo** in Go: a DNS server that receives data encoded in **query names**, plus a client that sends a PNG (here, a QR code) in those queries. It shows how **DNS can carry covert payloads** without opening extra ports or unusual protocols.

![Demo](demo.png)

## A simple scenario (AWS)

Suppose your **AWS account is compromised** (leaked credentials, a backdoored instance). You have **locked down outbound traffic** with a firewall: no arbitrary HTTP/HTTPS, SSH to the internet, and so on — but **DNS is still allowed** so instances in the VPC can resolve names.

If you have **no DNS-focused controls** (no filtering, no tunnel monitoring, no blocking of suspicious zones), an attacker can **embed sensitive data in domain names** (for example long hex strings in subdomains) and send queries to a **DNS server they control**. Data can still **leave the network** even though you thought “everything external” was blocked.

Real attacks are more sophisticated (encryption, rate, evasion). This demo keeps it plain: **bytes → hex in labels → reassemble a PNG file**.

## What this kind of attack is (short)

- DNS is almost always **allowed** because name resolution is required.
- Attackers can **hide data in names** (or other query fields); each lookup leaks a small slice.
- **Bandwidth is low**, but enough to exfiltrate secrets if DNS is not watched.
- Defenders often rely on **DNS monitoring**, tunnel detection, resolver policy, and similar controls.

## What this code does

1. **Client:** Builds a QR PNG, splits it into chunks, and sends **A** queries for names like `q.<session>.<seq>.<hex>.exfil.local`.
2. **Server:** Parses each query, buffers by session, reassembles the PNG, and tries to **display the image in the terminal** (Kitty graphics, `chafa`, or iTerm2/WezTerm-style inline images).

## Requirements

- [Go](https://go.dev/) 1.22+
- Optional: [chafa](https://hpjansson.org/chafa/) for character-based previews in plain terminals

## How to run

The default listen address is **`:15353`** (UDP and TCP) to avoid clashing with **mDNS** on port **5353**.

**Terminal 1 — receiver (DNS server):**

```bash
go run ./cmd/exfil -server
```

**Terminal 2 — sender (client):**

```bash
go run ./cmd/exfil -client -resolver 127.0.0.1:15353 -text "Your QR payload text"
```

Useful flags:

| Flag | Role |
|------|------|
| `-listen` | Server bind address (default `:15353`) |
| `-zone` | Zone suffix in names (default `exfil.local`; client must match) |
| `-resolver` | Client: DNS server address (default `127.0.0.1:15353`) |
| `-text` | Client: string encoded in the QR code |

Build a binary:

```bash
go build -o exfil ./cmd/exfil
./exfil -server
# ./exfil -client -resolver 127.0.0.1:15353
```

Run tests:

```bash
go test ./...
```

## Legal and ethical use

Use this only in **authorized** environments: labs, learning, and permitted tests. Do not use it to exfiltrate data without permission.
