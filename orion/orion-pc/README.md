# Orion PC Client

The `orion-pc` client is a command-line application that runs on the developer's machine. It is responsible for:

*   **Connecting to the Signaling Server**: Initiating a connection with the `orion-server` to establish a WebRTC session with the Android device.
*   **ADB Forwarding**: Forwarding TCP traffic from the local ADB daemon (on port 5555) to the Android device over the WebRTC data channel.

The PC client is written in Go and is designed to be a lightweight and efficient tool for remote Android debugging.
