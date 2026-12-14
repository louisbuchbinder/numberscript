// Package wasmnumberscript contains the browser-runtime logic for
// numberscript: executing programs and listing example programs.
//
// This package is pure Go (no syscall/js) so it can be unit tested on any
// platform; the JavaScript bindings live in the ./pkg binary.
package wasmnumberscript

import (
	"fmt"

	ns "github.com/louisbuchbinder/numberscript/lib"
)

// maxExecutionOps bounds the number of interpreter operations a single
// browser execution may perform. Every sample program needs well under this
// budget; it exists so infinite loop programs (e.g. "1()") surface as an
// error instead of freezing the browser tab, since wasm runs on the main
// thread and the runtime page re-evaluates on every keystroke.
const maxExecutionOps uint64 = 10_000_000

// Run executes numberscript source and returns the printed output.
//
// The interpreter raises a panic for some classes of malformed programs
// (e.g. truncated operators). Because a panic inside a wasm/js callback is
// fatal to the go vm, convert panics into errors here so the browser runtime
// stays alive no matter what the user types.
func Run(src string) (output string, err error) {
	defer func() {
		if r := recover(); r != nil {
			output = ""
			err = fmt.Errorf("numberscript: %v", r)
		}
	}()
	intrptr := ns.NewInterpreterWithOpLimit(maxExecutionOps)
	b, err := intrptr.Exec([]rune(src))
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Example is a sample numberscript program surfaced by the runtime UI.
type Example struct {
	Name   string
	Source string
}

// ExamplesList is the set of sample programs served to the browser runtime.
var ExamplesList = []Example{
	{
		Name:   "Hello World",
		Source: `>10>33>100>108>114>111>87>32>111>108>108>101>72(π<)`,
	},
	{
		Name: "Print Number",
		Source: `= goal is to print a 2 digit literal number

10>			= stack[0] += 10
48>			= stack[1] += 48
23>			= stack[2] += 23, the number to print
+<.>		= stack[3] += stack[2]
(/<<<.	= stack[3] /= stack[0]
>>>?		= if stack[3] != 0
+<<.		= true: stack[3] += stack[1]
>>π			= true: print(stack[3])
-<<.		= true: stack[3] -= stack[1]
>>,.)		= false: noop
<%<<.		= stack[2] %= stack[0]
>>+<.		= stack[2] += stack[1]
>π			= print(stack[2])
<<π			= print(stack[0])
`,
	},
	{
		Name: "Fibonacci",
		Source: `===========
= Fibonacci
===========

10>					= stack[0] += 10, newline
32>					= stack[1] += 32, space
48>					= stack[2] += 48, zero
0>					= stack[3] += 0
1>					= stack[4] += 1
0>					= stack[5] += 0
12(					= stack[6] += 10; loop fibonacci:
<+<<.>>			= stack[5] += stack[3]
>>+<<.>>		= stack[7] += stack[5]
(						= Loop to print literal number
/<<<<<<<. 	= stack[7] /= stack[0]
>>>>>>>?		= if stack[7] != 0
+<<<<<.			= true: stack[7] += stack[2]
>>>>>π			= true: print(stack[7])
-<<<<<.			= true: stack[7] -= stack[2]
>>>>>,.)		= false: noop; end loop number printer
<<%<<<<<. 	= stack[5] %= stack[0]
>>>>>+<<<.	= stack[5] += stack[2]
>>>π				= print(stack[5])
-<>					= stack[5] -= stack[5]
<<<<π>>>> 	= print(stack[1])
+<<.>>			= stack[5] += stack[3]
+<.<				= stack[5] += stack[4]
-<>					= stack[3] -= stack[3]
+>					= stack[3] += stack[4]
-<>					= stack[4] -= stack[4]
+>					= stack[4] += stack[5]
-<>.				= stack[5] -= stack[5]
>--)				= stack[6] -= 1; end loop fibonacci
<<<<<<π			= print(stack[0])
`,
	},
}
