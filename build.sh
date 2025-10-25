#!/bin/bash

echo "Building Beam Platform..."
echo ""

echo "[1/2] Building Server..."
cd server
go build -o beam-server
if [ $? -ne 0 ]; then
    echo "Server build failed!"
    exit 1
fi
echo "Server built successfully!"
echo ""

echo "[2/2] Building Client..."
cd ../client
go build -o beam-client
if [ $? -ne 0 ]; then
    echo "Client build failed!"
    exit 1
fi
echo "Client built successfully!"
echo ""

cd ..
echo "========================================"
echo "Build completed successfully!"
echo "========================================"
echo ""
echo "Server executable: server/beam-server"
echo "Client executable: client/beam-client"
echo ""
echo "To run:"
echo "  Server: cd server && ./beam-server"
echo "  Client: cd client && ./beam-client"
echo ""
