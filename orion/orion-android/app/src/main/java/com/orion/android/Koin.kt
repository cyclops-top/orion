package com.orion.android

import com.orion.android.data.DeviceRepository
import com.orion.android.data.DeviceRepositoryImpl
import com.orion.android.domain.ConnectionUseCase
import com.orion.android.presentation.MainViewModel
import org.koin.androidx.viewmodel.dsl.viewModel
import org.koin.dsl.module

val appModule = module {
    single<DeviceRepository> { DeviceRepositoryImpl() }
    single { ConnectionUseCase(get()) }
    viewModel { MainViewModel(get()) }
}
