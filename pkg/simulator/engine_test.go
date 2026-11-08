package simulator_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/raihan748/labnet-cli/pkg/exporter"
	"github.com/raihan748/labnet-cli/pkg/model"
	"github.com/raihan748/labnet-cli/pkg/simulator"
)

func getSampleTopology(t *testing.T) *model.Topology {
	path := filepath.Join("..", "..", "examples", "campus_lab.json")
	topo, err := model.LoadTopology(path)
	if err != nil {
		t.Fatalf("Failed to load sample topology: %v", err)
	}
	return topo
}

func TestSuccessfulPacketTrace(t *testing.T) {
	topo := getSampleTopology(t)
	engine := simulator.NewNetworkEngine(topo)

	// Trace from Student-PC (192.168.10.50) to WebServer (172.16.0.80)
	res, err := engine.SimulatePacket("Student-PC", "172.16.0.80", "icmp", 0)
	if err != nil {
		t.Fatalf("Simulation returned error: %v", err)
	}

	if !res.Success {
		t.Fatalf("Expected simulation success, got drop: %s", res.DropReason)
	}

	if res.TotalHops < 3 {
		t.Errorf("Expected at least 3 hops, got %d", res.TotalHops)
	}
}

func TestFirewallBlock(t *testing.T) {
	topo := getSampleTopology(t)
	engine := simulator.NewNetworkEngine(topo)

	// Telnet port 23 should be dropped by WebServer firewall
	res, err := engine.SimulatePacket("Student-PC", "172.16.0.80", "tcp", 23)
	if err != nil {
		t.Fatalf("Simulation returned error: %v", err)
	}

	if res.Success {
		t.Fatalf("Expected port 23 to be blocked by firewall, but succeeded")
	}

	if !strings.Contains(res.DropReason, "Telnet") {
		t.Errorf("Expected drop reason to mention Telnet, got: %s", res.DropReason)
	}
}

func TestFirewallAllowedPort(t *testing.T) {
	topo := getSampleTopology(t)
	engine := simulator.NewNetworkEngine(topo)

	// HTTP port 80 should be allowed
	res, err := engine.SimulatePacket("Student-PC", "172.16.0.80", "tcp", 80)
	if err != nil {
		t.Fatalf("Simulation returned error: %v", err)
	}

	if !res.Success {
		t.Fatalf("Expected port 80 to pass firewall, got drop: %s", res.DropReason)
	}
}

func TestUnreachableRoute(t *testing.T) {
	topo := getSampleTopology(t)
	engine := simulator.NewNetworkEngine(topo)

	// Target IP 11.22.33.44 is not in any routing table of Core-Router
	res, err := engine.SimulatePacket("Core-Router", "11.22.33.44", "icmp", 0)
	if err != nil {
		t.Fatalf("Simulation error: %v", err)
	}

	if res.Success {
		t.Fatalf("Expected drop due to missing route, but simulation succeeded")
	}
}

func TestRoutingLoopDetection(t *testing.T) {
	loopTopo := &model.Topology{
		Name: "LoopTest",
		Nodes: []model.Node{
			{
				Name: "RouterA",
				Type: model.NodeRouter,
				Interfaces: []model.Interface{
					{Name: "eth0", IPNet: "10.0.0.1/30", LinkTo: "RouterB:eth0"},
				},
				Routes: []model.RouteEntry{
					{Destination: "192.168.0.0/16", NextHop: "10.0.0.2", Interface: "eth0"},
				},
			},
			{
				Name: "RouterB",
				Type: model.NodeRouter,
				Interfaces: []model.Interface{
					{Name: "eth0", IPNet: "10.0.0.2/30", LinkTo: "RouterA:eth0"},
				},
				Routes: []model.RouteEntry{
					{Destination: "192.168.0.0/16", NextHop: "10.0.0.1", Interface: "eth0"},
				},
			},
		},
	}

	engine := simulator.NewNetworkEngine(loopTopo)
	res, err := engine.SimulatePacket("RouterA", "192.168.5.5", "icmp", 0)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if res.Success {
		t.Fatalf("Expected loop failure, but reported success")
	}

	if !strings.Contains(res.DropReason, "Loop") {
		t.Errorf("Expected loop drop reason, got: %s", res.DropReason)
	}
}

func TestMermaidExporter(t *testing.T) {
	topo := getSampleTopology(t)
	mermaid := exporter.GenerateMermaid(topo)

	if !strings.Contains(mermaid, "flowchart LR") {
		t.Errorf("Expected mermaid header")
	}
	if !strings.Contains(mermaid, "Student-PC") {
		t.Errorf("Expected Student-PC node in diagram")
	}
}

func TestNetnsExporter(t *testing.T) {
	topo := getSampleTopology(t)
	script := exporter.GenerateNetnsScript(topo)

	if !strings.Contains(script, "#!/bin/bash") {
		t.Errorf("Expected bash shebang")
	}
	if !strings.Contains(script, "ip netns add Core-Router") {
		t.Errorf("Expected netns add command")
	}
	if !strings.Contains(script, "sysctl -w net.ipv4.ip_forward=1") {
		t.Errorf("Expected ip_forward sysctl")
	}
}

func TestConnectivityMatrix(t *testing.T) {
	topo := getSampleTopology(t)
	engine := simulator.NewNetworkEngine(topo)
	pairs := engine.EvaluateAllMatrix()

	if len(pairs) == 0 {
		t.Errorf("Expected connectivity matrix pairs")
	}
}
