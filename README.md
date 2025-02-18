[![Review Assignment Due Date](https://classroom.github.com/assets/deadline-readme-button-22041afd0340ce965d47ae6ef1cefeee28c7c493a6346c4f15d667ab976d596c.svg)](https://classroom.github.com/a/WcMmAy8i)
# Assignment 1: Simulation of Combinational Logic Circuits

## Objective

The goal of this assignment is to develop a simple combinational logic simulator using the Go programming language. This project serves as an introduction to both Go programming and computer architecture simulation, helping you build a fundamental understanding of how combinational circuits can be represented and evaluated in code. You will implement basic logic gates (AND, OR, NOT), construct a small logic circuit, and extend the tool by adding more functionality.

### Learning Outcomes

By completing this assignment, you will:
* Gain hands-on experience with Go programming, including interfaces and structs.
* Learn how to represent combinational logic in a software-based simulation.
* Understand how logic gates work and how they can be combined into circuits.
* Develop a step-by-step approach to modeling and extending digital logic systems.
* Test circuit behavior using different input values to ensure correctness.

## Introduction to Go
Go (or Golang) is a statically typed, compiled programming language designed for simplicity and efficiency. It is widely used in system programming, cloud services, and backend development. Key features include:
- **Concise and readable syntax** (similar to C but more modern).
- **Built-in concurrency** support.
- **Fast compilation** with garbage collection.

You will need to install the Go environment on your machine to complete this assignment. Follow the instructions at https://golang.org/doc/install to download and set up Go on your system. 

As you main noticed, a `go.mod` file is included in this repository. This file is used to manage dependencies in Go projects. You do not need to modify this file since we do not need any external dependencies for this assignment.

### Compilation and Execution

Let's start with a HelloWorld example to ensure that your Go environment is set up correctly. Create a new file named `hello.go` and add the following code:

```go
package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
}
```

To compile and run this program, open a terminal window, navigate to the directory containing `hello.go`, and type the following command:

```bash
go run hello.go
```

If everything is set up correctly, you should see the output `Hello, World!` printed to the console. If you encounter any issues, refer to the Go installation guide or ask for help on the Slack.

You can also compile a standalone executable using the `go build` command:

```bash
go build
```

This will generate an executable file named `assignment-1`. The filename is the same as the folder name that include the main program. You can run directly from the terminal:

```bash
./assignment-1
```

### Development Environment

I strongly recommend you to use VSCode or Cursor as your development. Both of them have Go extension that can help you to write Go code. You can install the extension from the marketplace. After installing the extension, you also need to install Go tools. You can install all of the tools by hitting `SHIFT + CMD + P` (for Window or Linux, use `SHIFT + CTRL + P`) and type `Go: Install/Update Tools`. You can select all of the tools and install them. It is also recommended to enable format on save and test on save options for Go language in VSCode.

## Task 1: Defining a Node struct (20 pts)

In this task, we will define a struct called `Node` that represents a piece of wire in a logic circuit. Each node should have a `Value` field of `bool` type that can be either 0 or 1. 

The `Node` struct should be defined in the `node.go` file. Do not forget to include the `package main` statement as the first line of the file.

Check here for an example of how to define a struct in Go: https://gobyexample.com/structs

In terms of naming convention, Go prefer to use CamelCase. The capitalization of the first letter of a name has a special meaning in Go. If a name starts with a capital letter, it is exported (public) and can be accessed from other packages (folder). If it starts with a lowercase letter, it is private to the package. For the main package, it is not a big problem. Let's use capital letters for `Node` struct and `Value` field.

## Task 2: Implement gate interface (20 pts)

Next, we implement the gate interface in the `gate.go` file. 

Interfaces in Go defines a set of methods that a type must implement. In this case, we define a `Gate` interface to have 3 methods: `ConnectInput`, `ConnectOutput`, and `Evaluate`.

The `ConnectInput` method should take an input argument named `nodes`. Each type should be a pointer to a `Node` struct (`*Node`). Since some gates may have multiple inputs, we use variadic arguments (denoted by `...`) to allow for a variable number of input nodes.

The `ConnectOutput` method should take an output argument named `node` of type `*Node`.

The `Evaluate` method should not have any input argument nor return value. It should be used to calculate the output value of the gate based on the input values. It directly sets the `Value` field of the output node.

Check here for an example of how to define an interface in Go: https://gobyexample.com/interfaces 

Check here for an example of how to use variadic arguments in Go: https://gobyexample.com/variadic-functions

## Task 3: Implement logic gates (40 pts)

In this task, we will implement three basic logic gates: `AND`, `OR`, and `NOT` in the `gates.go` file. Each gate should be a struct that satisfies the `Gate` interface.

In Go, implementing an interface is implicit. If a type has all the methods defined in the interface, it automatically satisfies the interface. You do not need to explicitly declare that a type implements an interface.

Let's use the AND gate as an example. It should have three fields, including `input1`, `input2`, and `output`. Each field should be a pointer to a `Node` struct. The `ConnectInput` method sets the input nodes, and the `ConnectOutput` method sets the output node. The `Evaluate` method calculates the output value based on the input values. Make sure to check the number of input argument of the `ConnectInput` method to ensure that it is exactly 2. So, we should panic if the number of input nodes is not 2.

Here is an example of how to `panic` in Go: https://gobyexample.com/panic

## Task 4: Implement an XOR gate with AND, OR, and NOT gates (20 pts)

In the `main.go` file, we will implement the `xor` function as a particular simulation. The `xor` function should define a circuit that computes the XOR of two input bits using AND, OR, and NOT gates. 

Please consider drawing the circuit on a piece of paper and mark all the wires before writing the code. 

In the `xor` function, you should:
1. Define a list of input, intermediate, and output nodes. For input nodes, let's name them as A and B, Make sure to set the value to A=0 and B=1. 
2. Create gate instances for the AND, OR, and NOT gates.
3. Connect the input, intermediate, and output nodes to the gates.
4. Evaluate the gates to calculate the output value. Make sure you call the `Evaluate` method of the gates in the correct order.
5. Print the output value to the console with a single 0 or 1. 

To test the method, you can call the `xor` function in the `main` function.

## Task 5: Support changing input values (Bonus 20 pts)

In this task, we will create a new struct called `Circuit`. We can do it in the `circuit.go` file (not created). It should include a map of `Nodes` (keys are node names) and a slice of `Gates`. You can define `AddNode` and `AddGate` methods to add a node and a gate to the circuit. Make sure to call the `ConnectInput` and `ConnectOutput` methods of the gates before adding them to the circuit.

The `Circuit` struct should have a method called `SetInput` that takes a node name and a slice of boolean values as input argument. Each value is used to set the value of the corresponding input node for each cycle. For example, the following code sets the value of the input node named "A" to 0 and 1 for the first and second cycles, respectively.

```go
circuit.SetInput("A", []bool{false, true})
```

The `SetInput` method should be called once for each input node before the `Evaluate` method (to be introduced) of the circuit is called. We can assume that all value slices have the same length. 

The `Circuit` struct should also have a method called `Evaluate`. In the evaluate method, we should print the output value of each `Node` in the circuit for each cycle, as the following example:

```
Cycle 0:
   A: 0
   B: 1
   C: 1
Cycle 1:
   A: 1
   B: 0
   C: 0
```

To test this method, implement an method called `xorWithCircuit` in the `main.go` file. The method should create a circuit that computes the XOR of two input bits using AND, OR, and NOT gates. It should provide 4 sets of input values like the following:

```
Cycle 0:
   A: 0
   B: 0
Cycle 1:
   A: 0
   B: 1
Cycle 2:
   A: 1
   B: 0
Cycle 3:
   A: 1
   B: 1
```

Finally, in the `xorWithCircuit` function, call the `Evaluate` method of the circuit to print the output values for each cycle.



## Task 6: Generate a circuit graph (Bonus 80 pts)

In this task, we should add a `DrawCircuit` method to the `Circuit` struct. The method should generate a ascii art graph of the circuit. You can use a box to represent each gate and a line to represent each wire. For example, AND game can be represented as:

```
   +---+
---|&  |
   |   |---
---|   |
   +---+
```

You can reuse the XOR circuit from the previous task to test the `DrawCircuit` method. To test it, create a new method called `xorWithCircuitGraph` in the `main.go` file. The method should create a circuit that computes the XOR of two input bits using AND, OR, and NOT gates. We do not need to provide input nor evaluate the circuit. Just call the `DrawCircuit` method to print the circuit graph to the console. I will leave out the detailed design and layout of the circuit graph to you.
