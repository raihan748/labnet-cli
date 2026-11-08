package simulator

import (
	"fmt"
	"net"
	"strings"

	"github.com/raihan748/labnet-cli/pkg/model"
)

type HopTrace struct {
	HopIndex  int    `json:"hop_index"`
	NodeName  string `json:"node_name"`
	Interface string `json:"interface"`
	Action    string `json:"action"` // "forward", "drop", "delivered"
	Reason    string `json:"reason"`
}

type SimulationResult struct {
	Success     bool       `json:"success"`
	SourceNode  string     `json:"source_node"`
	DestIP      string     `json:"dest_ip"`
	Protocol    string     `json:"protocol"`
	DestPort    int        `json:"dest_port"`
	Hops        []HopTrace `json:"hops"`
	DropReason  string     `json:"drop_reason,omitempty"`
	TotalHops   int        `json:"total_hops"`
}

type ConnectivityPair struct {
	FromNode string `json:"from_node"`
	ToNode   string `json:"to_node"`
	ToIP     string `json:"to_ip"`
	Status   string `json:"status"` // "REACHABLE", "DROPPED", "NO_ROUTE"
	Hops     int    `json:"hops"`
}

type NetworkEngine struct {
	Topology *model.Topology
	nodeMap  map[string]*model.Node
}

func NewNetworkEngine(topo *model.Topology) *NetworkEngine {
	nMap := make(map[string]*model.Node)
	for i := range topo.Nodes {
		nMap[topo.Nodes[i].Name] = &topo.Nodes[i]
	}
	return &NetworkEngine{
		Topology: topo,
		nodeMap:  nMap,
	}
}

// SimulatePacket traces a packet from sourceNode to targetIP
func (e *NetworkEngine) SimulatePacket(srcNodeName string, targetIPStr string, proto string, port int) (*SimulationResult, error) {
	srcNode, exists := e.nodeMap[srcNodeName]
	if !exists {
		return nil, fmt.Errorf("source node '%s' not found in topology", srcNodeName)
	}

	targetIP := net.ParseIP(targetIPStr)
	if targetIP == nil {
		return nil, fmt.Errorf("invalid destination IP '%s'", targetIPStr)
	}

	result := &SimulationResult{
		SourceNode: srcNodeName,
		DestIP:     targetIPStr,
		Protocol:   strings.ToLower(proto),
		DestPort:   port,
		Hops:       make([]HopTrace, 0),
	}

	currentNode := srcNode
	maxHops := 32
	visitedHops := make(map[string]int)

	for hopCount := 1; hopCount <= maxHops; hopCount++ {
		// 1. Check if packet reached destination interface on this node
		for _, iface := range currentNode.Interfaces {
			if iface.IPNet != "" {
				ip, _, err := net.ParseCIDR(iface.IPNet)
				if err == nil && ip.Equal(targetIP) {
					// Check inbound firewall rules
					if dropped, reason := e.checkFirewall(currentNode, proto, port); dropped {
						result.Hops = append(result.Hops, HopTrace{
							HopIndex:  hopCount,
							NodeName:  currentNode.Name,
							Interface: iface.Name,
							Action:    "drop",
							Reason:    fmt.Sprintf("Firewall DROP: %s", reason),
						})
						result.Success = false
						result.DropReason = reason
						result.TotalHops = hopCount
						return result, nil
					}

					result.Hops = append(result.Hops, HopTrace{
						HopIndex:  hopCount,
						NodeName:  currentNode.Name,
						Interface: iface.Name,
						Action:    "delivered",
						Reason:    "Packet delivered to local interface",
					})
					result.Success = true
					result.TotalHops = hopCount
					return result, nil
				}
			}
		}

		// 2. Route Lookup using Longest Prefix Match (LPM)
		route := e.lookupLPM(currentNode, targetIP)
		if route == nil {
			result.Hops = append(result.Hops, HopTrace{
				HopIndex: hopCount,
				NodeName: currentNode.Name,
				Action:   "drop",
				Reason:   "No route to host (Network Unreachable)",
			})
			result.Success = false
			result.DropReason = "No route to host"
			result.TotalHops = hopCount
			return result, nil
		}

		// 3. Find outgoing interface
		var outIface *model.Interface
		for i := range currentNode.Interfaces {
			if currentNode.Interfaces[i].Name == route.Interface {
				outIface = &currentNode.Interfaces[i]
				break
			}
		}

		if outIface == nil {
			result.Hops = append(result.Hops, HopTrace{
				HopIndex: hopCount,
				NodeName: currentNode.Name,
				Action:   "drop",
				Reason:   fmt.Sprintf("Interface '%s' specified in route not found", route.Interface),
			})
			result.Success = false
			result.DropReason = "Invalid interface"
			result.TotalHops = hopCount
			return result, nil
		}

		// 4. Check firewall
		if dropped, reason := e.checkFirewall(currentNode, proto, port); dropped {
			result.Hops = append(result.Hops, HopTrace{
				HopIndex:  hopCount,
				NodeName:  currentNode.Name,
				Interface: outIface.Name,
				Action:    "drop",
				Reason:    fmt.Sprintf("Firewall DROP: %s", reason),
			})
			result.Success = false
			result.DropReason = reason
			result.TotalHops = hopCount
			return result, nil
		}

		// 5. Follow LinkTo peer
		if outIface.LinkTo == "" {
			result.Hops = append(result.Hops, HopTrace{
				HopIndex:  hopCount,
				NodeName:  currentNode.Name,
				Interface: outIface.Name,
				Action:    "drop",
				Reason:    "Interface is not connected to any link",
			})
			result.Success = false
			result.DropReason = "Interface not linked"
			result.TotalHops = hopCount
			return result, nil
		}

		parts := strings.Split(outIface.LinkTo, ":")
		peerNodeName := parts[0]
		peerNode, peerExists := e.nodeMap[peerNodeName]
		if !peerExists {
			result.Hops = append(result.Hops, HopTrace{
				HopIndex:  hopCount,
				NodeName:  currentNode.Name,
				Interface: outIface.Name,
				Action:    "drop",
				Reason:    fmt.Sprintf("Peer node '%s' does not exist", peerNodeName),
			})
			result.Success = false
			result.DropReason = "Dangling link peer"
			result.TotalHops = hopCount
			return result, nil
		}

		hopKey := fmt.Sprintf("%s->%s", currentNode.Name, peerNodeName)
		visitedHops[hopKey]++
		if visitedHops[hopKey] > 2 {
			result.Hops = append(result.Hops, HopTrace{
				HopIndex: hopCount,
				NodeName: currentNode.Name,
				Action:   "drop",
				Reason:   "Routing Loop Detected! Packet TTL Exceeded",
			})
			result.Success = false
			result.DropReason = "Routing Loop Detected"
			result.TotalHops = hopCount
			return result, nil
		}

		result.Hops = append(result.Hops, HopTrace{
			HopIndex:  hopCount,
			NodeName:  currentNode.Name,
			Interface: outIface.Name,
			Action:    "forward",
			Reason:    fmt.Sprintf("Forwarding via %s towards %s", outIface.Name, peerNodeName),
		})

		currentNode = peerNode
	}

	result.Success = false
	result.DropReason = "TTL Exceeded (> 32 hops)"
	result.TotalHops = maxHops
	return result, nil
}

func (e *NetworkEngine) lookupLPM(n *model.Node, destIP net.IP) *model.RouteEntry {
	var bestMatch *model.RouteEntry
	maxPrefixLen := -1

	// Check directly connected subnets on interfaces first
	for _, iface := range n.Interfaces {
		if iface.IPNet != "" {
			_, ipnet, err := net.ParseCIDR(iface.IPNet)
			if err == nil && ipnet.Contains(destIP) {
				ones, _ := ipnet.Mask.Size()
				if ones > maxPrefixLen {
					maxPrefixLen = ones
					bestMatch = &model.RouteEntry{
						Destination: iface.IPNet,
						NextHop:     "direct",
						Interface:   iface.Name,
						Metric:      0,
					}
				}
			}
		}
	}

	// Check static routes
	for i := range n.Routes {
		r := &n.Routes[i]
		_, ipnet, err := net.ParseCIDR(r.Destination)
		if err == nil && ipnet.Contains(destIP) {
			ones, _ := ipnet.Mask.Size()
			if ones > maxPrefixLen {
				maxPrefixLen = ones
				bestMatch = r
			}
		}
	}

	return bestMatch
}

func (e *NetworkEngine) checkFirewall(n *model.Node, proto string, port int) (bool, string) {
	for _, rule := range n.FirewallRules {
		protoMatch := rule.Protocol == "any" || strings.EqualFold(rule.Protocol, proto)
		portMatch := rule.DestPort == 0 || rule.DestPort == port

		if protoMatch && portMatch {
			if rule.Action == model.ActionDrop {
				desc := rule.Description
				if desc == "" {
					desc = fmt.Sprintf("Rule drops %s port %d", rule.Protocol, rule.DestPort)
				}
				return true, desc
			}
		}
	}
	return false, ""
}

// EvaluateAllMatrix tests reachability across all hosts
func (e *NetworkEngine) EvaluateAllMatrix() []ConnectivityPair {
	var pairs []ConnectivityPair

	for _, src := range e.Topology.Nodes {
		for _, dst := range e.Topology.Nodes {
			if src.Name == dst.Name {
				continue
			}
			for _, dstIface := range dst.Interfaces {
				if dstIface.IPNet == "" {
					continue
				}
				ip, _, err := net.ParseCIDR(dstIface.IPNet)
				if err != nil {
					continue
				}

				sim, _ := e.SimulatePacket(src.Name, ip.String(), "icmp", 0)
				status := "NO_ROUTE"
				hops := 0
				if sim != nil {
					hops = sim.TotalHops
					if sim.Success {
						status = "REACHABLE"
					} else if strings.Contains(sim.DropReason, "Firewall") {
						status = "FIREWALL_DROP"
					} else if strings.Contains(sim.DropReason, "Loop") {
						status = "ROUTING_LOOP"
					}
				}

				pairs = append(pairs, ConnectivityPair{
					FromNode: src.Name,
					ToNode:   dst.Name,
					ToIP:     ip.String(),
					Status:   status,
					Hops:     hops,
				})
			}
		}
	}
	return pairs
}
