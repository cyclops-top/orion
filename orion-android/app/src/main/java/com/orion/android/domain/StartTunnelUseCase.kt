package com.orion.android.domain

class StartTunnelUseCase(private val repository: TunnelRepository) {
    suspend operator fun invoke() = repository.startTunnel()
}
