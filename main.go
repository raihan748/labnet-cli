package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/raihan748/labnet-cli/pkg/exporter"
	"github.com/raihan748/labnet-cli/pkg/model"
	"github.com/raihan748/labnet-cli/pkg/simulator"
)

func printUsage() {
	fmt.Println("labnet-cli - Declarative NetDevOps Lab Runner & Network Topology Inspector")
	fmt.Println("\nUsage:")
	fmt.Println("  labnet validate <topology.json>                     Validate topology syntax and CIDRs")
	fmt.Println("  labnet trace <topology.json> --from <node> --to <ip> Simulate packet route traversal")
	fmt.Println("  labnet matrix <topology.json>                        Evaluate full reachability matrix")
	fmt.Println("  labnet export-mermaid <topology.json>               Export Markdown Mermaid diagram")
	fmt.Println("  labnet export-netns <topology.json>                 Export Linux netns bash script")
	fmt.Println("\nOptions for trace:")
	fmt.Println("  --from <name>     Source node name")
	fmt.Println("  --to <ip>         Target destination IPv4")
	fmt.Println("  --proto <proto>   Protocol (icmp, tcp, udp) [default: icmp]")
	fmt.Println("  --port <port>     Destination port [default: 0]")
	fmt.Println("  --json            Output raw JSON")
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "validate":
		if len(os.Args) < 3 {
			fmt.Println("Error: missing path to topology file")
			os.Exit(1)
		}
		topo, err := model.LoadTopology(os.Args[2])
		if err != nil {
			fmt.Printf("❌ Validation Failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("✅ Topology '%s' is valid! (%d nodes configured)\n", topo.Name, len(topo.Nodes))

	case "trace":
		traceCmd := flag.NewFlagSet("trace", flag.ExitOnError)
		fromNode := traceCmd.String("from", "", "Source node name")
		toIP := traceCmd.String("to", "", "Target destination IPv4")
		proto := traceCmd.String("proto", "icmp", "Protocol (icmp, tcp, udp)")
		port := traceCmd.Int("port", 0, "Destination port")
		jsonOutput := traceCmd.Bool("json", false, "Output raw JSON")

		if len(os.Args) < 3 {
			fmt.Println("Error: missing path to topology file")
			os.Exit(1)
		}
		filePath := os.Args[2]
		_ = traceCmd.Parse(os.Args[3:])

		if *fromNode == "" || *toIP == "" {
			fmt.Println("Error: --from <node> and --to <ip> are required")
			os.Exit(1)
		}

		topo, err := model.LoadTopology(filePath)
		if err != nil {
			fmt.Printf("❌ Error loading topology: %v\n", err)
			os.Exit(1)
		}

		engine := simulator.NewNetworkEngine(topo)
		sim, err := engine.SimulatePacket(*fromNode, *toIP, *proto, *port)
		if err != nil {
			fmt.Printf("❌ Simulation Error: %v\n", err)
			os.Exit(1)
		}

		if *jsonOutput {
			data, _ := json.MarshalIndent(sim, "", "  ")
			fmt.Println(string(data))
			return
		}

		fmt.Println("\n================================================================================")
		fmt.Printf("  LABNET TRACE: %s -> %s [%s port %d]\n", *fromNode, *toIP, *proto, *port)
		fmt.Println("================================================================================")

		for _, hop := range sim.Hops {
			statusSymbol := "🟢"
			if hop.Action == "drop" {
				statusSymbol = "🔴"
			}
			fmt.Printf("  Hop %02d %s Node: %-14s Interface: %-6s Action: %-9s Reason: %s\n",
				hop.HopIndex, statusSymbol, hop.NodeName, hop.Interface, hop.Action, hop.Reason)
		}
		fmt.Println("--------------------------------------------------------------------------------")
		if sim.Success {
			fmt.Printf("✅ SUCCESS: Packet successfully delivered in %d hop(s)\n\n", sim.TotalHops)
		} else {
			fmt.Printf("❌ FAILED: Packet dropped at hop %d (%s)\n\n", sim.TotalHops, sim.DropReason)
		}

	case "matrix":
		if len(os.Args) < 3 {
			fmt.Println("Error: missing path to topology file")
			os.Exit(1)
		}
		topo, err := model.LoadTopology(os.Args[2])
		if err != nil {
			fmt.Printf("❌ Error loading topology: %v\n", err)
			os.Exit(1)
		}
		engine := simulator.NewNetworkEngine(topo)
		pairs := engine.EvaluateAllMatrix()

		fmt.Println("\n================================================================================")
		fmt.Printf("  LABNET CONNECTIVITY MATRIX: %s\n", topo.Name)
		fmt.Println("================================================================================")
		fmt.Printf("%-16s %-16s %-18s %-15s %-6s\n", "Source Node", "Target Node", "Target IP", "Status", "Hops")
		fmt.Println("--------------------------------------------------------------------------------")
		for _, p := range pairs {
			statusSymbol := "🟢"
			if p.Status != "REACHABLE" {
				statusSymbol = "🔴"
			}
			fmt.Printf("%-16s %-16s %-18s %s %-13s %-6d\n",
				p.FromNode, p.ToNode, p.ToIP, statusSymbol, p.Status, p.Hops)
		}
		fmt.Println()

	case "export-mermaid":
		if len(os.Args) < 3 {
			fmt.Println("Error: missing path to topology file")
			os.Exit(1)
		}
		topo, err := model.LoadTopology(os.Args[2])
		if err != nil {
			fmt.Printf("❌ Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Print(exporter.GenerateMermaid(topo))

	case "export-netns":
		if len(os.Args) < 3 {
			fmt.Println("Error: missing path to topology file")
			os.Exit(1)
		}
		topo, err := model.LoadTopology(os.Args[2])
		if err != nil {
			fmt.Printf("❌ Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Print(exporter.GenerateNetnsScript(topo))

	default:
		printUsage()
		os.Exit(1)
	}
}
