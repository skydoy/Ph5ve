package dev.ph5ve.app

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.Service
import android.content.Intent
import android.os.Build
import android.os.IBinder
import java.io.File
import java.io.FileOutputStream

/**
 * Runs the Ph5ve Go core (packaged as jniLibs/*/libph5ve.so) as a
 * child process while the app is in the foreground.
 *
 * Ports 53/443 need root on Android. Without root the core runs on high ports
 * (8080/8443/5353) and the user reaches the jailbreak at https://IP:8443/.
 */
class CoreService : Service() {

    companion object {
        const val ACTION_START = "dev.ph5ve.app.START"
        const val ACTION_STOP = "dev.ph5ve.app.STOP"
        const val EXTRA_ARGS = "args"
        const val EXTRA_ROOT = "root"
        private const val CHANNEL_ID = "ph5ve"
        private const val NOTIFICATION_ID = 5375
    }

    private var process: Process? = null

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onCreate() {
        super.onCreate()
        createChannel()
    }

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        when (intent?.action) {
            ACTION_STOP -> {
                stopCore()
                stopSelf()
                return START_NOT_STICKY
            }
            ACTION_START -> {
                startForeground(NOTIFICATION_ID, notification("Ph5ve is starting…"))
                stopCore()
                val args = intent.getStringExtra(EXTRA_ARGS) ?: "-mode offline"
                val root = intent.getBooleanExtra(EXTRA_ROOT, false)
                val binary = File(applicationInfo.nativeLibraryDir, "libph5ve.so")
                val log = File(filesDir, "core.log")
                if (!binary.canExecute()) {
                    writeLog(log, "Core binary is not executable: ${binary.absolutePath}\n")
                    startForeground(NOTIFICATION_ID, notification("Error: core missing from the APK"))
                    return START_NOT_STICKY
                }
                val argv = listOf(binary.absolutePath) + splitArgs(args)
                val cmd = if (root) {
                    // Tries su (superuser) to bind 53/443 on the phone network.
                    listOf("su", "-c", argv.joinToString(" ") { shellQuote(it) })
                } else {
                    argv
                }
                try {
                    val pb = ProcessBuilder(cmd)
                        .redirectErrorStream(true)
                        .redirectOutput(ProcessBuilder.Redirect.appendTo(log))
                    process = pb.start()
                    startForeground(NOTIFICATION_ID, notification("Ph5ve running ($args)"))
                } catch (e: Exception) {
                    writeLog(log, "Could not start the core: ${e.message}\n")
                    startForeground(NOTIFICATION_ID, notification("Error starting the core"))
                }
            }
        }
        return START_STICKY
    }

    override fun onDestroy() {
        stopCore()
        super.onDestroy()
    }

    private fun stopCore() {
        val p = process ?: return
        process = null
        try {
            p.destroy()
            if (p.isAlive) p.destroyForcibly()
        } catch (_: Exception) {
        }
    }

    private fun writeLog(file: File, text: String) {
        try {
            FileOutputStream(file, true).use { it.write(text.toByteArray()) }
        } catch (_: Exception) {
        }
    }

    private fun splitArgs(args: String): List<String> {
        // Simple whitespace split; our flags never contain spaces except -np-state
        // which the app does not use.
        return args.trim().split(Regex("\\s+")).filter { it.isNotEmpty() }
    }

    private fun shellQuote(s: String): String = "'" + s.replace("'", "'\\''") + "'"

    private fun createChannel() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            val ch = NotificationChannel(CHANNEL_ID, "Ph5ve", NotificationManager.IMPORTANCE_LOW)
            ch.description = "Jailbreak host / firewall status"
            getSystemService(NotificationManager::class.java).createNotificationChannel(ch)
        }
    }

    private fun notification(text: String): Notification {
        val open = PendingIntent.getActivity(
            this, 0, Intent(this, MainActivity::class.java),
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
        )
        val stop = PendingIntent.getService(
            this, 1, Intent(this, CoreService::class.java).setAction(ACTION_STOP),
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
        )
        val builder = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            Notification.Builder(this, CHANNEL_ID)
        } else {
            @Suppress("DEPRECATION")
            Notification.Builder(this)
        }
        return builder
            .setContentTitle("Ph5ve")
            .setContentText(text)
            .setSmallIcon(android.R.drawable.stat_sys_upload_done)
            .setContentIntent(open)
            .addAction(android.R.drawable.ic_menu_close_clear_cancel, "Stop", stop)
            .setOngoing(true)
            .build()
    }
}
