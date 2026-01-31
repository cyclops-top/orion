package com.stcorion.android.presentation.ui

import androidx.compose.foundation.layout.Column
import androidx.compose.material3.Button
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import com.stcorion.android.presentation.viewmodel.MainViewModel

@Composable
fun MainScreen(viewModel: MainViewModel) {
    val status by viewModel.status.collectAsState()

    Column {
        Text(text = "Status: ${if (status?.isOnline == true) "Online" else "Offline"}")
        if (status?.isOnline == true) {
            Button(onClick = { viewModel.stop() }) {
                Text("Stop Tunnel")
            }
        } else {
            Button(onClick = { viewModel.start("device1", "123456") }) {
                Text("Start Tunnel")
            }
        }
    }
}
