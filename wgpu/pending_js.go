//go:build js

package wgpu

import (
	"slices"
	"syscall/js"

	"github.com/dhannyell/webgpu/jsx"
)

// pendingCallbacks holds one channel per callback that has not run yet. Each
// channel closes after its callback returns, which is what Device.Poll waits on.
var pendingCallbacks []chan struct{}

// notifyLater runs callback once the promise settles, without blocking.
func notifyLater(promise js.Value, callback func(ok bool)) {
	done := make(chan struct{})
	pendingCallbacks = append(pendingCallbacks, done)
	jsx.Then(promise, func(_ js.Value, ok bool) {
		defer func() {
			i := slices.Index(pendingCallbacks, done)
			pendingCallbacks = slices.Delete(pendingCallbacks, i, i+1)
			close(done)
		}()
		callback(ok)
	})
}
