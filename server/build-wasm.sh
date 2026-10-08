#!/bin/bash
echo "Building ./cmd/wasm and putting it in /client/public/wasm/conweb/conway.wasm";

# standard go package, builds bigger wasm
# GOOS=js GOARCH=wasm go build -o ../client/public/wasm/conweb/conway.wasm ./cmd/wasm;
# cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" ./client/public/wasm/conweb/wasm_exec.js

# tinygo makes tiny wasm
tinygo build -o ../client/public/wasm/conweb/conweb.wasm -target wasm ./cmd/wasm
cp "$(tinygo env TINYGOROOT)/targets/wasm_exec.js" ../client/public/wasm/conweb/wasm_exec.js

echo "done!";
