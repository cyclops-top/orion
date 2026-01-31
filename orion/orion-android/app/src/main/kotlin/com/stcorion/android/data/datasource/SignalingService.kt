package com.stcorion.android.data.datasource

import okhttp3.OkHttpClient
import org.koin.core.annotation.Single

@Single
class SignalingService(private val client: OkHttpClient) {
    // TODO: Implement register, send, and poll methods
}
