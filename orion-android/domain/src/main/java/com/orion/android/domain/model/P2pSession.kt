package com.orion.android.domain.model

data class P2pSession(
    val deviceId: String,
    val secret: String,
    val status: String = "Disconnected"
)
