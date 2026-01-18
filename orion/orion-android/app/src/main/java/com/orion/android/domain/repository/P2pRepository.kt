package com.orion.android.domain.repository

interface P2pRepository {
    suspend fun startSession(): Result<Unit>
}
