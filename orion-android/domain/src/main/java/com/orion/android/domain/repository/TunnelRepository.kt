package com.orion.android.domain.repository

import com.orion.android.domain.model.P2pSession
import kotlinx.coroutines.flow.Flow

interface TunnelRepository {
    fun getSessionStatus(): Flow<P2pSession>
    suspend fun startTunnel(deviceId: String, secret: String)
    suspend fun stopTunnel()
}
