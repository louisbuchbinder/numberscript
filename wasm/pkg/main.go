//go:build js && wasm

package main

import (
	"syscall/js"

	ns "github.com/louisbuchbinder/numberscript/wasm"
)

func jsError(err error) js.Value {
	return js.Global().Get("Error").New(err.Error())
}

// exec is the wasm entrypoint `wasm.numberscript.Exec(source)`: it returns
// the printed program output or a JavaScript Error.
func exec(_ js.Value, args []js.Value) any {
	if len(args) < 1 {
		return nil
	}
	output, err := ns.Run(args[0].String())
	if err != nil {
		return jsError(err)
	}
	return output
}

// examples is the wasm entrypoint `wasm.numberscript.Examples()`: it returns
// the sample programs as [{"name": ..., "source": ...}, ...] objects.
func examples(_ js.Value, _ []js.Value) any {
	list := make([]any, 0, len(ns.ExamplesList))
	for _, example := range ns.ExamplesList {
		list = append(list, map[string]any{
			"name":   example.Name,
			"source": example.Source,
		})
	}
	return list
}

func newObject() js.Value {
	return js.Global().Get("Object").New()
}

func main() {
	wasm := js.Global().Get("wasm")
	if wasm.IsUndefined() || wasm.IsNull() {
		wasm = newObject()
		js.Global().Set("wasm", wasm)
	}
	numberscript := wasm.Get("numberscript")
	if numberscript.IsUndefined() || numberscript.IsNull() {
		numberscript = newObject()
		wasm.Set("numberscript", numberscript)
	}
	numberscript.Set("Exec", js.FuncOf(exec))
	numberscript.Set("Examples", js.FuncOf(examples))
	select {}
}
