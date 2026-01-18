# Orion P2P ADB Tunnel

Orion is a peer-to-peer remote ADB (Android Debug Bridge) tunneling solution. It allows developers to connect to and debug Android devices remotely, as if they were physically connected to their local machine.

## Components

The Orion system consists of three main components:

*   **`orion-server`**: A Go-based signaling and TURN server that facilitates the initial connection between the PC and Android clients.
*   **`orion-pc`**: A Go-based command-line client that runs on the developer's machine and forwards ADB traffic to the Android device.
*   **`orion-android`**: A Kotlin-based Android application that runs on the target device and forwards ADB traffic to the local ADB daemon.

## Architecture

Orion uses WebRTC for peer-to-peer communication, with the `orion-server` acting as a signaling server to exchange connection information and a TURN server to relay traffic if a direct P2P connection cannot be established.
