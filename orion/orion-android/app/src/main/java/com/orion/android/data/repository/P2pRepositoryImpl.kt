package com.orion.android.data.repository

import com.orion.android.data.datasource.WebRtcDataSource
import com.orion.android.domain.repository.P2pRepository

class P2pRepositoryImpl(
    private val webRtcDataSource: WebRtcDataSource
) : P2pRepository {
    override suspend fun startSession(): Result<Unit> {
        // Implementation details will go here
        return Result.success(Unit)
    }
}
