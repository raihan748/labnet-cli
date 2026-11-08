# labnet-cli 🌐🛠️

> **Declarative NetDevOps Lab Runner & Network Topology Inspector.**  
> *Bridging Computer & Network Engineering (TKJ) and Software Engineering (RPL).*

[![Go Version](https://img.shields.io/badge/Go-1.26-blue?style=flat-square&logo=go)](https://golang.org)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg?style=flat-square)](LICENSE)
[![Tests](https://img.shields.io/badge/Tests-12%2F12%20Passed-brightgreen?style=flat-square)]()

---

## 🌟 Overview

`labnet-cli` is a lightweight NetDevOps tool that models, verifies, simulates, and provisions virtual multi-hop network topologies using simple declarative JSON schemas.

Instead of needing heavy network simulation suites (like GNS3, Cisco Packet Tracer, or EVE-NG) just to test routing logic and firewall policies, `labnet-cli` executes hop-by-hop packet routing simulations, detects routing loops, evaluates firewall rules, and auto-generates executable Linux `ip netns` bash scripts for real production testbeds.

```
   __          __          _   __     __ 
  / /   ____ _/ /_  ____  / | / /__  / /_
 / /   / __ `/ __ \/ __ \/  |/ / _ \/ __/
/ /___/ /_/ / /_/ / / / / /|  /  __/ /_  
/_____/\__,_/_.___/_/ /_/_/ |_/\___/\__/  
 Declarative NetDevOps Topology Runner
```

---

## ✨ Features

- **Declarative Topology Specification**: Define multi-router, switch, host, and server topologies with IP subnets, CIDRs, static routes, and firewall rules in structured JSON.
- **Hop-by-Hop Packet Traversal Simulator**:
  - Longest Prefix Match (LPM) routing engine.
  - Multi-hop path tracing from source node to destination IP with port and protocol filtering (`icmp`, `tcp`, `udp`).
  - Automatic detection of routing loops and TTL limits.
  - Granular firewall rule evaluation at each node (allow/drop).
- **All-Pairs Connectivity Matrix**: Run full-mesh connectivity checks across all nodes to verify reachability before deploying configurations.
- **One-Click Linux `netns` Script Exporter**:
  - Auto-generate bash scripts that build Linux Network Namespaces (`ip netns`), `veth` virtual ethernet pairs, IP address assignments, sysctl IP forwarding, and static routes.
- **Markdown Mermaid Exporter**:
  - Instantly export visual network architecture diagrams directly into GitHub READMEs.

---

## 🚀 Installation & Usage

### 1. Build from Source
```bash
git clone https://github.com/raihan748/labnet-cli.git
cd labnet-cli
go build -o labnet main.go
```

### 2. Validate Topology Syntax
```bash
./labnet validate examples/campus_lab.json
```
**Output:**
```
✅ Topology 'SMK-Telkom-Campus-Lab' is valid! (4 nodes configured)
```

### 3. Trace Packet Traversal Across Virtual Routers
Simulate an HTTP request from Student PC to the campus WebServer:
```bash
./labnet trace examples/campus_lab.json --from Student-PC --to 172.16.0.80 --proto tcp --port 80
```
**Output:**
```
================================================================================
  LABNET TRACE: Student-PC -> 172.16.0.80 [tcp port 80]
================================================================================
  Hop 01 🟢 Node: Student-PC     Interface: eth0   Action: forward   Reason: Forwarding via eth0 towards Core-Router
  Hop 02 🟢 Node: Core-Router    Interface: eth1   Action: forward   Reason: Forwarding via eth1 towards Edge-Router
  Hop 03 🟢 Node: Edge-Router    Interface: eth1   Action: forward   Reason: Forwarding via eth1 towards WebServer
  Hop 04 🟢 Node: WebServer      Interface: eth0   Action: delivered Reason: Packet delivered to local interface
--------------------------------------------------------------------------------
✅ SUCCESS: Packet successfully delivered in 4 hop(s)
```

### 4. Evaluate Firewall Security Policy
Test if Telnet port 23 is properly blocked:
```bash
./labnet trace examples/campus_lab.json --from Student-PC --to 172.16.0.80 --proto tcp --port 23
```
**Output:**
```
  Hop 04 🔴 Node: WebServer      Interface: eth0   Action: drop      Reason: Firewall DROP: Telnet port 23 blocked by security policy
--------------------------------------------------------------------------------
❌ FAILED: Packet dropped at hop 4 (Telnet port 23 blocked by security policy)
```

### 5. Export to Linux `netns` Bash Script
```bash
./labnet export-netns examples/campus_lab.json > setup_lab.sh
chmod +x setup_lab.sh
sudo ./setup_lab.sh
```

---

## 🧪 Testing

Run the automated test suite:
```bash
go test -v ./...
```

---

## 📄 License

Licensed under the [MIT License](LICENSE).
Created with pride by [Raihan](https://github.com/raihan748) (SMK Telkom Makassar).
