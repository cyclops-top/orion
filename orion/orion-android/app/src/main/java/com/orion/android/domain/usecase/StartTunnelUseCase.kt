package com.orion.android.domain.usecase

import com.orion.android.domain.repository.P2pRepository

class StartTunnelUseCase(private val repository: P2pRepository) {
    suspend operator fun invoke() = repository.startSession()
}
