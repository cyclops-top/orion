package com.orion.android.presentation

import androidx.lifecycle.ViewModel
import com.orion.android.domain.StartTunnelUseCase

class MainViewModel(private val startTunnelUseCase: StartTunnelUseCase) : ViewModel() {
    fun onStartTunnel() {
        // TODO: Launch a coroutine to call the use case
    }
}
