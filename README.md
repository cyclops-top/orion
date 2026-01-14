# Orion P2P Remote ADB

Orion is a P2P (peer-to-peer) remote ADB debugging tool. It allows developers to connect to remote Android devices for debugging over the internet without routing traffic through a central server, resulting in a low-latency, high-performance experience.

## Components

This repository contains the source code for the three core components of the Orion system:

1.  **`orion-server`**: A Go-based signaling server responsible for device registration, authentication, and WebRTC signaling to establish P2P connections. It also includes an integrated TURN server as a fallback for restrictive networks.

2.  **`orion-pc`**: A command-line client for PC (macOS, Linux, Windows) written in Go. It connects to the signaling server to establish a P2P tunnel with the target Android device and maps the remote ADB port to a local port on the developer's machine.

3.  **`orion-android`**: An Android application that runs on the target device. It acts as the controlled endpoint, exposing the local ADB service and forwarding traffic through the P2P tunnel established with the `orion-pc` client.

## Architecture

The system is built on WebRTC for secure, low-latency P2P data channels. The `orion-server` facilitates the initial handshake, but once the connection is established, ADB traffic flows directly between the PC and Android clients.

For detailed architecture and design specifications, please refer to the documents in the `/docs` directory.
