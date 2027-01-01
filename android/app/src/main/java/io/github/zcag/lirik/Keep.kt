package io.github.zcag.lirik

import android.app.Application
import android.app.job.JobInfo
import android.app.job.JobParameters
import android.app.job.JobScheduler
import android.app.job.JobService
import android.content.ComponentName
import kotlin.concurrent.thread

/** Keeps the update check scheduled from whatever starts the app: the screen, the car, or notification access after a reboot. */
class App : Application() {
    override fun onCreate() {
        super.onCreate()
        val jobs = getSystemService(JobScheduler::class.java)
        if (jobs.getPendingJob(1) != null) return
        jobs.schedule(JobInfo.Builder(1, ComponentName(this, Keep::class.java)).setPeriodic(3 * 3600_000L).setRequiredNetworkType(JobInfo.NETWORK_TYPE_ANY).build())
    }
}

/** Fetches the app's own update while it is out of sight. */
class Keep : JobService() {
    override fun onStartJob(params: JobParameters): Boolean {
        thread {
            Updater.checkNow(this)
            jobFinished(params, false)
        }
        return true
    }

    override fun onStopJob(params: JobParameters) = false
}
