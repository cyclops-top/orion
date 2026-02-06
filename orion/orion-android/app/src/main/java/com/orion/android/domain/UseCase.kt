package com.orion.android.domain

import com.orion.android.data.DeviceRepository

class ConnectionUseCase(private val repository: DeviceRepository) {
    suspend fun connectToServer(url: String, deviceId: String, secret: String): Result<Unit> {
        return repository.connect(url, deviceId, secret)
    }

    suspend fun startSignaling(): Result<Unit> {
        return repository.startSignaling()
    }
}
