package main

type Gate interface {
	ConnectInput()
	ConnectOutput()
	Evaluate()
}

type AND struct {
	input1 *Node
	input2 *Node
	output *Node
}

type OR struct {
	input1 *Node
	input2 *Node
	output *Node
}

type NOT struct {
	input *Node
	output *Node
}

func (a *AND) ConnectInput(nodes ...*Node) {
	if (len(nodes) != 2) {
		panic("Incorrect Number of Input Nodes: AND")
	}	
	a.input1 = nodes[0] 
	a.input2 = nodes[1]
}

func (a *AND) ConnectOutput(node *Node) {
	a.output = node
}

func (a *AND) Evaluate() {
	a.output.Value = a.input1.Value && a.input2.Value
}


func (o *OR) ConnectInput(nodes ...*Node) {
	if (len(nodes) != 2) {
		panic("Incorrect Number of Input Nodes: OR")
	}	
	o.input1 = nodes[0] 
	o.input2 = nodes[1]
}

func (o *OR) ConnectOutput(node *Node) {
	o.output = node
}

func (o *OR) Evaluate() {
	o.output.Value = o.input1.Value || o.input2.Value
}


func (n *NOT) ConnectInput(nodes ...*Node) {
	if (len(nodes) != 1) {
		panic("Incorrect Number of Input Nodes: NOT")
	}	
	n.input = nodes[0]
}

func (n *NOT) ConnectOutput(node *Node) {
	n.output = node
}

func (n *NOT) Evaluate() {
	n.output.Value = !n.input.Value 
}

