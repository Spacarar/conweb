#!/bin/bash
echo "Building ./cmd/wasm and putting it in /client/public/conway.wasm";
GOOS=js GOARCH=wasm go build -o ../client/public/conway.wasm ./cmd/wasm;
echo "done!";
