//go:build js

package wgpu

import (
	"syscall/js"
)

// Submit as described:
// https://gpuweb.github.io/gpuweb/#dom-gpuqueue-submit
func (g *Queue) Submit(commandBuffers ...*CommandBuffer) SubmissionIndex {
	g.jsValue.Call("submit", sliceToJS(commandBuffers, pointerToJS[CommandBuffer]))
	return SubmissionIndex(0)
}

// OnSubmittedWorkDone as described:
// https://gpuweb.github.io/gpuweb/#dom-gpuqueue-onsubmittedworkdone
//
// It returns at once. The callback runs from the browser event loop and must
// not block on another promise.
func (g *Queue) OnSubmittedWorkDone(callback QueueWorkDoneCallback) {
	notifyLater(g.jsValue.Call("onSubmittedWorkDone"), func(ok bool) {
		if ok {
			callback(QueueWorkDoneStatusSuccess)
		} else {
			callback(QueueWorkDoneStatusError)
		}
	})
}

// GetTimestampPeriod always returns 1: browsers resolve timestamp queries in
// nanoseconds, so no conversion is needed.
func (g *Queue) GetTimestampPeriod() float32 {
	return 1
}

// bytesToJS copies the given bytes into a new JavaScript Uint8Array.
func bytesToJS(data []byte) js.Value {
	array := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(array, data)
	return array
}
