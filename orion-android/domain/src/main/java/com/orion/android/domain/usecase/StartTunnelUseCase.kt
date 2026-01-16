package com.orion.android.domain.usecase

import com.orion.android.domain.repository.TunnelRepository

class StartTunnelUseCase(private val repository: TunnelRepository) {
    suspend operator fun invoke(deviceId: String, secret: String) {
        repository.startTunnel(deviceId, secret)
    }
}
