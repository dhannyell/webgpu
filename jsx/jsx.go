//go:build js

// Package jsx provides essential JavaScript functions that are used
// widely in wgpu and are very useful for an wasm / js application.
package jsx

import (
	"syscall/js"
)

// Then calls callback once the promise settles, with ok false on rejection.
// It does not block, so it is safe inside a JavaScript callback, where Await
// would stop the event loop that has to settle the promise.
func Then(promise js.Value, callback func(result js.Value, ok bool)) {
	var onResolve, onReject js.Func
	settle := func(ok bool) js.Func {
		return js.FuncOf(func(this js.Value, args []js.Value) any {
			onResolve.Release()
			onReject.Release()
			callback(args[0], ok)
			return nil
		})
	}
	onResolve, onReject = settle(true), settle(false)
	promise.Call("then", onResolve, onReject)
}

// Await is a helper function equivalent to await in JS.
// It is copied from https://go-review.googlesource.com/c/go/+/150917/
func Await(promise js.Value) (result js.Value, ok bool) {
	if promise.Type() != js.TypeObject || promise.Get("then").Type() != js.TypeFunction {
		return promise, true
	}

	done := make(chan struct{})

	onResolve := js.FuncOf(func(this js.Value, args []js.Value) any {
		result = args[0]
		ok = true
		close(done)
		return nil
	})
	defer onResolve.Release()

	onReject := js.FuncOf(func(this js.Value, args []js.Value) any {
		result = args[0]
		ok = false
		close(done)
		return nil
	})
	defer onReject.Release()

	promise.Call("then", onResolve, onReject)
	<-done
	return
}
