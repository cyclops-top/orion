# Orion Server

The `orion-server` is the signaling and TURN server for the Orion P2P ADB Tunnel system. It is responsible for:

*   **Device Registration**: Allowing Android devices to register their presence and obtain a secret key.
*   **Signaling**: Exchanging WebRTC session information (offers, answers, and ICE candidates) between the PC and Android clients.
*   **TURN Relay**: Relaying ADB traffic between the clients if a direct peer-to-peer connection cannot be established.

The server is written in Go and is designed to be a single, self-contained binary for easy deployment.
