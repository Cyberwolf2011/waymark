package app.waymark.service

import android.Manifest
import android.app.AlarmManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.os.SystemClock
import androidx.core.content.ContextCompat
import app.waymark.WaymarkApp

object TrackingCoordinator {
    private const val REQ_CHECK = 8101

    fun hasFineLocation(context: Context): Boolean =
        ContextCompat.checkSelfPermission(context, Manifest.permission.ACCESS_FINE_LOCATION) == PackageManager.PERMISSION_GRANTED

    fun applyConfig(context: Context, reconfigure: Boolean = false) {
        val repo = WaymarkApp.get(context).repository
        if (repo.session.value == null || !repo.prefs.trackingEnabled || !repo.isVaultUnlocked()) {
            cancelAlarm(context)
            LocationTrackingService.stop(context)
            return
        }
        if (!hasFineLocation(context)) {
            cancelAlarm(context)
            LocationTrackingService.stop(context)
            return
        }
        try {
            LocationTrackingService.start(context, reconfigure = reconfigure)
        } catch (_: Exception) {
            // Fall back safely on Android 14+ restricted background starts
            scheduleNextCheck(context, repo.prefs.powerProfile.movingIntervalMinutes)
        }
    }

    fun scheduleNextCheck(context: Context, intervalMinutes: Int) {
        val am = context.getSystemService(Context.ALARM_SERVICE) as AlarmManager
        val intervalMs = intervalMinutes.coerceAtLeast(1) * 60_000L
        val windowMs = (intervalMs / 3L).coerceIn(30_000L, 180_000L)
        val triggerAt = SystemClock.elapsedRealtime() + intervalMs
        am.setWindow(AlarmManager.ELAPSED_REALTIME_WAKEUP, triggerAt, windowMs, pendingIntent(context))
    }

    fun cancelAlarm(context: Context) {
        val am = context.getSystemService(Context.ALARM_SERVICE) as AlarmManager
        am.cancel(pendingIntent(context))
    }

    private fun pendingIntent(context: Context): PendingIntent {
        val intent = Intent(context, TrackingAlarmReceiver::class.java).apply {
            action = TrackingAlarmReceiver.ACTION_TICK
        }
        return PendingIntent.getBroadcast(
            context, REQ_CHECK, intent,
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
        )
    }
}
