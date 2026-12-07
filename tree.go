package main

import "fmt"



type TreeNode struct {
	parent   *TreeNode
	children []*TreeNode
	name     string
}
type Item struct {
	id     int
	parent int
	name   string
}


func recordToNode(re *Item) *TreeNode {
	node := new(TreeNode)
	node.name = re.name
	return node
}

func buildTree(records []*Item) *TreeNode {

	mp := make(map[int]*TreeNode)
	var root *TreeNode
	for _, it := range records {
		mp[it.id] = recordToNode(it)

	}

	for _, currentItem := range records {
		currentNode := mp[currentItem.id]
		if currentItem.parent == -1 {
			root = currentNode
		}
		for _, it := range records {
			if it.parent == currentItem.id {
				currentNode.children = append(currentNode.children, mp[it.id])
			}

		}
	}
	return root
}
func PrintTree(node *TreeNode, level int) {
	if node == nil {
		return
	}

	for i := 0; i < level; i++ {
		fmt.Print("  ")
	}

	fmt.Println(node.name)

	for _, child := range node.children {
		PrintTree(child, level+1)
	}
}
func main() {
	records := []*Item{
		{id: 0, parent: -1, name: "全文"},
		{id: 1, parent: 0, name: "1.标题1"},
		{id: 2, parent: 0, name: "2.标题2"},
		{id: 3, parent: 1, name: "1.1 标题"},
		{id: 4, parent: 3, name: "2.1 标题"},
		// {id: 5, parent: 4, name: "2.2 标题"},
		// {id: 6, parent: 5, name: "2.3 标题"},
		// {id: 7, parent: 6, name: "2.4 标题"},
	}
	root := buildTree(records)
    PrintTree(root,0)
}