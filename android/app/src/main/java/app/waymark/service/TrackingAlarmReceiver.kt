package app.waymark.service

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import app.waymark.WaymarkApp

class TrackingAlarmReceiver : BroadcastReceiver() {
    companion object {
        const val ACTION_TICK = "app.waymark.ACTION_TRACKING_TICK"
    }

    override fun onReceive(context: Context, intent: Intent?) {
        if (intent?.action != ACTION_TICK) return
        val repo = WaymarkApp.get(context).repository
        if (repo.session.value == null || !repo.prefs.trackingEnabled || !repo.isVaultUnlocked()) {
            TrackingCoordinator.cancelAlarm(context)
            return
        }
        val svc = LocationTrackingService.activeInstance
        if (svc != null) {
            svc.onAlarmTick()
        } else {
            TrackingCoordinator.applyConfig(context)
        }
    }
}
