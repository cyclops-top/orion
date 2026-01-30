package com.stcorion.android.data

import android.app.Service
import android.content.Intent
import android.os.IBinder

class OrionTunnelService : Service() {
    override fun onBind(intent: Intent?): IBinder? {
        return null
    }

    // TODO: Implement service logic
}
