package com.stcorion.android

import android.app.Application
import com.orion.android.appModule
import org.koin.android.ext.koin.androidContext
import org.koin.core.context.startKoin

class OrionApplication : Application() {
    override fun onCreate() {
        super.onCreate()
        startKoin {
            androidContext(this@OrionApplication)
            modules(appModule)
        }
    }
}
