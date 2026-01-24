# Orion P2P ADB Tunnel

Orion is a P2P (peer-to-peer) remote ADB debugging tool. It allows developers to connect to a remote Android device's ADB port directly over the internet without routing traffic through a central server, enabling a low-latency, zero-bandwidth-cost debugging experience.

This repository contains the source code for the three core components of the Orion system:

-   **`orion-server`**: The signaling server responsible for device registration, authentication, and WebRTC signaling.
-   **`orion-pc`**: The command-line client for PC (macOS) that initiates the connection.
-   **`orion-android`**: The Android application that runs on the target device, exposing the local ADB port.

Refer to the design documents in the `/docs` directory for detailed architectural and technical specifications.
