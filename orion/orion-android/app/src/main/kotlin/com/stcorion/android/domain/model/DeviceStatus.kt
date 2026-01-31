package com.stcorion.android.domain.model

data class DeviceStatus(
    val id: String,
    val isOnline: Boolean,
    val secret: String
)
