package com.orion.android.domain

interface TunnelRepository {
    suspend fun getDeviceStatus(): String
}
