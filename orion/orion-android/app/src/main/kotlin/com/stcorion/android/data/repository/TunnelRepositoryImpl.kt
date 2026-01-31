package com.stcorion.android.data.repository

import com.stcorion.android.domain.model.DeviceStatus
import com.stcorion.android.domain.repository.TunnelRepository
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import org.koin.core.annotation.Single

@Single
class TunnelRepositoryImpl : TunnelRepository {
    private val _status = MutableStateFlow(DeviceStatus("", false, ""))

    override fun getStatus(): Flow<DeviceStatus> = _status

    override suspend fun startTunnel(id: String, secret: String) {
        // TODO: Start WebRTC and connect to signaling
        _status.value = DeviceStatus(id, true, secret)
    }

    override suspend fun stopTunnel() {
        _status.value = _status.value.copy(isOnline = false)
    }
}
