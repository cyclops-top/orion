# Orion

Orion is a P2P remote ADB debugging tool. It allows developers to connect to and debug Android devices over the internet, without the need for a central server to relay ADB traffic.

## Components

This monorepo contains the following components:

*   **`orion-server`**: The signaling server, written in Go. It's responsible for device registration, authentication, and WebRTC signaling.
*   **`orion-pc`**: The PC client, written in Go. This command-line tool connects to the signaling server and establishes a P2P connection with the Android device.
*   **`orion-android`**: The Android client, written in Kotlin. This app runs on the target device and acts as a bridge between the P2P connection and the local ADB daemon.

## Getting Started

Each component has its own `README.md` with instructions on how to build and run it. Please refer to the individual component directories for more information.
