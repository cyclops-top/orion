package com.orion.android.presentation

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.orion.android.domain.ConnectionUseCase
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.launch

class MainViewModel(private val connectionUseCase: ConnectionUseCase) : ViewModel() {
    private val _connectionStatus = MutableStateFlow("Disconnected")
    val connectionStatus: StateFlow<String> = _connectionStatus

    fun connect(url: String, deviceId: String, secret: String) {
        viewModelScope.launch {
            _connectionStatus.value = "Connecting..."
            val result = connectionUseCase.connectToServer(url, deviceId, secret)
            if (result.isSuccess) {
                _connectionStatus.value = "Connected"
            } else {
                _connectionStatus.value = "Error: ${result.exceptionOrNull()?.message}"
            }
        }
    }
}
