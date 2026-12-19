package app.waymark

import android.app.Application
import android.content.Context
import app.waymark.data.WaymarkRepository

class WaymarkApp : Application() {
    val repository: WaymarkRepository by lazy { WaymarkRepository(applicationContext) }

    companion object {
        fun get(context: Context): WaymarkApp = context.applicationContext as WaymarkApp
    }
}
