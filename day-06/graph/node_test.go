package graph

import (
	"aoc/utils"
	"testing"
)

func TestNodePrint(t *testing.T) {
	nmap := MakeMap()

	nmap.ProcessInput("7-8")
	utils.CheckString(t, nmap.FindNode("7").String(), "7-8")

}

func TestNodeConnections(t *testing.T) {

	nmap := MakeMap()
	nmap.ProcessInput("5-7,6,2")
	utils.CheckInt(t, nmap.FindNode("5").TotalConnections(), 3)
	utils.CheckInt(t, nmap.FindNode("7").TotalConnections(), 1)
	nmap.ProcessInput("7-8")

	utils.CheckInt(t, nmap.FindNode("8").TotalConnections(), 1)
	utils.CheckInt(t, nmap.FindNode("7").TotalConnections(), 2)

}

func TestRemoveNode(t *testing.T) {
	nmap := MakeMap()
	nmap.ProcessInput("5-7,6,2")
	nmap.ProcessInput("7-8")

	nodeSeven := nmap.FindNode("7")
	utils.CheckInt(t, nodeSeven.TotalConnections(), 2)
	utils.CheckInt(t, nmap.FindNode("8").TotalConnections(), 1)
	utils.CheckInt(t, nmap.FindNode("5").TotalConnections(), 3)

	nmap.Destroy(nodeSeven)
	if nmap.FindNode("7") != nil {
		t.Error("Node should have been deleted")
	}

	utils.CheckInt(t, nmap.FindNode("8").TotalConnections(), 0)
	utils.CheckInt(t, nmap.FindNode("5").TotalConnections(), 2)
}

func TestStructuredClone(t *testing.T) {
	nmap := MakeMap()
	nmap.ProcessInput("5-7,6,2")
	nmap.ProcessInput("7-8")

	utils.CheckInt(t, nmap.Size(), 5)
	utils.CheckInt(t, nmap.FindNode("7").TotalConnections(), 2)
	utils.CheckInt(t, nmap.FindNode("8").TotalConnections(), 1)
	utils.CheckInt(t, nmap.FindNode("5").TotalConnections(), 3)

	clone := nmap.StructuredClone()
	if clone == nmap {
		t.Error("Should have cloned map")
	}

	utils.CheckInt(t, nmap.Size(), 5)
	utils.CheckInt(t, clone.FindNode("7").TotalConnections(), 2)
	utils.CheckInt(t, clone.FindNode("8").TotalConnections(), 1)
	utils.CheckInt(t, clone.FindNode("5").TotalConnections(), 3)

}
