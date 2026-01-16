package com.orion.android.presentation.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.orion.android.domain.usecase.StartTunnelUseCase
import kotlinx.coroutines.launch

class MainViewModel(private val startTunnelUseCase: StartTunnelUseCase) : ViewModel() {
    fun onStartTunnel(deviceId: String, secret: String) {
        viewModelScope.launch {
            startTunnelUseCase(deviceId, secret)
        }
    }
}
