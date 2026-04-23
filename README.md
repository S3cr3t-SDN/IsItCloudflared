<div align="center">

# 🌩️ IsItCloudflared?

**A fast, concurrent Cloudflare IP detection tool**

[![Go Version](https://img.shields.io/badge/Go-1.21%2B-00ADD8?style=for-the-badge&logo=go)](https://golang.org/)
[![License](https://img.shields.io/badge/License-MIT-blue?style=for-the-badge)](LICENSE)
[![Platform](https://img.shields.io/badge/Platform-Windows%20%7C%20Linux%20%7C%20macOS-lightgrey?style=for-the-badge)](https://github.com/S3cr3t-SDN/IsItCloudflared)

[Features](#-features) • [Installation](#-installation) • [Usage](#-usage) • [How It Works](#-how-it-works) • [Contributing](#-contributing)

</div>

---

## 📋 Overview

**IsItCloudflared** is a command-line tool that checks whether domains or URLs are behind Cloudflare's network. It performs DNS lookups and compares resolved IP addresses against Cloudflare's official IP ranges, providing accurate and fast results with concurrent processing.

Perfect for:
- 📊 Asset management and inventory
- 🎯 Penetration testing preparation
- 🔍 Security reconnaissance and bug bounty hunting

---

## ✨ Features

- 🚀 **Fast & Concurrent** - Multi-threaded processing with configurable worker count
- 🌐 **URL Support** - Automatically extracts hostnames from URLs
- 🔍 **Accurate Detection** - Uses official Cloudflare IP ranges (IPv4 & IPv6)
- 💾 **Output Options** - Save results to file for reporting
- 🔄 **Auto-Update IP Ranges** - Fetches latest Cloudflare IP ranges from official sources
- ⚡ **Fallback Support** - Built-in IP ranges if API is unavailable
- 📊 **Summary Statistics** - Get overview of scanned hosts

---

## 📦 Installation

### Build from Source

**Prerequisites:**
- Go 1.21 or higher installed on your system

```bash
# Clone the repository
git clone https://github.com/S3cr3t-SDN/IsItCloudflared.git

# Navigate to the directory
cd IsItCloudflared

# Build the binary
go build -o IsItCloudflared IsItCloudflared.go

# Run the tool
./IsItCloudflared --help
```

---

## 🚀 Usage

### Basic Usage

```bash
# Check a single domain
IsItCloudflared -host cloudflare.com

# Check a URL (hostname is extracted automatically)
IsItCloudflared -host https://example.com/path/to/page

# Check multiple hosts from a file
IsItCloudflared -list hosts.txt

# Save results to a file
IsItCloudflared -list hosts.txt -o results.txt
```

### Advanced Options

```bash
# Use more workers for faster scanning (default: 10)
IsItCloudflared -list large_hosts.txt -workers 50

# Enable verbose output
IsItCloudflared -host example.com -verbose

# Combine all options
IsItCloudflared -list targets.txt -o output.txt -workers 20 -verbose
```

### Command Line Arguments

| Argument | Description |
|----------|-------------|
| `-h, --help` | Show help message and exit |
| `-host <hostname>` | Single host or URL to check |
| `-list <file>` | File containing list of hosts/URLs |
| `-o, -output <file>` | Save results to output file |
| `-w, -workers <num>` | Number of concurrent workers (default: 10) |
| `-v, -verbose` | Enable verbose output |

---

## 📖 Input File Format

The input file supports various formats:

```text
# Comments start with #
cloudflare.com
https://example.com/path
http://another-site.com
github.com
# Blank lines are ignored

stackoverflow.com
```

**Supported formats:**
- Domain names: `example.com`
- Full URLs: `https://example.com/path`
- URLs with ports: `http://example.com:8080`
- Comments: Lines starting with `#`
- Blank lines (ignored)

Everything will be validated

---

## 📸 Output Examples

### Single Host Check

```text
╔═══════════════════════════════════════════════════════════╗
║                     IsItCloudflared?                      ║
║                     @ahmedy_tijani                         ║
╚═══════════════════════════════════════════════════════════╝

[*] Fetching Cloudflare IP ranges...
[+] Loaded 15 IPv4 and 7 IPv6 Cloudflare ranges
[*] Checking 1 host(s)...

HOSTNAME                                 CLOUDFLARE      IP(s)
----------------------------------------------------------------------------------------------------
cloudflare.com                           YES             104.16.133.229 (+1 more)

==================================================
SUMMARY
==================================================
  Total Hosts:     1
  Cloudflare:      1
  Not Cloudflare:  0
==================================================
```

### Multiple Hosts Check

```text
HOSTNAME                                 CLOUDFLARE      IP(s)
----------------------------------------------------------------------------------------------------
cloudflare.com                           YES             104.16.133.229 (+1 more)
www.google.com                           NO              142.251.152.119 (+7 more)
stackoverflow.com                        NO              198.252.206.1
github.com                               NO              140.82.121.3
www.example.com                          YES             104.20.23.154 (+1 more)
invalid-domain-12345.com                 ERROR           DNS lookup failed: lookup invalid-domain-12345.com: no such host
reddit.com                               NO              151.101.129.140 (+3 more)

==================================================
SUMMARY
==================================================
  Total Hosts:     7
  Cloudflare:      2
  Not Cloudflare:  4
  Errors:          1
==================================================
[+] Results saved to: results.txt
```

### Output File Format

```text
HOSTNAME                                 CLOUDFLARE      IP(s)
----------------------------------------------------------------------------------------------------
cloudflare.com                           YES             104.16.133.229 (+1 more)
www.google.com                           NO              142.251.152.119 (+7 more)
stackoverflow.com                        NO              198.252.206.1
github.com                               NO              140.82.121.3
www.example.com                          YES             104.20.23.154 (+1 more)
invalid-domain-12345.com                 ERROR           DNS lookup failed: lookup invalid-domain-12345.com: no such host
reddit.com                               NO              151.101.129.140 (+3 more)
```

---

## ⚙️ How It Works

1. **IP Range Fetching**: Downloads the latest Cloudflare IP ranges from:
   - IPv4: `https://www.cloudflare.com/ips-v4`
   - IPv6: `https://www.cloudflare.com/ips-v6`

2. **Hostname Extraction**: Parses URLs to extract clean hostnames

3. **DNS Resolution**: Performs DNS lookups to resolve all IP addresses for each host

4. **IP Matching**: Checks each resolved IP against Cloudflare's CIDR ranges


### Flow Diagram

```text
┌─────────────────┐
│  Input Source   │
│ (host/file/URL) │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│ Extract Hostname│
│   from URL      │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│   DNS Lookup    │
│  (concurrent)   │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│ Check IP against│
│ Cloudflare Ranges│
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│ Display Results │
│  & Save to File │
└─────────────────┘
```

---

## 🎯 Use Cases

### Bug Bounty Hunting
Quickly identify targets that are protected by Cloudflare, helping you focus your reconnaissance efforts.

```bash
# Scan a list of subdomains
IsItCloudflared -list subdomains.txt -o protected.txt
```

### Infrastructure Analysis
Understand which services in your infrastructure are behind Cloudflare's network.

```bash
# Check your domains
IsItCloudflared -list my-domains.txt -workers 20
```

### Penetration Testing
Prepare for engagements by identifying Cloudflare-protected targets.

```bash
# Identify unprotected targets
cat all-targets.txt | grep -v "YES" > potential-targets.txt
```

---

### Dependencies

The tool uses only Go standard library packages:
- `net` - DNS resolution and IP handling
- `net/http` - HTTP client for fetching IP ranges
- `net/url` - URL parsing
- `sync` - Concurrent processing
- `bufio` - File I/O

No external dependencies required! 🎉

---

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
