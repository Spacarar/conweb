import { inject, type InjectionKey } from 'vue';

export interface ConwebEngine {
  loadRLE(rle: string): void;
  getRLE(): string;
  getHash(): string;
  step(): void;
  renderToCanvas(dest: Uint8ClampedArray): void;
}

// Define what `new Go()` returns from wasm_exec.js from tinygo/Go (need to match what was used to build the wasm)
export interface TinyGoInstance {
  importObject: WebAssembly.Imports;
  run(instance: WebAssembly.Instance): Promise<void>;
}

// Define the constructor type with a `new()` construct signature
export interface TinyGoConstructor {
  new(): TinyGoInstance;
}

// Augment the global Window interface
declare global {
  interface Window {
    Go?: TinyGoConstructor;
    conweb?: ConwebEngine;
  }
}

// Declare Vue injection key
export const ConwebKey: InjectionKey<ConwebEngine> = Symbol('ConwebEngine');

// Helper to inject the wasm_exec.js script into the DOM dynamically
function loadWasmExecScript(): Promise<void> {
  return new Promise((resolve, reject) => {
    // If already loaded, skip
    if (typeof window.Go !== 'undefined') {
      return resolve();
    }

    const script = document.createElement('script');
    script.src = '/wasm/conweb/wasm_exec.js';
    script.onload = () => resolve();
    script.onerror = () => reject(new Error('Failed to load wasm_exec.js'));
    document.head.appendChild(script);
  });
}

// Conweb wasm loader function
export async function initConweb(): Promise<ConwebEngine> {
  await loadWasmExecScript();

  // this should be defined by now, if it's not something is wrong with wasm_exec.js
  if (!window.Go) {
    throw new Error('wasm_exec.js did not define window.Go');
  }
  // Initialize TinyGo runner
  const go = new window.Go();

  // Fetch and instantiate WASM via stream
  const wasmUrl = '/wasm/conweb/conweb.wasm';
  let instance: WebAssembly.Instance;

  try {
    const result = await WebAssembly.instantiateStreaming(fetch(wasmUrl), go.importObject);
    instance = result.instance;
  } catch {
    // Fallback if browser/server doesn't support streaming compilation
    const resp = await fetch(wasmUrl);
    const bytes = await resp.arrayBuffer();
    const result = await WebAssembly.instantiate(bytes, go.importObject);
    instance = result.instance;
  }

  //  Run module (starts Go's select{} loop and sets window.conweb)
  go.run(instance);

  const engine = window.conweb as ConwebEngine;
  if (!engine) {
    throw new Error('window.conweb was not initialized by WebAssembly');
  }

  return engine;
}

// Composable for Vue components
export function useConweb(): ConwebEngine {
  const engine = inject(ConwebKey);
  if (!engine) {
    throw new Error('useConweb() was called without providing ConwebKey in app root');
  }
  return engine;
}
