package com.stcorion.android.domain.repository

import com.stcorion.android.domain.model.DeviceStatus
import kotlinx.coroutines.flow.Flow

interface TunnelRepository {
    fun getStatus(): Flow<DeviceStatus>
    suspend fun startTunnel(id: String, secret: String)
    suspend fun stopTunnel()
}
