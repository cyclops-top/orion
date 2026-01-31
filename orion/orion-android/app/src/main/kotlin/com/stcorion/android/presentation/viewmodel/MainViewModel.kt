package com.stcorion.android.presentation.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.stcorion.android.domain.repository.TunnelRepository
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.launch
import org.koin.android.annotation.KoinViewModel

@KoinViewModel
class MainViewModel(private val repository: TunnelRepository) : ViewModel() {
    val status = repository.getStatus().stateIn(
        viewModelScope,
        SharingStarted.WhileSubscribed(5000),
        null
    )

    fun start(id: String, secret: String) {
        viewModelScope.launch {
            repository.startTunnel(id, secret)
        }
    }

    fun stop() {
        viewModelScope.launch {
            repository.stopTunnel()
        }
    }
}
