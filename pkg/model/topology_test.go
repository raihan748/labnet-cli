package model_test

import (
	"testing"

	"github.com/raihan748/labnet-cli/pkg/model"
)

func TestValidateEmptyNodeName(t *testing.T) {
	topo := &model.Topology{
		Name: "Test",
		Nodes: []model.Node{
			{Name: "  "},
		},
	}
	if err := model.ValidateTopology(topo); err == nil {
		t.Errorf("Expected error for empty node name")
	}
}

func TestValidateDuplicateNodeName(t *testing.T) {
	topo := &model.Topology{
		Name: "Test",
		Nodes: []model.Node{
			{Name: "NodeA"},
			{Name: "NodeA"},
		},
	}
	if err := model.ValidateTopology(topo); err == nil {
		t.Errorf("Expected error for duplicate node name")
	}
}

func TestValidateInvalidCIDR(t *testing.T) {
	topo := &model.Topology{
		Name: "Test",
		Nodes: []model.Node{
			{
				Name: "NodeA",
				Interfaces: []model.Interface{
					{Name: "eth0", IPNet: "999.999.999.999/24"},
				},
			},
		},
	}
	if err := model.ValidateTopology(topo); err == nil {
		t.Errorf("Expected error for invalid interface CIDR")
	}
}

func TestValidateInvalidRouteCIDR(t *testing.T) {
	topo := &model.Topology{
		Name: "Test",
		Nodes: []model.Node{
			{
				Name: "NodeA",
				Routes: []model.RouteEntry{
					{Destination: "invalid-cidr"},
				},
			},
		},
	}
	if err := model.ValidateTopology(topo); err == nil {
		t.Errorf("Expected error for invalid route CIDR")
	}
}
