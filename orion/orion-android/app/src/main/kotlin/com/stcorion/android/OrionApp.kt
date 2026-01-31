package com.stcorion.android

import android.app.Application
import org.koin.android.ext.koin.androidContext
import org.koin.core.context.startKoin
import org.koin.ksp.generated.module

class OrionApp : Application() {
    override fun onCreate() {
        super.onCreate()
        startKoin {
            androidContext(this@OrionApp)
            // modules(DataModule().module, DomainModule().module, PresentationModule().module)
        }
    }
}
