//go:build js

package wgpu

import (
	"syscall/js"
)

// Destroy as described:
// https://gpuweb.github.io/gpuweb/#dom-gpubuffer-destroy
func (g *Buffer) Destroy() {
	g.jsValue.Call("destroy")
}

func (g *Buffer) GetMappedRange(offset, size uint) []byte {
	// TODO(kai): this does not work for writing because it does not get
	//  the actual pointer to the byte data; this is only really
	//  possible with GopherJS.
	buf := g.jsValue.Call("getMappedRange", offset, size)
	src := js.Global().Get("Uint8ClampedArray").New(buf)
	dst := make([]byte, src.Length())
	js.CopyBytesToGo(dst, src)
	return dst
}

func (p *Buffer) GetSize() uint64 {
	return uint64(p.jsValue.Get("size").Int())
}

func (p *Buffer) GetUsage() BufferUsage {
	return BufferUsage(p.jsValue.Get("usage").Int())
}

// TryMapAsync returns before the buffer is mapped, as on native. The callback
// runs from the browser event loop; Device.Poll(true, nil) waits for it. The
// callback must not block on another promise, such as Adapter.RequestDevice.
func (g *Buffer) TryMapAsync(mode MapMode, offset uint64, size uint64, callback BufferMapCallback) (err error) {
	defer handleJsException(&err)

	promise := g.jsValue.Call("mapAsync", uint32(mode), offset, size)
	notifyLater(promise, func(ok bool) {
		if ok {
			callback(MapAsyncStatusSuccess)
		} else {
			callback(MapAsyncStatusError)
		}
	})
	return
}

func (g *Buffer) TryUnmap() (err error) {
	defer handleJsException(&err)

	g.jsValue.Call("unmap")
	return
}
