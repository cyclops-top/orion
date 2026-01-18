package com.orion.android.presentation.viewmodel

import androidx.lifecycle.ViewModel
import com.orion.android.domain.usecase.StartTunnelUseCase

class MainViewModel(
    private val startTunnelUseCase: StartTunnelUseCase
) : ViewModel() {
    // ViewModel logic will go here
}
