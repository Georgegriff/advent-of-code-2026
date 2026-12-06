package graph

import (
	"fmt"
	"log"
	"strings"
)

type Node struct {
	ID          string
	Connections map[string]*Node
}

func (n *Node) AddConnection(c *Node) {
	n.Connections[c.ID] = c
}

func (n *Node) TotalConnections() int {
	return len(n.Connections)
}

func (n *Node) String() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%s-", n.ID))

	var connectionIds []string

	for _, c := range n.Connections {
		connectionIds = append(connectionIds, c.ID)
	}
	sb.WriteString(strings.Join(connectionIds, ","))
	return sb.String()
}

type NodeMap struct {
	nodes map[string]*Node
}

func MakeMap() *NodeMap {
	nodesMap := make(map[string]*Node)
	return &NodeMap{nodes: nodesMap}
}

func (n *NodeMap) Size() int {
	return len(n.nodes)
}

func (n *NodeMap) FindNode(id string) *Node {
	return n.nodes[id]
}

func (nodeMap *NodeMap) Create(id string, connectedIds []string) *Node {
	// take a node and make sure all its connections are connected up

	connections := make(map[string]*Node)
	newNode := nodeMap.FindNode(id)
	if newNode == nil {
		newNode = &Node{
			ID:          id,
			Connections: connections,
		}
	}
	nodeMap.nodes[newNode.ID] = newNode
	for _, connectionNodeId := range connectedIds {
		connectionNode := nodeMap.FindNode(connectionNodeId)
		if connectionNode == nil {
			connectionNode = nodeMap.Create(connectionNodeId, []string{newNode.ID})
		} else {
			connectionNode.AddConnection(newNode)
		}
		newNode.AddConnection(connectionNode)
	}
	return newNode
}

func (n *NodeMap) Destroy(node *Node) {
	inMapNode := n.FindNode(node.ID)
	if inMapNode == nil {
		// not in map
		return
	}
	delete(n.nodes, node.ID)
	for _, connectedNode := range node.Connections {
		delete(connectedNode.Connections, node.ID)
	}
}

func (nodeMap *NodeMap) ProcessInput(input string) {
	parts := strings.Split(input, "-")
	if len(parts) != 2 {
		log.Fatal("Invalid format")
	}
	nodeId := parts[0]
	connectionIdStr := parts[1]
	connectionIds := strings.Split(connectionIdStr, ",")
	nodeMap.Create(nodeId, connectionIds)
}

func (n *NodeMap) StructuredClone() *NodeMap {
	newMap := MakeMap()
	for _, node := range n.nodes {
		newMap.ProcessInput(node.String())
	}

	return newMap
}

func (n *NodeMap) FindMinConnections() []*Node {
	var mins []*Node

	min := 0
	for _, node := range n.nodes {

		if node.TotalConnections() < min || min == 0 {
			min = node.TotalConnections()
		}
	}
	for _, node := range n.nodes {
		if node.TotalConnections() == min {
			mins = append(mins, node)
		}
	}
	return mins
}

func (n *NodeMap) FindMiddlePoint() *Node {
	clone := n.StructuredClone()

	for clone.Size() > 1 {
		// mapSize := clone.Size()
		// fmt.Print(mapSize)
		// remove the nodes with the least connections
		mins := clone.FindMinConnections()
		for _, node := range mins {
			// nodeId := node.ID
			// fmt.Printf("Destroying node: %s", nodeId)
			clone.Destroy(node)
		}
	}

	var middlePoint *Node
	for _, node := range clone.nodes {
		middlePoint = node
	}

	return n.FindNode(middlePoint.ID)
}
