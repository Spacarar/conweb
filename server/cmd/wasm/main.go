//go:build js && wasm

package main

import (
	"conweb/internal/conway"
	"fmt"
	"syscall/js"
)

var (
	sim        *conway.Simulation
	rgbaBuffer []byte // Pre-allocated buffer for ImageData (Size * Size * 4 bytes)
)

// build a wasm bridge that allows us to execute and reuse some of the go code/speed we've already built in the best way possible
func main() {
	// Initialize simulation with empty board
	sim = conway.NewSimulation()
	rgbaBuffer = make([]byte, conway.Size*conway.Size*4)

	// Register functions on the global 'window.conway' object
	conweb := js.Global().Get("Object").New()
	conweb.Set("getRLE", js.FuncOf(getRLE))
	conweb.Set("loadRLE", js.FuncOf(loadRLE))
	conweb.Set("step", js.FuncOf(step))
	conweb.Set("renderToCanvas", js.FuncOf(renderToCanvas))
	conweb.Set("getHash", js.FuncOf(getHash))

	js.Global().Set("conweb", conweb)

	// Keep Wasm running indefinitely
	select {}
}

// conweb.getRLE()
func getRLE(this js.Value, args []js.Value) any {
	return js.ValueOf(sim.GetRLE())
}

// conweb.loadRLE(rleString)
func loadRLE(this js.Value, args []js.Value) any {
	if len(args) < 1 {
		return nil
	}
	rle := args[0].String()
	sim.Current().FromRLE(rle)
	return nil
}

// conweb.step()
func step(this js.Value, args []js.Value) any {
	sim.Step()
	return nil
}

// conweb.getHash() -> returns "a1b2c3d4e5f60718"
func getHash(this js.Value, args []js.Value) any {
	hexHash := fmt.Sprintf("%016x", sim.GetHash())
	return js.ValueOf(hexHash)
}

// conweb.renderToCanvas(jsUint8ClampedArray)
// Directly transforms our bitboard into RGBA bytes and writes into Canvas memory
func renderToCanvas(this js.Value, args []js.Value) any {
	if len(args) < 1 {
		return nil
	}
	jsDest := args[0]
	curr := sim.Current()

	var bufIdx int
	for y := 0; y < conway.Size; y++ {
		rowStart := y * conway.WordsPerRow
		for w := 0; w < conway.WordsPerRow; w++ {
			word := curr.Data[rowStart+w]

			// Unpack 64 bits to 64 RGBA pixels
			for bit := 0; bit < 64; bit++ {
				alive := (word & (1 << bit)) != 0

				// Set RGBA values
				if alive {
					rgbaBuffer[bufIdx] = 255   // R
					rgbaBuffer[bufIdx+1] = 255 // G
					rgbaBuffer[bufIdx+2] = 255 // B
					rgbaBuffer[bufIdx+3] = 255 // A
				} else {
					rgbaBuffer[bufIdx] = 24    // R
					rgbaBuffer[bufIdx+1] = 24  // G
					rgbaBuffer[bufIdx+2] = 24  // B
					rgbaBuffer[bufIdx+3] = 255 // A
				}
				bufIdx += 4
			}
		}
	}

	// High-speed bulk memory transfer from Go to JavaScript ArrayBuffer
	js.CopyBytesToJS(jsDest, rgbaBuffer)
	return nil
}
