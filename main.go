package main

import "fmt"

func xor() {
	/*
	XOR Gate Circuit with labeled Nodes
	
                            o---o
	A---+-------------------|   |
	    |       o---o       |AND|-E-+
	    |   +---|NOT|-C-----|   |   |   o---o
	    |   |   o---o       o---o   +---|   |
	    |   |                           |OR	|-G----
	    |   |   o---o       o---o   +---|   |
	    +-------|NOT|-D-----|   |   |   o---o
                o---o       |AND|-F-+
	B-------+---------------|   |
                            o---o
			
	*/

	A := &Node{Value: true} 
	B := &Node{Value: false}
	C := &Node{Value: false}
	D := &Node{Value: false}
	E := &Node{Value: false}
	F := &Node{Value: false}
	G := &Node{Value: false}

	NotGate1 := &NOT{}
	AndGate1 := &AND{}
	
	NotGate2 := &NOT{}
	AndGate2 := &AND{}
	
	OrGate := &OR{}

	NotGate1.ConnectInput(B)
	NotGate1.ConnectOutput(C)

	AndGate1.ConnectInput(A, C)
	AndGate1.ConnectOutput(E)
	
	NotGate2.ConnectInput(A)
	NotGate2.ConnectOutput(D)
	
	AndGate2.ConnectInput(B, D)
	AndGate2.ConnectOutput(F)

	OrGate.ConnectInput(E, F)
	OrGate.ConnectOutput(G)

	NotGate1.Evaluate()
	NotGate2.Evaluate()
	AndGate1.Evaluate()
	AndGate2.Evaluate()
	OrGate.Evaluate()

	if (G.Value) {
		fmt.Println("1")
	} else {
		fmt.Println("0")
	}
}

func main() {
	xor()
}
