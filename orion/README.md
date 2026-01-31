# Orion - P2P Remote ADB Tunneling

Orion is a P2P remote ADB debugging tool that allows developers to connect to remote Android devices via a P2P tunnel using WebRTC.

## Components

### 1. Orion Server
A Go-based signaling and TURN server.
Location: `orion-server/`

### 2. Orion PC
A Go-based command-line client for the PC (controller).
Location: `orion-pc/`

### 3. Orion Android
A Kotlin-based Android application (controlled).
Location: `orion-android/`

## Architecture

- **Signaling**: HTTP-based polling for exchanging SDP/ICE.
- **P2P Tunnel**: WebRTC DataChannel (SCTP) for reliable data transfer.
- **Multiplexing**: Custom binary protocol for multiple TCP streams over a single DataChannel.
- **Fallback**: Built-in TURN server for NAT traversal when P2P fails.

## Development

Refer to the documentation in `docs/` for detailed technical specifications.
