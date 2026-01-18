# Orion Android Client

The `orion-android` client is an Android application that runs on the target device. It is responsible for:

*   **Registering with the Signaling Server**: Registering the device with the `orion-server` and obtaining a secret key.
*   **Establishing a WebRTC Session**: Creating a WebRTC peer connection with the PC client to enable P2P communication.
*   **ADB Forwarding**: Forwarding TCP traffic from the WebRTC data channel to the local ADB daemon (on port 5555).

The Android client is written in Kotlin and uses Jetpack Compose for the UI. It is designed to run as a foreground service to ensure a stable and persistent connection.
