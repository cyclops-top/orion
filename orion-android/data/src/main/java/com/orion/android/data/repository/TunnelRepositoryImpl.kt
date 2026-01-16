package com.orion.android.data.repository

import com.orion.android.domain.model.P2pSession
import com.orion.android.domain.repository.TunnelRepository
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow

class TunnelRepositoryImpl : TunnelRepository {
    private val sessionStatus = MutableStateFlow(P2pSession("", ""))

    override fun getSessionStatus(): Flow<P2pSession> = sessionStatus

    override suspend fun startTunnel(deviceId: String, secret: String) {
        // TODO: Implement WebRTC and signaling logic
        sessionStatus.value = P2pSession(deviceId, secret, "Connecting...")
    }

    override suspend fun stopTunnel() {
        // TODO: Implement tunnel shutdown logic
        sessionStatus.value = sessionStatus.value.copy(status = "Disconnected")
    }
}
