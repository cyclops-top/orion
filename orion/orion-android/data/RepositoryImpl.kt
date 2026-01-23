package com.orion.android.data

import com.orion.android.domain.TunnelRepository

class TunnelRepositoryImpl : TunnelRepository {
    override suspend fun getDeviceStatus(): String {
        return "Not implemented"
    }
}
