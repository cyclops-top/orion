package com.orion.android.presentation

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.orion.android.domain.StartTunnelUseCase
import kotlinx.coroutines.launch

class TunnelViewModel(
    private val startTunnelUseCase: StartTunnelUseCase
) : ViewModel() {

    fun onStartTunnel() {
        viewModelScope.launch {
            startTunnelUseCase.execute()
        }
    }
}
