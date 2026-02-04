package com.stcorion.android

import org.koin.dsl.module
import com.stcorion.android.data.Repository
import com.stcorion.android.domain.UseCase
import com.stcorion.android.presentation.MainViewModel

val appModule = module {
    single { Repository() }
    factory { UseCase(get()) }
    // viewModel { MainViewModel(get()) } // Requires koin-android-viewmodel
}
