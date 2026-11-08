package exporter

import (
	"fmt"
	"strings"

	"github.com/raihan748/labnet-cli/pkg/model"
)

// GenerateMermaid outputs a Markdown Mermaid graph diagram of the topology
func GenerateMermaid(topo *model.Topology) string {
	var sb strings.Builder
	sb.WriteString("```mermaid\n")
	sb.WriteString("flowchart LR\n")
	sb.WriteString(fmt.Sprintf("    %% Topology: %s\n", topo.Name))

	// Define nodes with styling based on type
	for _, n := range topo.Nodes {
		var icon string
		switch n.Type {
		case model.NodeRouter:
			icon = "[/ 🌐 Router: "
		case model.NodeSwitch:
			icon = "[⚡ Switch: "
		case model.NodeServer:
			icon = "[(🗄️ Server: "
		default:
			icon = "[💻 Host: "
		}

		closeChar := "]"
		if n.Type == model.NodeRouter {
			closeChar = " /]"
		} else if n.Type == model.NodeServer {
			closeChar = " )]"
		}

		sb.WriteString(fmt.Sprintf("    %s%s%s%s\n", n.Name, icon, n.Name, closeChar))
	}

	sb.WriteString("\n    %% Links between interfaces\n")
	createdLinks := make(map[string]bool)

	for _, n := range topo.Nodes {
		for _, iface := range n.Interfaces {
			if iface.LinkTo != "" {
				parts := strings.Split(iface.LinkTo, ":")
				targetNode := parts[0]
				targetIface := ""
				if len(parts) > 1 {
					targetIface = parts[1]
				}

				// Deduplicate bidirectional links
				key1 := fmt.Sprintf("%s-%s", n.Name, targetNode)
				key2 := fmt.Sprintf("%s-%s", targetNode, n.Name)
				if createdLinks[key1] || createdLinks[key2] {
					continue
				}
				createdLinks[key1] = true

				label := fmt.Sprintf("%s (%s) <--> %s (%s)", iface.Name, iface.IPNet, targetIface, "")
				sb.WriteString(fmt.Sprintf("    %s ---|\"%s\"| %s\n", n.Name, label, targetNode))
			}
		}
	}

	sb.WriteString("```\n")
	return sb.String()
}
