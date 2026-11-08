package model

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strings"
)

type NodeType string

const (
	NodeRouter NodeType = "router"
	NodeSwitch NodeType = "switch"
	NodeHost   NodeType = "host"
	NodeServer NodeType = "server"
)

type Interface struct {
	Name    string `json:"name"`
	IPNet   string `json:"ip_net"` // e.g. "192.168.10.1/24"
	MAC     string `json:"mac,omitempty"`
	LinkTo  string `json:"link_to,omitempty"` // "NodeB:eth0"
}

type RouteEntry struct {
	Destination string `json:"destination"` // "0.0.0.0/0" or "10.0.0.0/8"
	NextHop     string `json:"next_hop"`    // "192.168.10.254" or "direct"
	Interface   string `json:"interface"`   // "eth0"
	Metric      int    `json:"metric"`
}

type FirewallAction string

const (
	ActionAllow FirewallAction = "allow"
	ActionDrop  FirewallAction = "drop"
)

type FirewallRule struct {
	Action      FirewallAction `json:"action"`
	Protocol    string         `json:"protocol"` // "tcp", "udp", "icmp", "any"
	DestPort    int            `json:"dest_port,omitempty"`
	SourceNet   string         `json:"source_net,omitempty"`
	Description string         `json:"description,omitempty"`
}

type Node struct {
	Name          string         `json:"name"`
	Type          NodeType       `json:"type"`
	Interfaces    []Interface    `json:"interfaces"`
	Routes        []RouteEntry   `json:"routes,omitempty"`
	FirewallRules []FirewallRule `json:"firewall_rules,omitempty"`
}

type Topology struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Nodes       []Node `json:"nodes"`
}

func LoadTopology(filePath string) (*Topology, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read topology file: %w", err)
	}

	var topo Topology
	if err := json.Unmarshal(data, &topo); err != nil {
		return nil, fmt.Errorf("failed to parse JSON topology: %w", err)
	}

	if err := ValidateTopology(&topo); err != nil {
		return nil, fmt.Errorf("topology validation failed: %w", err)
	}

	return &topo, nil
}

func ValidateTopology(topo *Topology) error {
	nodeMap := make(map[string]bool)

	for _, n := range topo.Nodes {
		if strings.TrimSpace(n.Name) == "" {
			return fmt.Errorf("node with empty name found")
		}
		if nodeMap[n.Name] {
			return fmt.Errorf("duplicate node name: %s", n.Name)
		}
		nodeMap[n.Name] = true

		for _, iface := range n.Interfaces {
			if iface.IPNet != "" {
				_, _, err := net.ParseCIDR(iface.IPNet)
				if err != nil {
					return fmt.Errorf("node %s invalid IPNet '%s': %w", n.Name, iface.IPNet, err)
				}
			}
		}

		for _, r := range n.Routes {
			_, _, err := net.ParseCIDR(r.Destination)
			if err != nil {
				return fmt.Errorf("node %s invalid route destination '%s': %w", n.Name, r.Destination, err)
			}
		}
	}
	return nil
}
